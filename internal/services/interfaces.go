package services

import (
	"context"

	"github.com/FaruqRahmadani/investment_tracker/internal/entity"
)

// Tracker defines the update operations used by handlers.
type Tracker interface {
	Update(ctx context.Context, mode string) (entity.CacheUpdateResult, error)
}

// Query defines read operations over cached prices and persisted positions.
type Query interface {
	Portfolio(ctx context.Context) (entity.PortfolioSummary, error)
	FundBySymbol(ctx context.Context, symbol string) (entity.CacheRecord, bool, error)
	FundByName(ctx context.Context, name string) (entity.CacheRecord, bool, error)
}

// PortfolioPositions defines operations for persisting the latest unit positions.
type PortfolioPositions interface {
	UpsertLatestFromTransactions(ctx context.Context, source string, txns []entity.PortfolioTransaction) (entity.PortfolioPositionsState, entity.PortfolioImportResult, error)
	Load(ctx context.Context) (entity.PortfolioPositionsState, error)
}
