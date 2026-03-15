package controller

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/FaruqRahmadani/investment_tracker/configs"
	"github.com/FaruqRahmadani/investment_tracker/internal/services"

	"github.com/labstack/echo/v4"
)

// PriceController handles price and cache-related endpoints.
type PriceController struct {
	logger  *slog.Logger
	cfg     configs.Schema
	tracker services.Tracker
	query   services.Query
}

// NewPriceController constructs a PriceController.
func NewPriceController(logger *slog.Logger, cfg configs.Schema, tracker services.Tracker, query services.Query) *PriceController {
	return &PriceController{
		logger:  logger,
		cfg:     cfg,
		tracker: tracker,
		query:   query,
	}
}

// Fund returns the latest cached record by symbol or name.
func (h *PriceController) Fund(c echo.Context) error {
	if symbol := strings.TrimSpace(c.QueryParam("symbol")); symbol != "" {
		rec, ok, err := h.query.FundBySymbol(c.Request().Context(), symbol)
		if err != nil {
			return c.JSONPretty(500, map[string]any{"error": err.Error()}, "  ")
		}
		if !ok {
			return c.JSONPretty(404, map[string]any{"error": "Not found"}, "  ")
		}
		return c.JSONPretty(200, rec, "  ")
	}

	if name := strings.TrimSpace(c.QueryParam("name")); name != "" {
		rec, ok, err := h.query.FundByName(c.Request().Context(), name)
		if err != nil {
			return c.JSONPretty(500, map[string]any{"error": err.Error()}, "  ")
		}
		if !ok {
			return c.JSONPretty(404, map[string]any{"error": "Not found"}, "  ")
		}
		return c.JSONPretty(200, rec, "  ")
	}

	return c.JSONPretty(400, map[string]any{"error": "Use ?name=... or ?symbol=..."}, "  ")
}

// Update triggers a manual cache refresh.
func (h *PriceController) Update(c echo.Context) error {
	var body struct {
		Mode string `json:"mode"`
	}

	if err := c.Bind(&body); err != nil {
		return c.JSONPretty(400, map[string]any{"error": err.Error()}, "  ")
	}

	mode := strings.ToLower(strings.TrimSpace(body.Mode))
	if mode == "" {
		mode = h.cfg.Cron.UpdatePrice.Mode
	}

	res, err := h.tracker.Update(c.Request().Context(), mode)
	if err != nil && !errors.Is(err, c.Request().Context().Err()) {
		return c.JSONPretty(502, map[string]any{"error": err.Error()}, "  ")
	}

	return c.JSONPretty(200, map[string]any{
		"ok":       true,
		"mode":     res.Mode,
		"updated":  res.Updated,
		"failed":   res.Failed,
		"failures": res.Failures,
	}, "  ")
}
