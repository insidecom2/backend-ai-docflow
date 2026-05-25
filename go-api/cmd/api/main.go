package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/joy/backend-ai-docflow/go-api/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	application, err := app.New(ctx)
	if err != nil {
		log.Fatalf("create app: %v", err)
	}
	defer application.Close()

	if err := application.Run(ctx); err != nil {
		log.Fatalf("run app: %v", err)
	}
}
