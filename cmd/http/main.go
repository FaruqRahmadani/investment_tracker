// Package main starts the HTTP API server.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/FaruqRahmadani/investment_tracker/configs"
	"github.com/FaruqRahmadani/investment_tracker/internal/handlers/httpapi"
	"github.com/FaruqRahmadani/investment_tracker/internal/handlers/httpapi/controller"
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
	query := services.NewQueryService(positionsRepo, cacheRepo, logger)
	portfolioPositions := services.NewPortfolioPositionsService(positionsRepo, logger)

	e := httpapi.NewEcho()
	healthCtrl := controller.NewHealthController()
	portfolioCtrl := controller.NewPortfolioController(logger, tracker, query, portfolioPositions)
	priceCtrl := controller.NewPriceController(logger, cfg, tracker, query)
	ctrl := controller.NewController(healthCtrl, portfolioCtrl, priceCtrl)

	httpapi.RegisterRoutes(e, ctrl)

	e.Server = &http.Server{
		Addr:              cfg.ListenAddr(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info(
			"http server listening",
			"addr", cfg.ListenAddr(),
			"portfolio_csv", cfg.PortfolioCSVPath,
			"cache_path", cfg.CachePath,
		)
		if err := e.StartServer(e.Server); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_ = e.Shutdown(shutdownCtx)
}
