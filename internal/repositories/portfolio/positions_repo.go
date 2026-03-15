package portfolio

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/FaruqRahmadani/investment_tracker/internal/entity"
)

// FilePositionsRepo stores and loads PortfolioPositionsState from a JSON file.
type FilePositionsRepo struct {
	path string
}

// NewFilePositionsRepo constructs a FilePositionsRepo for the given JSON file path.
func NewFilePositionsRepo(path string) *FilePositionsRepo {
	return &FilePositionsRepo{path: path}
}

// Load reads PortfolioPositionsState from disk or returns an empty state if the file does not exist.
func (s *FilePositionsRepo) Load(ctx context.Context) (entity.PortfolioPositionsState, error) {
	_ = ctx

	b, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return entity.PortfolioPositionsState{
				Source:    "bibit",
				UpdatedAt: time.Time{},
				ByName:    map[string]entity.PortfolioPosition{},
			}, nil
		}
		return entity.PortfolioPositionsState{}, err
	}

	var state entity.PortfolioPositionsState
	if err := json.Unmarshal(b, &state); err != nil {
		return entity.PortfolioPositionsState{
			Source:    "bibit",
			UpdatedAt: time.Time{},
			ByName:    map[string]entity.PortfolioPosition{},
		}, nil
	}

	if state.Source == "" {
		state.Source = "bibit"
	}
	if state.ByName == nil {
		state.ByName = map[string]entity.PortfolioPosition{}
	}

	return state, nil
}

// Save writes PortfolioPositionsState to disk atomically.
func (s *FilePositionsRepo) Save(ctx context.Context, state entity.PortfolioPositionsState) error {
	_ = ctx

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	b, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')

	tmpPath := s.path + ".tmp"
	if err := os.WriteFile(tmpPath, b, 0o644); err != nil {
		return err
	}

	return os.Rename(tmpPath, s.path)
}

// ListFundNames returns fund names with positive unit balances.
func (s *FilePositionsRepo) ListFundNames(ctx context.Context) ([]string, error) {
	state, err := s.Load(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(state.ByName))
	for _, pos := range state.ByName {
		if pos.Units <= 0 {
			continue
		}
		if strings.TrimSpace(pos.Name) == "" {
			continue
		}
		out = append(out, pos.Name)
	}
	sort.Strings(out)
	return out, nil
}
