package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/joy/backend-ai-docflow/go-api/internal/config"
	"github.com/joy/backend-ai-docflow/go-api/internal/httpapi"
	"github.com/joy/backend-ai-docflow/go-api/internal/messaging"
	"github.com/joy/backend-ai-docflow/go-api/internal/storage"
)

type App struct {
	cfg      config.Config
	server   *http.Server
	store    *storage.Store
	producer *messaging.Producer
}

func New(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	store, err := storage.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	log.Println("Database connected.")

	var producer *messaging.Producer
	if cfg.KafkaEnabled {
		producer, err = messaging.NewProducer(cfg.KafkaBrokers)
		if err != nil {
			store.Close()
			return nil, err
		}
		log.Println("Kafka connected.")
	}

	handler := httpapi.NewHandler(store, producer, cfg)
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.APIPort),
		Handler: handler.Routes(),
	}

	return &App{
		cfg:      cfg,
		server:   server,
		store:    store,
		producer: producer,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	log.Printf("api starting addr=%s kafka_enabled=%t", a.server.Addr, a.cfg.KafkaEnabled)
	if a.producer != nil {
		log.Printf("kafka producer configured brokers=%v", a.cfg.KafkaBrokers)
	} else {
		log.Printf("kafka producer disabled")
	}

	serverErrCh := make(chan error, 1)
	go func() {
		serverErrCh <- a.server.ListenAndServe()
	}()

	select {
	case err := <-serverErrCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		log.Printf("shutdown requested")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := a.server.Shutdown(shutdownCtx); err != nil {
			return err
		}

		err := <-serverErrCh
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}

		log.Printf("api server stopped")
		return nil
	}
}

func (a *App) Close() {
	if a.producer != nil {
		log.Printf("closing kafka producer")
		a.producer.Close()
	}
	log.Printf("closing database pool")
	a.store.Close()
}
