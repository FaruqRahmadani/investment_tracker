// Package bibit implements access to Bibit's product listing API.
package bibit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/FaruqRahmadani/investment_tracker/internal/entity"
	"github.com/FaruqRahmadani/investment_tracker/internal/repositories"
)

// PriceRepo implements repositories.PriceRepository using Bibit's HTTP API.
type PriceRepo struct {
	httpClient *http.Client
}

// NewBibitPriceRepo constructs a PriceRepo.
func NewBibitPriceRepo(httpClient *http.Client) *PriceRepo {
	return &PriceRepo{httpClient: httpClient}
}

type listResponse struct {
	Message string `json:"message"`
	Data    string `json:"data"`
}

// ListProducts retrieves a page of products from Bibit, optionally filtered by name.
func (c *PriceRepo) ListProducts(ctx context.Context, req repositories.ListProductsRequest) ([]entity.Product, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 100
	}

	u, _ := url.Parse("https://api.bibit.id/products/list")
	q := u.Query()
	q.Set("name", req.Name)
	q.Set("page", strconv.Itoa(page))
	q.Set("limit", strconv.Itoa(limit))
	q.Set("sort_by", "7")
	q.Set("sort", "asc")
	u.RawQuery = q.Encode()

	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		products, err := c.listOnce(ctx, u.String())
		if err == nil {
			return products, nil
		}
		lastErr = err
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		time.Sleep(time.Duration(attempt*attempt) * 300 * time.Millisecond)
	}

	return nil, lastErr
}

func (c *PriceRepo) listOnce(ctx context.Context, urlStr string) ([]entity.Product, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Origin", "https://bibit.id")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var e listResponse
		_ = json.Unmarshal(body, &e)
		msg := strings.TrimSpace(e.Message)
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("bibit error: %s", msg)
	}

	var lr listResponse
	if err := json.Unmarshal(body, &lr); err != nil {
		return nil, err
	}

	plain, err := decryptPayload(lr.Data)
	if err != nil {
		return nil, err
	}

	var products []entity.Product
	if err := json.Unmarshal(plain, &products); err != nil {
		return nil, err
	}

	return products, nil
}
