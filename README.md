# Investment Tracker

[![Go](https://img.shields.io/badge/go-1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Tests](https://github.com/<YOUR_GITHUB>/<YOUR_REPO>/actions/workflows/ci.yml/badge.svg)](https://github.com/<YOUR_GITHUB>/<YOUR_REPO>/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/<YOUR_GITHUB>/<YOUR_REPO>)](https://goreportcard.com/report/github.com/<YOUR_GITHUB>/<YOUR_REPO>)

Small service for:
- Importing portfolio transactions from CSV (e.g. Bibit export).
- Computing the latest unit positions per product (negative units are clamped to 0).
- Fetching the latest NAV from an external source (currently: Bibit) and caching the result.
- Computing portfolio value summary based on positions + latest NAV.

This project ships two binaries:
- `cmd/http`: HTTP API for import & query.
- `cmd/cron`: scheduler for automatic cache refresh.

## Requirements

- Go 1.22+

## Quick Start

1) Run the HTTP API:

```bash
go run ./cmd/http
```

Defaults to listening on `:3000` (see configuration).

2) Check health:

```bash
curl -sS http://localhost:3000/health
```

3) Import portfolio CSV:

```bash
curl -sS -X POST \
  -F "file=@./data/portfolio.csv" \
  http://localhost:3000/portfolio/import
```

4) Refresh prices + view portfolio summary:

```bash
curl -sS "http://localhost:3000/portfolio?refresh=1"
```

## Cron (Auto Refresh)

Run the scheduler:

```bash
go run ./cmd/cron
```

The scheduler triggers cache updates based on `cron.update_price.every_minutes` and `cron.update_price.mode`.

## Configuration

Configuration is read from `./configs/config.yaml` and can be overridden via environment variables.

File: [configs/config.yaml](file:///Users/faruq.rahmadani/workspace/personal/investment_tracker/configs/config.yaml)

Supported environment variables:
- `PORT` (default `3000`)
- `PORTFOLIO_CSV_PATH` (default `./data/portfolio.csv`)
- `CACHE_PATH` (default `./data/nav_cache.json`)
- `PORTFOLIO_POSITIONS_PATH` (default `./data/portfolio_positions.json`)
- `CRON_UPDATE_PRICE_MODE` (`portfolio` or `all`)
- `CRON_UPDATE_PRICE_EVERY_MINUTES`
- `CRON_UPDATE_PRICE_RUN_ON_START`
- `BIBIT_LIMIT` (default `100`)
- `MAX_PAGES` (default `0`, unlimited)
- `PORTFOLIO_CONCURRENCY` (default `5`)
- `PER_FUND_TIMEOUT_SECONDS` (default `15`)

## HTTP API

Routes are defined in: [routes.go](file:///Users/faruq.rahmadani/workspace/personal/investment_tracker/internal/handlers/httpapi/routes.go)

### GET /health

```bash
curl -sS http://localhost:3000/health
```

### GET /portfolio

Query params:
- `refresh=1` triggers a `portfolio` cache update before computing the summary.

```bash
curl -sS "http://localhost:3000/portfolio"
curl -sS "http://localhost:3000/portfolio?refresh=1"
```

The summary response uses `entity.PortfolioSummary`.

### POST /portfolio/import

Upload a CSV via multipart form field `file`.

```bash
curl -sS -X POST \
  -F "file=@./data/portfolio.csv" \
  http://localhost:3000/portfolio/import
```

The CSV must include these columns (header names are normalized):
- `Product`
- `Unit`
- `Transaction`

### GET /fund

Use one of:
- `?symbol=...`
- `?name=...`

```bash
curl -sS "http://localhost:3000/fund?symbol=ABCD"
curl -sS "http://localhost:3000/fund?name=Fund%20Name"
```

### POST /update

Request body:
```json
{ "mode": "portfolio" }
```

```bash
curl -sS -X POST http://localhost:3000/update \
  -H 'Content-Type: application/json' \
  -d '{"mode":"portfolio"}'
```

Valid modes:
- `portfolio`: update prices based on the fund list from the portfolio source (CSV repo).
- `all`: crawl all products (bounded by `bibit_limit` and `max_pages`).

## Data Files

Default outputs (see `configs/config.yaml`):
- `./data/portfolio_positions.json`: latest per-product unit snapshot.
- `./data/nav_cache.json`: latest NAV cache per symbol.

## Project Layout (Short)

- `internal/entity`: domain models + shared DTOs (e.g. `CacheState`, `PortfolioSummary`).
- `internal/repositories`: data access (file-backed) + price source integration (Bibit).
- `internal/services`: business logic (position import, cache update, query).
- `internal/handlers/httpapi`: server + routing.
- `internal/handlers/httpapi/controller`: controller per area (health/portfolio/price).
- `internal/handlers/cron`: scheduler for periodic cache updates.

## Development

```bash
gofmt -w .
go test ./...
go vet ./...
```
