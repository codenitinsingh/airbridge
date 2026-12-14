package api

import (
	"encoding/json"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/codenitinsingh/airbridge/src/core/discovery"
)

type SyncEvent struct {
	Timestamp string `json:"timestamp"`
	Direction string `json:"direction"`
	Type      string `json:"type"`
	Preview   string `json:"preview"`
}

type Server struct {
	DeviceName string
	Registry   *discovery.Registry
	OnSendText func(string) error

	mu      sync.RWMutex
	history []SyncEvent
}

func (s *Server) AddEvent(ev SyncEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	s.history = append([]SyncEvent{ev}, s.history...)
	if len(s.history) > 50 {
		s.history = s.history[:50]
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"device": s.DeviceName,
			"ram_kb": m.Alloc / 1024,
			"peers":  len(s.Registry.List()),
		})
	})

	mux.HandleFunc("/api/peers", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"peers": s.Registry.List()})
	})

	mux.HandleFunc("/api/history", func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		defer s.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{"events": s.history})
	})

	mux.HandleFunc("/api/clipboard", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil || req.Text == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "valid non-empty text required"})
			return
		}
		if s.OnSendText != nil {
			if err := s.OnSendText(req.Text); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
		}
		s.AddEvent(SyncEvent{Direction: "outbound", Type: "clip_text", Preview: truncate(req.Text, 80)})
		writeJSON(w, http.StatusOK, map[string]string{"status": "sent"})
	})

	return mux
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
