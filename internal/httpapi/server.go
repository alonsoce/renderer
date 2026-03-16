package httpapi

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"renderer/internal/config"
	"renderer/internal/metrics"
	"renderer/internal/model"
	"renderer/internal/render"
	"renderer/internal/security"
)

type Server struct {
	cfg      config.Config
	renderer *render.BrowserManager
	guard    *security.URLGuard
	metrics  *metrics.Collector
	logger   *log.Logger
}

func NewServer(cfg config.Config, renderer *render.BrowserManager, guard *security.URLGuard, metrics *metrics.Collector, logger *log.Logger) http.Handler {
	s := &Server{
		cfg:      cfg,
		renderer: renderer,
		guard:    guard,
		metrics:  metrics,
		logger:   logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/render", s.handleRender)
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/readyz", s.handleReady)
	mux.HandleFunc("/metrics", s.handleMetrics)
	return recoverMiddleware(loggingMiddleware(mux, logger), logger)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, model.ErrorResponse{Error: code, Message: msg})
}

func decodeRequest(w http.ResponseWriter, r *http.Request, out any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", "invalid JSON payload")
		return false
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "validation_error", "request body must contain a single JSON object")
		return false
	}
	return true
}

func loggingMiddleware(next http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Printf("method=%s path=%s dur_ms=%d remote=%s ua=%q", r.Method, r.URL.Path, time.Since(start).Milliseconds(), r.RemoteAddr, strings.TrimSpace(r.UserAgent()))
	})
}

func recoverMiddleware(next http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Printf("panic recovered: %v", rec)
				writeError(w, http.StatusInternalServerError, "internal_error", "unexpected error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
