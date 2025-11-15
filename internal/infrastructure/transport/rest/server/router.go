package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mark47B/reddit-clone/internal/configs"
	"github.com/mark47B/reddit-clone/internal/domain/usecase"
	inmemory "github.com/mark47B/reddit-clone/internal/infrastructure/storage/in_memory"
	"github.com/mark47B/reddit-clone/internal/infrastructure/transport/rest/handler"
	"github.com/mark47B/reddit-clone/internal/infrastructure/transport/rest/middlewares"
	"github.com/mark47B/reddit-clone/internal/infrastructure/utils"
)

func NewRouter(cfgHTTP *configs.HTTPConfig, cfgAuth *configs.AuthConfig) http.Handler {
	rMain := chi.NewRouter()

	// ----- Middleware -----
	rMain.Use(middleware.Logger)
	// r.Use(middleware.Auth)

	healthHandler := handler.NewHealthHandler()
	rMain.Get("/health", healthHandler.HealthCheckHandler)

	// ----- before API -----
	userStore := inmemory.NewUserStore()
	tokenRepo := utils.NewJWTManager(*cfgAuth)
	authSvc := usecase.NewAuthService(tokenRepo, userStore)
	authHandler := handler.NewAuthHandler(authSvc)

	// ----- Auth -----

	rAPI := chi.NewRouter()

	rAPI.Group(func(r chi.Router) {
		r.Post("/register", authHandler.RegisterHandler)
		r.Post("/login", authHandler.LoginHandler)

	})

	// ----- Post API -----

	postRepo := inmemory.NewPostStore()
	postSvc := usecase.NewPostService(postRepo)
	postHandler := handler.NewPostHandler(postSvc)
	rAPI.Group(func(r chi.Router) {
		r.Use(middlewares.AuthMiddleware(tokenRepo))
		r.Post("/posts", postHandler.Create)

	})

	// ----- SPA -----
	staticHandler := handler.NewStaticHandler(cfgHTTP.StaticDir)
	rMain.HandleFunc("/", staticHandler.FileServerHTML)
	rMain.Handle("/static/*", http.StripPrefix("/static/", staticHandler.StaticHTTPHandler))

	rMain.Mount("/api", rAPI)
	return rMain
}
