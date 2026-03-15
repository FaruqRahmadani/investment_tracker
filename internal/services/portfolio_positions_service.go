// Package services contains the application's business logic.
package services

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/FaruqRahmadani/investment_tracker/internal/entity"
	"github.com/FaruqRahmadani/investment_tracker/internal/repositories"
)

// PortfolioPositionsService computes and persists portfolio positions derived from transactions.
type PortfolioPositionsService struct {
	repo   repositories.PortfolioPositionsRepository
	logger *slog.Logger
}

// NewPortfolioPositionsService constructs a PortfolioPositionsService.
func NewPortfolioPositionsService(repo repositories.PortfolioPositionsRepository, logger *slog.Logger) *PortfolioPositionsService {
	return &PortfolioPositionsService{repo: repo, logger: logger}
}

// UpsertLatestFromTransactions computes net units per fund and persists the latest snapshot.
func (s *PortfolioPositionsService) UpsertLatestFromTransactions(ctx context.Context, source string, txns []entity.PortfolioTransaction) (entity.PortfolioPositionsState, entity.PortfolioImportResult, error) {
	source = strings.ToLower(strings.TrimSpace(source))
	if source == "" {
		source = "bibit"
	}

	byKey := make(map[string]entity.PortfolioPosition)
	for _, t := range txns {
		name := strings.TrimSpace(t.Product)
		if name == "" {
			continue
		}

		key := normalizeName(name)
		existing, ok := byKey[key]
		if !ok || strings.TrimSpace(existing.Name) == "" {
			existing.Name = name
		}

		unitsDelta, ok := signedUnits(t.TransactionType, t.Units)
		if !ok {
			continue
		}

		existing.Units += unitsDelta
		byKey[key] = existing
	}

	const unitEpsilon = 1e-9
	for k, p := range byKey {
		if math.Abs(p.Units) < unitEpsilon {
			p.Units = 0
			byKey[k] = p
			continue
		}
		if p.Units < 0 {
			p.Units = 0
			byKey[k] = p
		}
	}

	totalUnits := 0.0
	for _, p := range byKey {
		totalUnits += p.Units
	}

	state := entity.PortfolioPositionsState{
		Source:    source,
		UpdatedAt: time.Now().UTC(),
		ByName:    byKey,
	}

	if err := s.repo.Save(ctx, state); err != nil {
		return entity.PortfolioPositionsState{}, entity.PortfolioImportResult{}, err
	}

	res := entity.PortfolioImportResult{
		Source:     source,
		Rows:       len(txns),
		Funds:      len(byKey),
		TotalUnits: totalUnits,
		UpdatedAt:  state.UpdatedAt.Format(time.RFC3339),
	}

	return state, res, nil
}

func signedUnits(txType string, units float64) (float64, bool) {
	txType = strings.ToLower(strings.TrimSpace(txType))
	switch txType {
	case "buy":
		return units, true
	case "sell":
		return -units, true
	case "":
		return 0, false
	default:
		if strings.HasPrefix(txType, "pem") {
			return units, true
		}
		if strings.HasPrefix(txType, "penj") {
			return -units, true
		}
		return 0, false
	}
}

// Load returns the latest persisted portfolio positions snapshot.
func (s *PortfolioPositionsService) Load(ctx context.Context) (entity.PortfolioPositionsState, error) {
	state, err := s.repo.Load(ctx)
	if err != nil {
		return entity.PortfolioPositionsState{}, err
	}
	if state.ByName == nil {
		return entity.PortfolioPositionsState{}, fmt.Errorf("invalid portfolio positions state")
	}
	return state, nil
}
