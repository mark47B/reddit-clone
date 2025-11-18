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
	postRepo := inmemory.NewPostStore()
	postSvc := usecase.NewPostService(postRepo)
	postHandler := handler.NewPostHandler(&postSvc)

	commentHandler := handler.NewCommentHandler(&postSvc)

	// ----- Auth -----

	rAPI := chi.NewRouter()

	rAPI.Group(func(r chi.Router) {
		r.Post("/register", authHandler.RegisterHandler)
		r.Post("/login", authHandler.LoginHandler)
		r.Get("/posts/", postHandler.GetAll)
		r.Get("/posts/{categoryName}", postHandler.GetByCategory)
		r.Get("/post/{postId}", postHandler.GetByID)
		r.Get("/user/{userLogin}", postHandler.GetByUser)
	})

	// ----- Post API -----

	rAPI.Group(func(r chi.Router) {
		r.Use(middlewares.AuthMiddleware(tokenRepo))
		r.Post("/posts", postHandler.Create)
		r.Post("/post/{postId}", commentHandler.Create)
		r.Delete("/post/{postId}/{commentId}", commentHandler.Delete)
		r.Get("/post/{postId}/upvote", postHandler.Upvote)
		r.Get("/post/{postId}/downvote", postHandler.Downvote)
		r.Get("/post/{postId}/unvote", postHandler.Unvote)
		r.Delete("/post/{postId}", postHandler.Delete)
	})

	// ----- SPA -----
	staticHandler := handler.NewStaticHandler(cfgHTTP.StaticDir)
	rMain.HandleFunc("/", staticHandler.FileServerHTML)
	rMain.Handle("/static/*", http.StripPrefix("/static/", staticHandler.StaticHTTPHandler))

	rMain.Mount("/api", rAPI)
	return rMain
}
