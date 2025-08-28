package app

import (
	"context"
	"cremation_oven/internal/config"
	server2 "cremation_oven/internal/server"
	"log"
	"os"
	"os/signal"
	"syscall"
)

// Configuration path
const cfgPath = "./config/config.yml"

func Start() {
	cfg, err := config.GetConfig(cfgPath)
	if err != nil {
		log.Printf("failed to parse config file: %v", err)
		return
	}

	server := server2.NewServer(cfg)
	if err = server.Initialize(); err != nil {
		log.Printf("failed to initialize server: %v", err)
		return
	}

	// Context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		interrupt := make(chan os.Signal, 1)
		signal.Notify(interrupt, syscall.SIGINT, syscall.SIGTERM)
		<-interrupt
		cancel()
	}()

	server.Run(ctx)
}
