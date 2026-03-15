package services

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/FaruqRahmadani/investment_tracker/internal/entity"
	"github.com/FaruqRahmadani/investment_tracker/internal/repositories"
)

// QueryService provides read APIs over cached prices and persisted positions.
type QueryService struct {
	positionsRepo repositories.PortfolioPositionsRepository
	cacheRepo     repositories.CacheRepository
	logger        *slog.Logger
}

// NewQueryService constructs a QueryService.
func NewQueryService(positionsRepo repositories.PortfolioPositionsRepository, cacheRepo repositories.CacheRepository, logger *slog.Logger) *QueryService {
	return &QueryService{
		positionsRepo: positionsRepo,
		cacheRepo:     cacheRepo,
		logger:        logger,
	}
}

// Portfolio returns the current portfolio totals computed from persisted positions and cached prices.
func (q *QueryService) Portfolio(ctx context.Context) (entity.PortfolioSummary, error) {
	positions, err := q.positionsRepo.Load(ctx)
	if err != nil {
		return entity.PortfolioSummary{}, err
	}

	prices, err := q.cacheRepo.Load(ctx)
	if err != nil {
		return entity.PortfolioSummary{}, err
	}

	count := 0
	found := 0
	total := 0.0

	for _, pos := range positions.ByName {
		if pos.Units <= 0 {
			continue
		}
		count++

		n := normalizeName(pos.Name)
		symbol := prices.NameToSymbol[n]
		if symbol == "" {
			continue
		}

		rec, ok := prices.BySymbol[symbol]
		if !ok {
			continue
		}

		found++
		total += pos.Units * rec.Nav
	}

	pricesUpdatedAt := ""
	if !prices.UpdatedAt.IsZero() {
		pricesUpdatedAt = prices.UpdatedAt.UTC().Format(time.RFC3339)
	}

	positionsUpdatedAt := ""
	if !positions.UpdatedAt.IsZero() {
		positionsUpdatedAt = positions.UpdatedAt.UTC().Format(time.RFC3339)
	}

	return entity.PortfolioSummary{
		PricesUpdatedAt:    pricesUpdatedAt,
		PositionsUpdatedAt: positionsUpdatedAt,
		Count:              count,
		Found:              found,
		TotalValue:         total,
	}, nil
}

// FundBySymbol returns the latest cached record for a given symbol.
func (q *QueryService) FundBySymbol(ctx context.Context, symbol string) (entity.CacheRecord, bool, error) {
	symbol = strings.TrimSpace(symbol)
	if symbol == "" {
		return entity.CacheRecord{}, false, nil
	}

	state, err := q.cacheRepo.Load(ctx)
	if err != nil {
		return entity.CacheRecord{}, false, err
	}

	rec, ok := state.BySymbol[symbol]
	return rec, ok, nil
}

// FundByName returns the latest cached record for a given fund name.
func (q *QueryService) FundByName(ctx context.Context, name string) (entity.CacheRecord, bool, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return entity.CacheRecord{}, false, nil
	}

	state, err := q.cacheRepo.Load(ctx)
	if err != nil {
		return entity.CacheRecord{}, false, err
	}

	symbol := state.NameToSymbol[normalizeName(name)]
	if symbol == "" {
		return entity.CacheRecord{}, false, nil
	}

	rec, ok := state.BySymbol[symbol]
	return rec, ok, nil
}
