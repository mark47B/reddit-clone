package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mark47B/reddit-clone/internal/configs"
	"github.com/mark47B/reddit-clone/internal/infrastructure/transport/rest/handler"
)

func NewRouter(cfg *configs.HTTPConfig) http.Handler {
	r := chi.NewRouter()

	// ----- Middleware -----
	r.Use(middleware.Logger)
	// r.Use(middleware.Auth)

	// ----- API -----
	healthHandler := handler.NewHealthHandler()
	r.Get("/health", healthHandler.HealthCheckHandler)

	// ----- SPA -----
	staticHandler := handler.NewStaticHandler(cfg.StaticDir)
	r.HandleFunc("/", staticHandler.FileServerHTML)
	r.Handle("/static/*", http.StripPrefix("/static/", staticHandler.StaticHTTPHandler))

	return r
}
