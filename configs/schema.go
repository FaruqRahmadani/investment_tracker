package configs

// Schema holds runtime configuration loaded from config files and environment variables.
type Schema struct {
	Port                   int    `mapstructure:"port"`
	PortfolioCSVPath       string `mapstructure:"portfolio_csv_path"`
	CachePath              string `mapstructure:"cache_path"`
	PortfolioPositionsPath string `mapstructure:"portfolio_positions_path"`
	BibitLimit             int    `mapstructure:"bibit_limit"`
	MaxPages               int    `mapstructure:"max_pages"`
	PortfolioConcurrency   int    `mapstructure:"portfolio_concurrency"`
	PerFundTimeoutSeconds  int    `mapstructure:"per_fund_timeout_seconds"`
	Cron                   Cron   `mapstructure:"cron"`
}

type Cron struct {
	UpdatePrice UpdatePrice `mapstructure:"update_price"`
}

type UpdatePrice struct {
	EveryMinutes int    `mapstructure:"every_minutes"`
	Mode         string `mapstructure:"mode"`
	RunOnStart   bool   `mapstructure:"run_on_start"`
}
