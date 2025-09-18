package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-crud-api/internal/config"
	"go-crud-api/internal/repository"
	"go-crud-api/internal/service"
	httpTransport "go-crud-api/internal/transport/http"
	"go-crud-api/pkg/logger"
)

func main() {
	cfg := config.Load()

	// Logger
	l := logger.NewLogger(cfg.LogLevel)
	slog.SetDefault(l)

	// Initialize repository
	repo := repository.NewItemRepository(cfg.DataFile)
	svc := service.NewItemService(repo)
	handler := httpTransport.NewHandler(svc)
	router := httpTransport.SetupRouter(handler, l)

	// Server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	// Start server
	go func() {
		l.Info("Starting server", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			l.Error("ListenAndServe", "error", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	l.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		l.Error("Server forced to shutdown", "error", err)
	}

	l.Info("Server exited")
}
