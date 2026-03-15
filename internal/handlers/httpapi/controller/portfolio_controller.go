package controller

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"

	"github.com/FaruqRahmadani/investment_tracker/internal/constant"
	"github.com/FaruqRahmadani/investment_tracker/internal/entity"
	"github.com/FaruqRahmadani/investment_tracker/internal/services"

	"github.com/labstack/echo/v4"
)

// PortfolioController handles portfolio-related endpoints.
type PortfolioController struct {
	logger    *slog.Logger
	tracker   services.Tracker
	query     services.Query
	positions services.PortfolioPositions
}

// NewPortfolioController constructs a PortfolioController.
func NewPortfolioController(logger *slog.Logger, tracker services.Tracker, query services.Query, positions services.PortfolioPositions) *PortfolioController {
	return &PortfolioController{
		logger:    logger,
		tracker:   tracker,
		query:     query,
		positions: positions,
	}
}

// Portfolio returns portfolio summary totals, optionally refreshing prices when refresh=1.
func (h *PortfolioController) Portfolio(c echo.Context) error {
	if c.QueryParam("refresh") == "1" {
		_, err := h.tracker.Update(c.Request().Context(), constant.UpdateModePortfolio)
		if err != nil && !errors.Is(err, c.Request().Context().Err()) {
			return c.JSONPretty(502, map[string]any{"error": err.Error()}, "  ")
		}
	}

	resp, err := h.query.Portfolio(c.Request().Context())
	if err != nil {
		return c.JSONPretty(500, map[string]any{"error": err.Error()}, "  ")
	}

	return c.JSONPretty(200, resp, "  ")
}

// ImportPortfolioBibit imports a Bibit portfolio CSV and persists the latest unit positions.
func (h *PortfolioController) ImportPortfolioBibit(c echo.Context) error {
	if h.positions == nil {
		return c.JSONPretty(500, map[string]any{"error": "portfolio positions service not configured"}, "  ")
	}

	fh, err := c.FormFile("file")
	if err != nil {
		return c.JSONPretty(400, map[string]any{"error": "missing multipart file field 'file'"}, "  ")
	}

	f, err := fh.Open()
	if err != nil {
		return c.JSONPretty(400, map[string]any{"error": err.Error()}, "  ")
	}
	defer f.Close()

	txns, err := parseBibitPortfolioCSV(f)
	if err != nil {
		return c.JSONPretty(400, map[string]any{"error": err.Error()}, "  ")
	}

	_, res, err := h.positions.UpsertLatestFromTransactions(c.Request().Context(), "bibit", txns)
	if err != nil {
		return c.JSONPretty(500, map[string]any{"error": err.Error()}, "  ")
	}

	return c.JSONPretty(200, map[string]any{
		"ok":     true,
		"result": res,
	}, "  ")
}

func parseBibitPortfolioCSV(r io.Reader) ([]entity.PortfolioTransaction, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.LazyQuotes = true
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return nil, err
	}

	idxProduk := -1
	idxUnit := -1
	idxTransaksi := -1

	for i := range header {
		h := normalizeHeader(header[i])
		switch {
		case strings.HasPrefix(h, "prod") && !strings.Contains(h, "type") && !strings.HasPrefix(h, "ti"):
			idxProduk = i
		case strings.HasPrefix(h, "unit"):
			idxUnit = i
		case strings.HasPrefix(h, "trans"):
			idxTransaksi = i
		}
	}

	if idxProduk < 0 || idxUnit < 0 || idxTransaksi < 0 {
		return nil, fmt.Errorf("required columns not found (Product, Unit, Transaction)")
	}

	out := make([]entity.PortfolioTransaction, 0, 256)
	for {
		row, err := cr.Read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		if len(row) <= idxProduk || len(row) <= idxUnit || len(row) <= idxTransaksi {
			continue
		}

		product := strings.TrimSpace(row[idxProduk])
		txType := strings.TrimSpace(row[idxTransaksi])
		unitsStr := strings.TrimSpace(row[idxUnit])
		if product == "" || txType == "" || unitsStr == "" {
			continue
		}

		units, err := parseNumber(unitsStr)
		if err != nil {
			continue
		}

		out = append(out, entity.PortfolioTransaction{
			Product:         product,
			Units:           units,
			TransactionType: txType,
		})
	}

	return out, nil
}

func normalizeHeader(s string) string {
	return strings.ToLower(strings.TrimSpace(strings.Join(strings.Fields(s), " ")))
}

func parseNumber(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty number")
	}
	s = strings.ReplaceAll(s, ",", "")
	return strconv.ParseFloat(s, 64)
}
