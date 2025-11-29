package server

import (
	"fmt"
	"net/http"

	"log/slog"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/eyscrsc/zmp/internal/config"
	"github.com/eyscrsc/zmp/internal/handlers"
)

func New(cfg config.AppConfig, logger *slog.Logger) *http.Server {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			logger.Info("incoming request",
				"method", req.Method,
				"path", req.URL.Path,
			)
			next.ServeHTTP(w, req)
		})
	})

	r.Get("/health", handlers.HealthHandler())

	addr := fmt.Sprintf(":%s", cfg.Port)

	return &http.Server{
		Addr:    addr,
		Handler: r,
	}
}

