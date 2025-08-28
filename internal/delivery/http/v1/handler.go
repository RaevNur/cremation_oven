package v1

import (
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type Handler struct {
	mux         *chi.Mux
	logger      *zap.Logger
	ovenService ovenService
}

func NewHandler(mux *chi.Mux, logger *zap.Logger, ovenService ovenService) *Handler {
	return &Handler{
		mux:         mux,
		logger:      logger,
		ovenService: ovenService,
	}
}

func (h *Handler) SetRoutes() {
	h.mux.Route("/", func(r chi.Router) {
		r.Route("/api/v1", func(r chi.Router) {
			r.Route("/ovens", func(r chi.Router) {
				r.Get("/", h.GetOvens)
				r.Get("/{id}", h.GetOvenByID)
				r.Post("/operation", h.OvenOperation)
				r.Get("/create", h.CreateOven)
			})

			r.Get("/logs", h.GetLogs)
		})
	})
}
