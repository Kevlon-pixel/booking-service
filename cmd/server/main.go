package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "test-backend-1-kevlon-pixel/docs"
	"test-backend-1-kevlon-pixel/internal/config"
	"test-backend-1-kevlon-pixel/internal/infrastructure"
	"test-backend-1-kevlon-pixel/pkg/logger"

	"go.uber.org/zap"
)

// @title Room Booking Service API
// @version 1.0
// @description Service for booking meeting rooms.
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT bearer token in the format "Bearer <token>".

func main() {
	bootstrapLogger := logger.NewFromGinMode("debug")
	defer func() {
		_ = bootstrapLogger.Sync()
	}()

	cfg, err := config.Load()
	if err != nil {
		bootstrapLogger.Fatal("failed to load config", zap.Error(err))
	}

	appLogger := logger.NewFromGinMode(cfg.Server.Mode)
	defer func() {
		_ = appLogger.Sync()
	}()

	app, err := infrastructure.NewApp(cfg, appLogger)
	if err != nil {
		appLogger.Fatal("failed to initialize app", zap.Error(err))
	}
	defer app.Close()

	server := app.HTTPServer()

	go func() {
		appLogger.Info("http server starting", zap.String("addr", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Fatal("http server stopped unexpectedly", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("shutting down http server")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		appLogger.Error("graceful shutdown failed", zap.Error(err))
	}
}
