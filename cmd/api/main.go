package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abbatyya/northstar-commerce/internal/platform/config"
	"github.com/abbatyya/northstar-commerce/internal/platform/database"
	"github.com/abbatyya/northstar-commerce/internal/platform/httpserver"
	"github.com/abbatyya/northstar-commerce/internal/platform/redis"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("configuration failed", "error", err)
		os.Exit(1)
	}

	if _, err := database.OpenPostgres(cfg.Database); err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	if _, err := redis.OpenRedis(cfg.Redis); err != nil {
		logger.Error(err.Error())
	}

	handler := httpserver.NewHeader()
	server := httpserver.New(httpserver.Config{
		Address:      cfg.Http.Address,
		ReadTimeout:  cfg.Http.ReadHeader,
		WriteTimeout: cfg.Http.WriteTimeout,
		IdleTimeout:  cfg.Http.IdleTimeout,
	}, handler)

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	fmt.Printf("Server listening on %s", cfg.Http.Address)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		if err != nil {
			logger.Error("HTTP server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed", "error", nil)
			os.Exit(1)
		}
	}
}
