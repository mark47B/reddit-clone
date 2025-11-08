package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mark47B/reddit-clone/internal/infrastructure/transport/rest/server"
	"golang.org/x/sync/errgroup"
)

func main() {
	mainCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	g, gctx := errgroup.WithContext(mainCtx)

	g.Go(func() error {
		return server.StartRESTServer(gctx)
	})

	if err := g.Wait(); err != nil {
		log.Printf("application stopped with error: %v", err)
	} else {
		log.Println("application stopped gracefully")
	}
}
