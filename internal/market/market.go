// Package market finds the day's best performing US stock market sector.
//
// Finnhub's free plan has no sector endpoint, so each sector is measured by the SPDR fund that
// tracks it.
package market

import (
	"ai-home-assist/internal/components/httpclient"
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"
)

// DefaultBaseURL is the public Finnhub API.
const DefaultBaseURL = "https://finnhub.io"

type sectorFund struct {
	sector string
	symbol string
}

var sectorFunds = []sectorFund{
	{"technology", "XLK"},
	{"financials", "XLF"},
	{"health care", "XLV"},
	{"energy", "XLE"},
	{"industrials", "XLI"},
	{"consumer discretionary", "XLY"},
	{"consumer staples", "XLP"},
	{"utilities", "XLU"},
	{"materials", "XLB"},
	{"real estate", "XLRE"},
	{"communication services", "XLC"},
}

// Client fetches sector performance.
type Client struct {
	HTTP    *httpclient.Client
	BaseURL string
	APIKey  string
}

// Sector is one sector's move on its latest trading day.
type Sector struct {
	Name          string
	PercentChange float64
	TradedAt      time.Time
}

type quoteResponse struct {
	Price         float64 `json:"c"`
	PercentChange float64 `json:"dp"`
	Timestamp     int64   `json:"t"`
}

// BestSector returns the sector with the highest percent change. It fails if any sector is
// missing, because the missing one could be the best.
func (c *Client) BestSector(ctx context.Context) (*Sector, error) {
	sectors := make([]Sector, len(sectorFunds))
	failures := make([]error, len(sectorFunds))
	var group sync.WaitGroup
	for i, fund := range sectorFunds {
		group.Go(func() {
			sectors[i], failures[i] = c.fetch(ctx, fund)
		})
	}
	group.Wait()
	if err := errors.Join(failures...); err != nil {
		return nil, err
	}

	best := sectors[0]
	for _, sector := range sectors[1:] {
		if sector.PercentChange > best.PercentChange {
			best = sector
		}
	}
	return &best, nil
}

func (c *Client) fetch(ctx context.Context, fund sectorFund) (Sector, error) {
	var quote quoteResponse
	address := c.BaseURL + "/api/v1/quote?symbol=" + url.QueryEscape(fund.symbol)
	headers := map[string]string{"X-Finnhub-Token": c.APIKey}
	if err := c.HTTP.GetJSON(ctx, address, headers, &quote); err != nil {
		return Sector{}, fmt.Errorf("%s: %w", fund.symbol, err)
	}
	// Finnhub answers an unknown symbol with zeros rather than an error.
	if quote.Price == 0 || quote.Timestamp == 0 {
		return Sector{}, fmt.Errorf("%s: no price returned", fund.symbol)
	}
	return Sector{
		Name:          fund.sector,
		PercentChange: quote.PercentChange,
		TradedAt:      time.Unix(quote.Timestamp, 0),
	}, nil
}
