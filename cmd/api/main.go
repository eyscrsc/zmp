package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eyscrsc/zmp/internal/config"
	"github.com/eyscrsc/zmp/internal/server"
	"github.com/eyscrsc/zmp/pkg/utils"
)

func main() {
	cfg := config.Load()

	logger := utils.NewLogger(cfg.LogLevel)
	logger.Info("starting zmp api", "port", cfg.Port)

	srv := server.New(cfg, logger)

	go func() {
		logger.Info("http server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server shutdown error", "err", err)
	} else {
		logger.Info("server exited cleanly")
	}
}

