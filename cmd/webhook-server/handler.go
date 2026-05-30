package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"

	"github.com/sholehbaktiabadi/saweraspay"
)

// store records processed webhook IDs to make the handler idempotent.
// The default in-memory implementation is fine for single-process deployments
// but resets on restart and won't deduplicate across replicas. Swap it for a
// persistent store (Redis, Postgres, etc.) before going multi-replica.
type store interface {
	MarkProcessed(id string) (alreadyProcessed bool)
}

type memStore struct {
	mu        sync.Mutex
	processed map[string]struct{}
}

func newMemStore() *memStore { return &memStore{processed: make(map[string]struct{})} }

func (s *memStore) MarkProcessed(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.processed[id]; ok {
		return true
	}
	s.processed[id] = struct{}{}
	return false
}

type handler struct {
	log          *slog.Logger
	store        store
	maxBodyBytes int64
}

func newHandler(log *slog.Logger, maxBodyBytes int64) *handler {
	return &handler{
		log:          log,
		store:        newMemStore(),
		maxBodyBytes: maxBodyBytes,
	}
}

func (h *handler) handleWebhook(w http.ResponseWriter, r *http.Request) {
	limited := http.MaxBytesReader(w, r.Body, h.maxBodyBytes)
	defer limited.Close()

	raw, err := io.ReadAll(limited)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			h.log.Warn("webhook body too large", "limit", h.maxBodyBytes)
			http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
			return
		}
		h.log.Warn("webhook read failed", "err", err.Error(), "remote", r.RemoteAddr)
		http.Error(w, "read failed", http.StatusBadRequest)
		return
	}

	payload, err := saweraspay.ParseWebhook(bytes.NewReader(raw))
	if err != nil {
		h.log.Warn("webhook parse failed", "err", err.Error(), "remote", r.RemoteAddr)
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	if h.store.MarkProcessed(payload.ID) {
		h.log.Info("webhook duplicate ignored", "id", payload.ID, "ref", payload.Message)
		writeOK(w)
		return
	}

	h.log.Info("payment received",
		"id", payload.ID,
		"ref", payload.Message,
		"amount_raw", payload.AmountRaw,
		"cut", payload.Cut,
		"method", payload.PaymentMethod(),
		"donator", payload.DonatorEmail,
	)

	// TODO(business): match payload.Message to your order/invoice and mark it as paid.

	writeOK(w)
}

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
