// Package cache provides file-backed persistence for latest NAV cache data.
package cache

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/FaruqRahmadani/investment_tracker/internal/entity"
)

// FileCacheRepo stores and loads CacheState from a JSON file.
type FileCacheRepo struct {
	path string
}

// NewFileCacheRepo constructs a FileCacheRepo for the given JSON file path.
func NewFileCacheRepo(path string) *FileCacheRepo {
	return &FileCacheRepo{path: path}
}

// Load reads CacheState from disk or returns an empty state if the file does not exist.
func (s *FileCacheRepo) Load(ctx context.Context) (entity.CacheState, error) {
	_ = ctx

	b, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return entity.CacheState{
				Source:       "bibit",
				UpdatedAt:    time.Time{},
				BySymbol:     map[string]entity.CacheRecord{},
				NameToSymbol: map[string]string{},
			}, nil
		}
		return entity.CacheState{}, err
	}

	var state entity.CacheState
	if err := json.Unmarshal(b, &state); err != nil {
		return entity.CacheState{
			Source:       "bibit",
			UpdatedAt:    time.Time{},
			BySymbol:     map[string]entity.CacheRecord{},
			NameToSymbol: map[string]string{},
		}, nil
	}

	if state.Source == "" {
		state.Source = "bibit"
	}
	if state.BySymbol == nil {
		state.BySymbol = map[string]entity.CacheRecord{}
	}
	if state.NameToSymbol == nil {
		state.NameToSymbol = map[string]string{}
	}

	return state, nil
}

// Save writes CacheState to disk atomically.
func (s *FileCacheRepo) Save(ctx context.Context, state entity.CacheState) error {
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
