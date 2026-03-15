package services

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/FaruqRahmadani/investment_tracker/internal/constant"
	"github.com/FaruqRahmadani/investment_tracker/internal/entity"
	"github.com/FaruqRahmadani/investment_tracker/internal/repositories"
)

// TrackerService updates and persists the latest NAV cache.
type TrackerService struct {
	priceRepo     repositories.PriceRepository
	portfolioRepo repositories.PortfolioRepository
	cacheRepo     repositories.CacheRepository
	logger        *slog.Logger

	bibitLimit     int
	maxPages       int
	concurrency    int
	perFundTimeout time.Duration

	mu       sync.Mutex
	inFlight *inFlightUpdate
}

type inFlightUpdate struct {
	done chan struct{}
	err  error
	res  entity.CacheUpdateResult
}

// TrackerOptions configures TrackerService behavior.
type TrackerOptions struct {
	BibitLimit            int
	MaxPages              int
	PortfolioConcurrency  int
	PerFundTimeoutSeconds int
}

// NewTrackerService constructs a TrackerService.
func NewTrackerService(priceRepo repositories.PriceRepository, portfolioRepo repositories.PortfolioRepository, cacheRepo repositories.CacheRepository, logger *slog.Logger, opts TrackerOptions) *TrackerService {
	limit := opts.BibitLimit
	if limit <= 0 {
		limit = 100
	}
	concurrency := opts.PortfolioConcurrency
	if concurrency <= 0 {
		concurrency = 5
	}
	timeout := time.Duration(opts.PerFundTimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 15 * time.Second
	}

	return &TrackerService{
		priceRepo:      priceRepo,
		portfolioRepo:  portfolioRepo,
		cacheRepo:      cacheRepo,
		logger:         logger,
		bibitLimit:     limit,
		maxPages:       opts.MaxPages,
		concurrency:    concurrency,
		perFundTimeout: timeout,
	}
}

// Update refreshes the latest fund prices using the given mode ("portfolio" or "all").
func (s *TrackerService) Update(ctx context.Context, mode string) (entity.CacheUpdateResult, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = constant.UpdateModePortfolio
	}
	if mode != constant.UpdateModePortfolio && mode != constant.UpdateModeAll {
		return entity.CacheUpdateResult{}, fmt.Errorf("mode must be %s or %s", constant.UpdateModePortfolio, constant.UpdateModeAll)
	}

	s.mu.Lock()
	if s.inFlight != nil {
		in := s.inFlight
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return entity.CacheUpdateResult{}, ctx.Err()
		case <-in.done:
			return in.res, in.err
		}
	}

	in := &inFlightUpdate{done: make(chan struct{})}
	s.inFlight = in
	s.mu.Unlock()

	go func() {
		defer close(in.done)
		res, err := s.updateOnce(ctx, mode)
		in.res = res
		in.err = err

		s.mu.Lock()
		s.inFlight = nil
		s.mu.Unlock()
	}()

	select {
	case <-ctx.Done():
		return entity.CacheUpdateResult{}, ctx.Err()
	case <-in.done:
		return in.res, in.err
	}
}

func (s *TrackerService) updateOnce(ctx context.Context, mode string) (entity.CacheUpdateResult, error) {
	state, err := s.cacheRepo.Load(ctx)
	if err != nil {
		return entity.CacheUpdateResult{}, err
	}

	switch mode {
	case constant.UpdateModeAll:
		return s.updateAll(ctx, state)
	default:
		return s.updatePortfolio(ctx, state)
	}
}

func (s *TrackerService) updatePortfolio(ctx context.Context, state entity.CacheState) (entity.CacheUpdateResult, error) {
	names, err := s.portfolioRepo.ListFundNames(ctx)
	if err != nil {
		return entity.CacheUpdateResult{}, err
	}

	if state.BySymbol == nil {
		state.BySymbol = map[string]entity.CacheRecord{}
	}
	if state.NameToSymbol == nil {
		state.NameToSymbol = map[string]string{}
	}

	type itemResult struct {
		name string
		rec  entity.CacheRecord
		err  error
	}

	jobs := make(chan string)
	results := make(chan itemResult)

	workers := s.concurrency
	if workers > len(names) {
		workers = len(names)
	}

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for name := range jobs {
				rec, err := s.fetchLatestByName(ctx, name)
				results <- itemResult{name: name, rec: rec, err: err}
			}
		}()
	}

	go func() {
		for _, name := range names {
			jobs <- name
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	var updated int
	failures := make([]entity.CacheUpdateFailureItem, 0)

	for res := range results {
		if res.err != nil {
			failures = append(failures, entity.CacheUpdateFailureItem{Name: res.name, Error: res.err.Error()})
			s.logger.Warn("fund update failed", "name", res.name, "error", res.err)
			continue
		}
		state.BySymbol[res.rec.Symbol] = res.rec
		state.NameToSymbol[normalizeName(res.name)] = res.rec.Symbol
		updated++
	}

	state.Source = "bibit"
	state.UpdatedAt = time.Now().UTC()
	if err := s.cacheRepo.Save(ctx, state); err != nil {
		return entity.CacheUpdateResult{}, err
	}

	return entity.CacheUpdateResult{
		Mode:     "portfolio",
		Updated:  updated,
		Failed:   len(failures),
		Failures: failures,
	}, nil
}

func (s *TrackerService) updateAll(ctx context.Context, state entity.CacheState) (entity.CacheUpdateResult, error) {
	if state.BySymbol == nil {
		state.BySymbol = map[string]entity.CacheRecord{}
	}
	if state.NameToSymbol == nil {
		state.NameToSymbol = map[string]string{}
	}

	page := 1
	updated := 0

	for {
		if s.maxPages > 0 && page > s.maxPages {
			break
		}

		products, err := s.priceRepo.ListProducts(ctx, repositories.ListProductsRequest{
			Name:  "",
			Page:  page,
			Limit: s.bibitLimit,
		})
		if err != nil {
			return entity.CacheUpdateResult{}, err
		}
		if len(products) == 0 {
			break
		}

		for _, p := range products {
			rec, ok := toCacheRecord(p)
			if !ok {
				continue
			}
			state.BySymbol[rec.Symbol] = rec
			state.NameToSymbol[normalizeName(rec.Name)] = rec.Symbol
			updated++
		}

		page++
	}

	state.Source = "bibit"
	state.UpdatedAt = time.Now().UTC()
	if err := s.cacheRepo.Save(ctx, state); err != nil {
		return entity.CacheUpdateResult{}, err
	}

	return entity.CacheUpdateResult{
		Mode:    "all",
		Updated: updated,
	}, nil
}

func (s *TrackerService) fetchLatestByName(ctx context.Context, name string) (entity.CacheRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, s.perFundTimeout)
	defer cancel()

	products, err := s.priceRepo.ListProducts(ctx, repositories.ListProductsRequest{
		Name:  name,
		Page:  1,
		Limit: 10,
	})
	if err != nil {
		return entity.CacheRecord{}, err
	}

	best := pickBestMatch(products, name)
	if best == nil {
		return entity.CacheRecord{}, fmt.Errorf("product not found")
	}

	rec, ok := toCacheRecord(*best)
	if !ok {
		return entity.CacheRecord{}, fmt.Errorf("NAV not available")
	}

	return rec, nil
}

func normalizeName(s string) string {
	return strings.ToLower(strings.TrimSpace(strings.Join(strings.Fields(s), " ")))
}

func pickBestMatch(products []entity.Product, target string) *entity.Product {
	if len(products) == 0 {
		return nil
	}

	nTarget := normalizeName(target)
	for i := range products {
		if normalizeName(products[i].Name) == nTarget {
			return &products[i]
		}
	}

	bestIdx := 0
	bestScore := -1
	for i := range products {
		n := normalizeName(products[i].Name)
		score := 1
		if strings.Contains(n, nTarget) || strings.Contains(nTarget, n) {
			score = 2
		}
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}

	return &products[bestIdx]
}

func toCacheRecord(p entity.Product) (entity.CacheRecord, bool) {
	if strings.TrimSpace(p.Symbol) == "" {
		return entity.CacheRecord{}, false
	}
	if strings.TrimSpace(p.Name) == "" {
		return entity.CacheRecord{}, false
	}
	if strings.TrimSpace(p.Nav.Date) == "" {
		return entity.CacheRecord{}, false
	}
	if p.Nav.Value == 0 {
		return entity.CacheRecord{}, false
	}

	return entity.CacheRecord{
		Symbol:    p.Symbol,
		Name:      p.Name,
		Type:      p.Type,
		Currency:  p.Currency,
		Nav:       p.Nav.Value,
		NavDate:   p.Nav.Date,
		FetchedAt: time.Now().UTC(),
	}, true
}
