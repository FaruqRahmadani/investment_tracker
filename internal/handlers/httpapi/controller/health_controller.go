package controller

import (
	"time"

	"github.com/labstack/echo/v4"
)

// HealthController handles health-check endpoints.
type HealthController struct{}

// NewHealthController constructs a HealthController.
func NewHealthController() *HealthController {
	return &HealthController{}
}

// Health is a simple health check endpoint.
func (h *HealthController) Health(c echo.Context) error {
	return c.JSONPretty(200, map[string]any{
		"ok":  true,
		"now": time.Now().UTC().Format(time.RFC3339),
	}, "  ")
}
