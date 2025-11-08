package server

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/mark47B/reddit-clone/internal/configs"
)

func StartRESTServer(ctx context.Context) error {
	httpCtx, httpCancel := context.WithCancel(ctx)
	defer httpCancel()

	cfg, err := configs.LoadHTTPConfig("configs/http.yaml")
	if err != nil {
		return fmt.Errorf("using default HTTP config: %v", err)
	}

	router := NewRouter(cfg)

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           router,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(l net.Listener) context.Context { return httpCtx },
	}

	lis, err := net.Listen("tcp", cfg.Addr())
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}
	defer lis.Close()

	httpErrCh := make(chan error, 1)

	go func() {
		log.Printf("Server listening on %s", cfg.Addr())
		if err := srv.Serve(lis); err != nil && err != http.ErrServerClosed {
			httpErrCh <- err
		} else {
			httpErrCh <- nil
		}
	}()

	select {
	case <-ctx.Done():
		log.Println("shutdown requested by parent context")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("server shutdown error: %w", err)
		}
		return nil
	case err := <-httpErrCh:
		if err != nil {
			httpCancel()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = srv.Shutdown(shutdownCtx)
			return fmt.Errorf("serve error: %w", err)
		}
		return nil
	}
}
