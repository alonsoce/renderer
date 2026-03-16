package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"renderer/internal/model"
)

func (s *Server) handleRender(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "validation_error", "method not allowed")
		return
	}

	var req model.RenderRequest
	if ok := decodeRequest(w, r, &req); !ok {
		return
	}

	req.ApplyDefaults(s.cfg.RequestTimeoutMS)
	if err := req.Validate(s.cfg.MaxWidth, s.cfg.MaxHeight); err != nil {
		writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	u, err := s.guard.Validate(req.URL)
	if err != nil {
		writeError(w, http.StatusForbidden, "blocked_url", err.Error())
		return
	}
	req.URL = u.String()

	ctx, cancel := context.WithTimeout(r.Context(), req.Timeout()+2*time.Second)
	defer cancel()

	s.metrics.StartRender()
	started := time.Now()
	png, err := s.renderer.Render(ctx, req)
	s.metrics.ObserveRender(time.Since(started), err)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || strings.Contains(strings.ToLower(err.Error()), "deadline") {
			writeError(w, http.StatusGatewayTimeout, "timeout", "render timed out")
			return
		}
		if errors.Is(err, context.Canceled) {
			writeError(w, 499, "navigation_failed", "client canceled request")
			return
		}
		writeError(w, http.StatusBadGateway, "navigation_failed", err.Error())
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(png)
}
