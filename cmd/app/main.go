package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ddarvih/comments-sys/internal/app"
	"github.com/ddarvih/comments-sys/internal/config"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		log.Fatalf("config problems: %v", err)
	}

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("app init problems: %v", err)
	}

	go func() {
		log.Printf("server listening on :%d, chosen storage: %s", cfg.Server.Port, cfg.StorageType)
		if err = application.Run(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err = application.Shutdown(ctx); err != nil {
		log.Fatalf("problems while shutdown: %v", err)
	}
	log.Println("server stopped")
}
