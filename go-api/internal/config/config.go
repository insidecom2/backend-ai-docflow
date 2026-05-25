package config

import (
	"fmt"
	"os"
)

type Config struct {
	APIPort          string
	DatabaseURL      string
	KafkaEnabled     bool
	KafkaBrokers     []string
	KafkaInputTopic  string
	KafkaOutputTopic string
}

func Load() (Config, error) {
	cfg := Config{
		APIPort:          getenv("API_PORT", "8080"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		KafkaEnabled:     getenv("KAFKA_ENABLED", "false") == "true",
		KafkaBrokers:     []string{getenv("KAFKA_BROKERS", "redpanda:9092")},
		KafkaInputTopic:  getenv("KAFKA_INPUT_TOPIC", "documents.ingest"),
		KafkaOutputTopic: getenv("KAFKA_OUTPUT_TOPIC", "documents.processed"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
