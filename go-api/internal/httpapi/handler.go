package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/joy/backend-ai-docflow/go-api/internal/config"
	"github.com/joy/backend-ai-docflow/go-api/internal/messaging"
	"github.com/joy/backend-ai-docflow/go-api/internal/storage"
)

type Handler struct {
	store    *storage.Store
	producer *messaging.Producer
	cfg      config.Config
}

func NewHandler(store *storage.Store, producer *messaging.Producer, cfg config.Config) *Handler {
	return &Handler{
		store:    store,
		producer: producer,
		cfg:      cfg,
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.healthz)
	mux.HandleFunc("/documents", h.createDocument)
	return mux
}

func (h *Handler) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createDocument(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: validate request payload, persist document metadata, and publish ingestion event.
	if h.producer == nil {
		writeJSON(w, http.StatusAccepted, map[string]string{
			"status": "accepted",
			"mode":   "local-only",
		})
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]string{
		"status": "queued",
		"topic":  h.cfg.KafkaInputTopic,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
