package entity

import "time"

// CacheRecord represents the latest known NAV snapshot for a single fund symbol.
type CacheRecord struct {
	Symbol    string           `json:"symbol"`
	Name      string           `json:"name"`
	Type      string           `json:"type"`
	Currency  CurrencyExchange `json:"currency"`
	Nav       float64          `json:"nav"`
	NavDate   string           `json:"navDate"`
	FetchedAt time.Time        `json:"fetchedAt"`
}

// CacheState represents a persisted cache of fund prices keyed by symbol.
type CacheState struct {
	Source       string                 `json:"source"`
	UpdatedAt    time.Time              `json:"updatedAt"`
	BySymbol     map[string]CacheRecord `json:"bySymbol"`
	NameToSymbol map[string]string      `json:"nameToSymbol"`
}

// CacheUpdateFailureItem captures a per-fund update error.
type CacheUpdateFailureItem struct {
	Name  string `json:"name"`
	Error string `json:"error"`
}

// CacheUpdateResult summarizes the outcome of an update operation.
type CacheUpdateResult struct {
	Mode     string                   `json:"mode"`
	Updated  int                      `json:"updated"`
	Failed   int                      `json:"failed"`
	Failures []CacheUpdateFailureItem `json:"failures,omitempty"`
}

// PortfolioSummary is an aggregated view of the portfolio value based on latest prices.
type PortfolioSummary struct {
	PricesUpdatedAt    string  `json:"pricesUpdatedAt,omitempty"`
	PositionsUpdatedAt string  `json:"positionsUpdatedAt,omitempty"`
	Count              int     `json:"count"`
	Found              int     `json:"found"`
	TotalValue         float64 `json:"totalValue"`
}
