package main

import (
	"context"
	stdlog "log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpadapter "pms-backend/internal/adapters/inbound/http"
	"pms-backend/internal/config"
	"pms-backend/internal/container"
	"pms-backend/internal/shared/logger"

	"go.uber.org/zap"
)

// @title           PMS Construction & Project Management API
// @version         1.0
// @description     REST API for the Construction & Project Management Portal (Hexagonal Go + Chi + PostgreSQL). Supports HTTP-only auth_token cookies and Authorization: Bearer JWT tokens.
// @BasePath        /api
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     Enter JWT token as: Bearer <token> (or sign in via /auth/login to set auth_token cookie)
func main() {
	cfg := config.Load()

	zapLog, err := logger.New(cfg.AppEnv, cfg.LogLevel)
	if err != nil {
		stdlog.Fatalf("logger initialization failed: %v", err)
	}
	defer func() { _ = zapLog.Sync() }()

	ctr, err := container.NewContainer(cfg, zapLog)
	if err != nil {
		zapLog.Fatal("container initialization failed", zap.Error(err))
	}
	defer ctr.Close()

	router := httpadapter.NewRouter(cfg, ctr.Handlers, ctr.Tokens, ctr.UserRepo, ctr.SettingsRepo, ctr.Logger)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	go func() {
		zapLog.Info("PMS Go backend (Hexagonal) listening",
			zap.String("url", "http://localhost:"+cfg.Port),
			zap.String("env", cfg.AppEnv),
			zap.Bool("swagger_enabled", cfg.SwaggerEnabled),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			zapLog.Fatal("server error", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	zapLog.Info("Shutting down server")
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		zapLog.Warn("graceful shutdown error", zap.Error(err))
	}
}
