package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go-microservice/services"
)

type IntegrationHandler struct {
	Service *services.IntegrationService
}

func NewIntegrationHandler(s *services.IntegrationService) *IntegrationHandler {
	return &IntegrationHandler{Service: s}
}

func (h *IntegrationHandler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status := "ok"
	if h.Service != nil && h.Service.Client != nil {
		if err := h.Service.HealthCheck(ctx); err != nil {
			status = "degraded"
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": status,
	})
}