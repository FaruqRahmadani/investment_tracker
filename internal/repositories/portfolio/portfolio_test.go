package portfolio

import (
	"context"
	"os"
	"testing"
)

// TestCSVPortfolioRepo_ListFundNames verifies fund name extraction from a portfolio CSV file.
func TestCSVPortfolioRepo_ListFundNames(t *testing.T) {
	tmp, err := os.CreateTemp("", "portfolio-*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmp.Name())

	content := "Transaction Date,Product,Product Type\n" +
		"2020-01-01,Fund A,Mutual Fund\n" +
		"2020-01-02,Fund B,Mutual Fund\n" +
		"2020-01-03,Fund A,Mutual Fund\n" +
		"2020-01-04,Stock X,Stock\n"

	if _, err := tmp.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := tmp.Close(); err != nil {
		t.Fatal(err)
	}

	src := NewCSVPortfolioRepo(tmp.Name())
	names, err := src.ListFundNames(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if len(names) != 2 {
		t.Fatalf("expected 2 names, got %d", len(names))
	}

	found := map[string]bool{}
	for _, n := range names {
		found[n] = true
	}

	if !found["Fund A"] || !found["Fund B"] {
		t.Fatalf("unexpected names: %#v", names)
	}
}
