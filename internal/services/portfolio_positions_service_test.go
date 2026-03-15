package services

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/FaruqRahmadani/investment_tracker/internal/entity"
	"github.com/FaruqRahmadani/investment_tracker/internal/repositories/portfolio"
)

// TestPortfolioPositionsService_UpsertLatestFromTransactions verifies aggregation and persistence.
func TestPortfolioPositionsService_UpsertLatestFromTransactions(t *testing.T) {
	tmp, err := os.CreateTemp("", "positions-*.json")
	if err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()
	defer os.Remove(tmp.Name())

	repo := portfolio.NewFilePositionsRepo(tmp.Name())
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	svc := NewPortfolioPositionsService(repo, logger)

	txns := []entity.PortfolioTransaction{
		{Product: "Fund A", Units: 10, TransactionType: "buy"},
		{Product: "Fund A", Units: 3, TransactionType: "sell"},
		{Product: "Fund B", Units: 2, TransactionType: "buy"},
	}

	state, _, err := svc.UpsertLatestFromTransactions(context.Background(), "bibit", txns)
	if err != nil {
		t.Fatal(err)
	}

	a := state.ByName[normalizeName("Fund A")]
	if a.Units != 7 {
		t.Fatalf("expected Fund A units 7, got %v", a.Units)
	}
	b := state.ByName[normalizeName("Fund B")]
	if b.Units != 2 {
		t.Fatalf("expected Fund B units 2, got %v", b.Units)
	}

	loaded, err := repo.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ByName[normalizeName("Fund A")].Units != 7 {
		t.Fatalf("expected saved Fund A units 7, got %v", loaded.ByName[normalizeName("Fund A")].Units)
	}
}

// TestPortfolioPositionsService_ClampsNegativeAndEpsilonToZero verifies normalization after aggregation.
func TestPortfolioPositionsService_ClampsNegativeAndEpsilonToZero(t *testing.T) {
	tmp, err := os.CreateTemp("", "positions-*.json")
	if err != nil {
		t.Fatal(err)
	}
	_ = tmp.Close()
	defer os.Remove(tmp.Name())

	repo := portfolio.NewFilePositionsRepo(tmp.Name())
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	svc := NewPortfolioPositionsService(repo, logger)

	txns := []entity.PortfolioTransaction{
		{Product: "Fund Neg", Units: 1, TransactionType: "sell"},
		{Product: "Fund Eps", Units: 1, TransactionType: "buy"},
		{Product: "Fund Eps", Units: 1 + 1e-12, TransactionType: "sell"},
	}

	state, _, err := svc.UpsertLatestFromTransactions(context.Background(), "bibit", txns)
	if err != nil {
		t.Fatal(err)
	}

	if state.ByName[normalizeName("Fund Neg")].Units != 0 {
		t.Fatalf("expected Fund Neg units 0, got %v", state.ByName[normalizeName("Fund Neg")].Units)
	}
	if state.ByName[normalizeName("Fund Eps")].Units != 0 {
		t.Fatalf("expected Fund Eps units 0, got %v", state.ByName[normalizeName("Fund Eps")].Units)
	}
}
