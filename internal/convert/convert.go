// Package convert coordinates fetching (with caching) and performs currency
// conversions.
package convert

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/N729584/exchange-cli/internal/api"
	"github.com/N729584/exchange-cli/internal/cache"
	"github.com/charmbracelet/log"
)

// maxRateAge is how long cached rates are reused before an automatic refresh.
const maxRateAge = time.Hour

// Service resolves rates using a client backed by an on-disk daily cache.
type Service struct {
	client *api.Client
	store  *cache.Store
	logger *log.Logger
}

// NewService wires together the API client, cache store and logger.
func NewService(client *api.Client, store *cache.Store, logger *log.Logger) *Service {
	return &Service{client: client, store: store, logger: logger}
}

// Rates returns the latest rates for base. Unless refresh is true, a cache
// entry downloaded earlier the same day is reused. Freshly downloaded rates
// are always cached for the full set of currencies.
func (s *Service) Rates(ctx context.Context, base string, refresh bool) (*api.Rates, error) {
	base = strings.ToUpper(strings.TrimSpace(base))

	if !refresh {
		if cached, ok := s.store.Get(base); ok {
			if age := time.Since(cached.FetchedAt); age < maxRateAge {
				s.logger.Debug("using cached rates", "base", base, "date", cached.Date, "age", age)
				return cached, nil
			}
			s.logger.Debug("cached rates older than max age; refreshing",
				"base", base, "fetched_at", cached.FetchedAt, "max_age", maxRateAge)
		}
	}

	s.logger.Debug("downloading rates", "base", base, "refresh", refresh)
	rates, err := s.client.FetchRates(ctx, base, nil)
	if err != nil {
		return nil, err
	}

	if err := s.store.Put(rates); err != nil {
		// Caching failures should not break the command; log and continue.
		s.logger.Warn("failed to cache rates", "err", err)
	}
	return rates, nil
}

// Conversion is the result of converting an amount from one currency to another.
type Conversion struct {
	Amount    float64   `json:"amount"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Rate      float64   `json:"rate"`
	Result    float64   `json:"result"`
	Date      string    `json:"date"`
	FetchedAt time.Time `json:"-"` // when the underlying rates were downloaded
}

// Convert converts amount from the rates' base currency into each target.
// Targets are matched case-insensitively; the base currency maps to itself.
func Convert(rates *api.Rates, amount float64, targets []string) ([]Conversion, error) {
	if rates == nil {
		return nil, fmt.Errorf("no rates available")
	}

	out := make([]Conversion, 0, len(targets))
	for _, t := range targets {
		to := strings.ToUpper(strings.TrimSpace(t))
		if to == "" {
			continue
		}

		rate, ok := lookup(rates, to)
		if !ok {
			return nil, fmt.Errorf("unknown or unsupported currency %q for base %s", to, rates.Base)
		}

		out = append(out, Conversion{
			Amount:    amount,
			From:      rates.Base,
			To:        to,
			Rate:      rate,
			Result:    amount * rate,
			Date:      rates.Date,
			FetchedAt: rates.FetchedAt,
		})
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("no target currencies specified")
	}
	return out, nil
}

// lookup resolves the rate for a target currency, treating the base as 1.0.
func lookup(rates *api.Rates, to string) (float64, bool) {
	if to == rates.Base {
		return 1, true
	}
	rate, ok := rates.Rates[to]
	return rate, ok
}
