// Package portfolio provides file-backed portfolio data sources.
package portfolio

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

// CSVPortfolioRepo reads fund names from a Bibit portfolio CSV export file.
type CSVPortfolioRepo struct {
	path string
}

// NewCSVPortfolioRepo constructs a CSVPortfolioRepo for the given CSV file path.
func NewCSVPortfolioRepo(path string) *CSVPortfolioRepo {
	return &CSVPortfolioRepo{path: path}
}

func normalizeHeader(s string) string {
	return strings.ToLower(strings.TrimSpace(strings.Join(strings.Fields(s), " ")))
}

func normalizeValue(s string) string {
	return strings.ToLower(strings.TrimSpace(strings.Join(strings.Fields(s), " ")))
}

// ListFundNames returns unique mutual fund names found in the CSV file.
func (s *CSVPortfolioRepo) ListFundNames(ctx context.Context) ([]string, error) {
	_ = ctx

	f, err := os.Open(s.path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	r.TrimLeadingSpace = true

	header, err := r.Read()
	if err != nil {
		return nil, err
	}

	idxProduk := -1
	idxTipeProduk := -1

	for i := range header {
		h := normalizeHeader(header[i])
		switch {
		case strings.HasPrefix(h, "prod") && !strings.Contains(h, "type") && !strings.HasPrefix(h, "ti"):
			idxProduk = i
		case strings.Contains(h, "prod") && (strings.Contains(h, "type") || strings.HasPrefix(h, "ti")):
			idxTipeProduk = i
		}
	}

	if idxProduk < 0 {
		return nil, fmt.Errorf("product column not found in %s", s.path)
	}

	names := make(map[string]struct{})

	for {
		row, err := r.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		if len(row) <= idxProduk {
			continue
		}

		name := strings.TrimSpace(row[idxProduk])
		if name == "" {
			continue
		}

		if idxTipeProduk >= 0 && idxTipeProduk < len(row) {
			tp := normalizeValue(row[idxTipeProduk])
			if tp != "" && tp != "mutual fund" && tp != "fund" && !strings.HasPrefix(tp, "reksa") {
				continue
			}
		}

		names[name] = struct{}{}
	}

	out := make([]string, 0, len(names))
	for name := range names {
		out = append(out, name)
	}

	return out, nil
}
