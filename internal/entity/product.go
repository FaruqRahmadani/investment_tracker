package entity

// CurrencyExchange represents the fund currency and exchange rate.
type CurrencyExchange struct {
	ExchangeRate float64 `json:"exchange_rate"`
	Currency     string  `json:"currency"`
}

// Nav represents a net asset value point for a fund on a specific date.
type Nav struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

// Product represents a Bibit product and its latest NAV information.
type Product struct {
	ID              int              `json:"id"`
	Symbol          string           `json:"symbol"`
	Name            string           `json:"name"`
	Type            string           `json:"type"`
	Currency        CurrencyExchange `json:"currency_exchange"`
	Nav             Nav              `json:"nav"`
	InstrumentGroup int              `json:"instrument_group"`
	Tradeable       BoolFlag         `json:"tradeable"`
	Sharia          BoolFlag         `json:"sharia"`
	ETF             BoolFlag         `json:"etf"`
}
