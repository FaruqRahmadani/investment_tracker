// Package configs provides application configuration loading and validation.
package configs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/FaruqRahmadani/investment_tracker/internal/constant"
	"github.com/spf13/viper"
)

// Load reads configuration from config.yaml in the project root or ~/.investment_tracker, plus environment variables.
func Load() (Schema, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	v.SetConfigName("config")
	v.AddConfigPath(".")
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		v.AddConfigPath(filepath.Join(home, ".investment_tracker"))
	}

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := v.ReadInConfig(); err != nil {
		var notFoundErr viper.ConfigFileNotFoundError
		if !errors.As(err, &notFoundErr) {
			return Schema{}, err
		}
	}

	var cfg Schema
	if err := v.Unmarshal(&cfg); err != nil {
		return Schema{}, err
	}

	if err := cfg.validate(); err != nil {
		return Schema{}, err
	}

	return cfg, nil
}

// ListenAddr returns the TCP listen address derived from Config.Port.
func (c Schema) ListenAddr() string {
	return fmt.Sprintf(":%d", c.Port)
}

func (c Schema) validate() error {
	if c.Port <= 0 {
		return fmt.Errorf("port must be a positive integer")
	}

	mode := strings.ToLower(strings.TrimSpace(c.Cron.UpdatePrice.Mode))
	if mode == "" {
		return fmt.Errorf("cron.update_price.mode is required")
	}
	if mode != constant.UpdateModePortfolio && mode != constant.UpdateModeAll {
		return fmt.Errorf("cron.update_price.mode must be %s or %s", constant.UpdateModePortfolio, constant.UpdateModeAll)
	}

	if strings.TrimSpace(c.PortfolioCSVPath) == "" {
		return fmt.Errorf("portfolio_csv_path is required")
	}
	if strings.TrimSpace(c.CachePath) == "" {
		return fmt.Errorf("cache_path is required")
	}
	if strings.TrimSpace(c.PortfolioPositionsPath) == "" {
		return fmt.Errorf("portfolio_positions_path is required")
	}

	if c.BibitLimit <= 0 {
		return fmt.Errorf("bibit_limit must be positive")
	}
	if c.MaxPages < 0 {
		return fmt.Errorf("max_pages must be non-negative")
	}
	if c.PortfolioConcurrency <= 0 {
		return fmt.Errorf("portfolio_concurrency must be positive")
	}
	if c.PerFundTimeoutSeconds <= 0 {
		return fmt.Errorf("per_fund_timeout_seconds must be positive")
	}
	if c.Cron.UpdatePrice.EveryMinutes < 0 {
		return fmt.Errorf("cron.update_price.every_minutes must be non-negative")
	}

	return nil
}
