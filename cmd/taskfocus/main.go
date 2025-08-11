package main

import (
	"context"
	"github.com/profitinmylife/TaskFocusBackend/internal/config"
	"github.com/profitinmylife/TaskFocusBackend/internal/db"
	"github.com/profitinmylife/TaskFocusBackend/internal/logger"
	"github.com/profitinmylife/TaskFocusBackend/internal/server"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	config.Init()

	logger.Init(logger.Conf{
		Level:  config.Cfg.Logger.Level,
		Format: config.Cfg.Logger.Format,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := db.Init(ctx); err != nil {
		slog.Error("Failed to initialize database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("TaskFocus is starting...",
		slog.String("port", config.Cfg.Server.Port),
	)

	srv := new(server.Server)
	go func() {
		if err := srv.Run(config.Cfg.Server.Port); err != nil {
			slog.Error("Server run failed", slog.String("error", err.Error()))
			cancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server")
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server shutdown error", slog.String("error", err.Error()))
	}
}
