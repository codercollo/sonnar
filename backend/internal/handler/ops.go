package handler

import (
	"context"
	"net/http"
	"time"
)

type OpsHandler struct {
	env     string
	version string
	ping    func(ctx context.Context) error
}

func NewOpsHandler(env, version string, ping func(ctx context.Context) error) *OpsHandler {
	return &OpsHandler{env: env, version: version, ping: ping}
}

func (h *OpsHandler) Healthcheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status := "available"
	code := http.StatusOK
	if h.ping != nil {
		if err := h.ping(ctx); err != nil {
			status = "unavailable"
			code = http.StatusServiceUnavailable
		}
	}
	WriteJSON(w, code, map[string]any{
		"status": status,
		"system_info": map[string]string{
			"environment": h.env,
			"version":     h.version,
		},
	})
}
