package entity

import "time"

// PortfolioTransaction represents a single buy/sell transaction used to compute positions.
type PortfolioTransaction struct {
	Product         string
	Units           float64
	TransactionType string
}

// PortfolioPosition represents the current unit balance for a fund.
type PortfolioPosition struct {
	Name  string  `json:"name"`
	Units float64 `json:"units"`
}

// PortfolioPositionsState represents the latest persisted portfolio positions snapshot.
type PortfolioPositionsState struct {
	Source    string                       `json:"source"`
	UpdatedAt time.Time                    `json:"updatedAt"`
	ByName    map[string]PortfolioPosition `json:"byName"`
}

// PortfolioImportResult summarizes the result of an import operation.
type PortfolioImportResult struct {
	Source     string  `json:"source"`
	Rows       int     `json:"rows"`
	Funds      int     `json:"funds"`
	TotalUnits float64 `json:"totalUnits"`
	UpdatedAt  string  `json:"updatedAt"`
}
