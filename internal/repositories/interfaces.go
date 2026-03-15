// Package repositories defines the persistence and external data source interfaces.
package repositories

import (
	"context"

	"github.com/FaruqRahmadani/investment_tracker/internal/entity"
)

// ListProductsRequest specifies filters and pagination for product listing queries.
type ListProductsRequest struct {
	Name  string
	Page  int
	Limit int
}

// PriceRepository provides access to fund products and latest NAV information.
type PriceRepository interface {
	ListProducts(ctx context.Context, req ListProductsRequest) ([]entity.Product, error)
}

// PortfolioRepository provides access to portfolio reference data, such as fund names.
type PortfolioRepository interface {
	ListFundNames(ctx context.Context) ([]string, error)
}

// CacheRepository persists and loads the latest price cache state.
type CacheRepository interface {
	Load(ctx context.Context) (entity.CacheState, error)
	Save(ctx context.Context, state entity.CacheState) error
}

// PortfolioPositionsRepository persists and loads the latest portfolio positions snapshot.
type PortfolioPositionsRepository interface {
	Load(ctx context.Context) (entity.PortfolioPositionsState, error)
	Save(ctx context.Context, state entity.PortfolioPositionsState) error
}
