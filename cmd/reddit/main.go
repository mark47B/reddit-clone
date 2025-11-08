package main

import (
	"log"
	"net/http"

	"github.com/mark47B/reddit-clone/internal/app/reddit"
	"github.com/mark47B/reddit-clone/internal/configs"
)

func main() {

	cfg, err := configs.LoadHTTPConfig("configs/http.yaml")
	if err != nil {
		log.Printf("using default HTTP config: %v", err)
	}

	a := reddit.NewReddit(cfg)

	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      a.Router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	log.Printf("Server listening on %s", cfg.Addr())

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}

	log.Println("Server stopped gracefully")
	// r := mux.NewRouter()

	// staticHTMLHandler := http.FileServer(http.Dir("./static/html"))
	// r.Handle("/", staticHTMLHandler).Methods("GET")

	// staticHandler := http.StripPrefix("/static/", http.FileServer(http.Dir("./static")))
	// r.Handle("/static/", staticHandler).Methods("GET")

	// r.HandleFunc("/api/login", transport.LoginHandler).Methods("POST")

	// r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
	// 	w.WriteHeader(http.StatusOK)
	// 	_, _ = w.Write([]byte("OK"))
	// })

	// fmt.Println("Starting server at :8080")
	// if err := http.ListenAndServe(":8080", r); err != nil && err != http.ErrServerClosed {
	// 	fmt.Printf("Server error: %v\n", err)
	// }
}
