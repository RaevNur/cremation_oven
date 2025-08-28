package server

import (
	"context"
	_ "cremation_oven/docs"
	"cremation_oven/internal/config"
	v1 "cremation_oven/internal/delivery/http/v1"
	"cremation_oven/internal/repository/sqlite"
	"cremation_oven/internal/service/oven"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	gelf "github.com/snovichkov/zap-gelf"
	httpSwagger "github.com/swaggo/http-swagger"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Server struct {
	cfg    *config.Config
	logger *zap.Logger
	router *chi.Mux

	sqlite      SQLiteDB
	ovenService ovenService
}

func NewServer(cfg *config.Config) *Server {
	return &Server{cfg: cfg}
}

func (s *Server) Initialize() error {
	level, err := zapcore.ParseLevel(s.cfg.GraylogCfg.Level)
	if err != nil {
		return fmt.Errorf("parsing Graylog level: %w", err)
	}

	host, err := os.Hostname()
	if err != nil {
		return fmt.Errorf("getting hostname: %w", err)
	}

	coreGelf, err := gelf.NewCore(
		gelf.Host(host),
		gelf.StacktraceKey("stacktrace"),
		gelf.Level(level),
	)
	if err != nil {
		return fmt.Errorf("creating gelf core: %w", err)
	}

	cfg := zap.NewProductionEncoderConfig()
	cfg.EncodeTime = zapcore.RFC3339TimeEncoder

	output := zapcore.NewCore(
		zapcore.NewJSONEncoder(zapcore.EncoderConfig{
			TimeKey:        "ts",
			LevelKey:       "level",
			NameKey:        "logger",
			MessageKey:     "message",
			StacktraceKey:  "stacktrace",
			CallerKey:      "caller",
			LineEnding:     zapcore.DefaultLineEnding,
			EncodeLevel:    zapcore.LowercaseLevelEncoder,
			EncodeTime:     zapcore.ISO8601TimeEncoder,
			EncodeDuration: zapcore.SecondsDurationEncoder,
			EncodeCaller:   zapcore.ShortCallerEncoder,
		}),
		zapcore.AddSync(os.Stdout),
		zap.NewAtomicLevelAt(level),
	)

	core := zapcore.NewTee(output, coreGelf)

	s.logger = zap.New(
		core,
		zap.AddCaller(),
		zap.AddStacktrace(zap.LevelEnablerFunc(func(l zapcore.Level) bool {
			return l >= zapcore.ErrorLevel
		},
		)),
	)

	s.logger = s.logger.With(zap.String("facility", s.cfg.GraylogCfg.Facility))

	s.router = chi.NewRouter()
	s.router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   s.cfg.CorsCfg.AllowOrigins,
		AllowedMethods:   s.cfg.CorsCfg.AllowMethods,
		AllowedHeaders:   s.cfg.CorsCfg.AllowHeaders,
		AllowCredentials: s.cfg.CorsCfg.AllowCredentials,
	}))

	if err = s.setHandler(); err != nil {
		s.logger.Error("setting up handler", zap.Error(err))
		return err
	}

	return nil
}

func (s *Server) setHandler() error {
	db, err := sqlite.NewRepository(s.cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("creating sqlite repository: %w", err)
	}

	s.sqlite = db

	service := oven.NewOvenService(s.logger, db)
	s.ovenService = service

	s.router.Get("/swagger/*", httpSwagger.WrapHandler)
	handler := v1.NewHandler(s.router, s.logger, service)
	handler.SetRoutes()

	return nil
}

func (s *Server) Run(ctx context.Context) {
	defer s.closeConnections()

	err := s.ovenService.Initialize(ctx)
	if err != nil {
		s.logger.Error("initializing OvenService", zap.Error(err))
		return
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", s.cfg.Port),
		Handler: s.router,
	}

	ctx, cancel := context.WithCancel(ctx)

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(http.ErrServerClosed, err) {
			s.logger.Error("starting http server", zap.Error(err))
			cancel()
			return
		}
	}()

	s.logger.Info("server successfully started", zap.String("port", s.cfg.Port))
	<-ctx.Done()

	s.logger.Info("shutting down server")

	ctx, cancel = context.WithTimeout(context.Background(), time.Minute*3)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		s.logger.Error("error while shutting down server", zap.Error(err))
	}

	s.logger.Info("server shut down")
}

func (s *Server) closeConnections() {
	defer s.logger.Sync()

	if err := s.sqlite.Close(); err != nil {
		s.logger.Error("closing sqlite repository", zap.Error(err))
	}
}
