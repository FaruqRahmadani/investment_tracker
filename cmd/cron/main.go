// Package main starts the cron scheduler binary.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/FaruqRahmadani/investment_tracker/configs"
	cronhandler "github.com/FaruqRahmadani/investment_tracker/internal/handlers/cron"
	"github.com/FaruqRahmadani/investment_tracker/internal/repositories/cache"
	"github.com/FaruqRahmadani/investment_tracker/internal/repositories/portfolio"
	"github.com/FaruqRahmadani/investment_tracker/internal/repositories/price_tracker/bibit"
	"github.com/FaruqRahmadani/investment_tracker/internal/services"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := configs.Load()
	if err != nil {
		logger.Error("invalid config", "error", err)
		os.Exit(1)
	}

	httpClient := &http.Client{Timeout: 20 * time.Second}
	priceRepo := bibit.NewBibitPriceRepo(httpClient)
	cacheRepo := cache.NewFileCacheRepo(cfg.CachePath)
	positionsRepo := portfolio.NewFilePositionsRepo(cfg.PortfolioPositionsPath)

	tracker := services.NewTrackerService(priceRepo, positionsRepo, cacheRepo, logger, services.TrackerOptions{
		BibitLimit:            cfg.BibitLimit,
		MaxPages:              cfg.MaxPages,
		PortfolioConcurrency:  cfg.PortfolioConcurrency,
		PerFundTimeoutSeconds: cfg.PerFundTimeoutSeconds,
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cron := cronhandler.NewController(cronhandler.Dependencies{
		Logger:  logger,
		Config:  cfg,
		Tracker: tracker,
	})

	if started := cronhandler.RegisterRoutes(ctx, cron); started {
		<-ctx.Done()
	}
}
