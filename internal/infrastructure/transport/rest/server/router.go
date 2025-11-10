package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mark47B/reddit-clone/internal/configs"
	"github.com/mark47B/reddit-clone/internal/domain/usecase"
	inmemory "github.com/mark47B/reddit-clone/internal/infrastructure/storage/in_memory"
	"github.com/mark47B/reddit-clone/internal/infrastructure/transport/rest/handler"
	"github.com/mark47B/reddit-clone/internal/infrastructure/utils"
)

func NewRouter(cfgHTTP *configs.HTTPConfig, cfgAuth *configs.AuthConfig) http.Handler {
	rMain := chi.NewRouter()

	// ----- Middleware -----
	rMain.Use(middleware.Logger)
	// r.Use(middleware.Auth)

	healthHandler := handler.NewHealthHandler()
	rMain.Get("/health", healthHandler.HealthCheckHandler)

	// ----- API -----
	rAPI := chi.NewRouter()
	tokenRepo := utils.NewJWTManager(*cfgAuth)
	userStore := inmemory.NewUserStore()
	authSvc := usecase.NewAuthService(tokenRepo, userStore)
	authHandler := handler.NewAuthHandler(authSvc)
	rAPI.Post("/register", authHandler.RegisterHandler)
	rAPI.Post("/login", authHandler.LoginHandler)

	// ----- SPA -----
	staticHandler := handler.NewStaticHandler(cfgHTTP.StaticDir)
	rMain.HandleFunc("/", staticHandler.FileServerHTML)
	rMain.Handle("/static/*", http.StripPrefix("/static/", staticHandler.StaticHTTPHandler))

	rMain.Mount("/api", rAPI)
	return rMain
}
