package cache

import (
	"testing"
	"time"

	"github.com/N729584/exchange-cli/internal/api"
)

func fixedClock(day string) func() time.Time {
	return func() time.Time {
		t, _ := time.Parse("2006-01-02", day)
		return t
	}
}

func sampleRates() *api.Rates {
	return &api.Rates{
		Base:  "EUR",
		Date:  "2026-08-04",
		Rates: map[string]float64{"USD": 1.15},
	}
}

func TestPutThenGetSameDay(t *testing.T) {
	t.Parallel()

	store := NewWithDir(t.TempDir())
	store.now = fixedClock("2026-08-04")

	if err := store.Put(sampleRates()); err != nil {
		t.Fatalf("Put: %v", err)
	}

	got, ok := store.Get("EUR")
	if !ok {
		t.Fatal("expected fresh cache hit")
	}
	if got.Rates["USD"] != 1.15 {
		t.Errorf("USD rate = %v, want 1.15", got.Rates["USD"])
	}
}

func TestGetStaleAfterDayChange(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	store := NewWithDir(dir)
	store.now = fixedClock("2026-08-04")
	if err := store.Put(sampleRates()); err != nil {
		t.Fatalf("Put: %v", err)
	}

	// Simulate reading on the following day.
	next := NewWithDir(dir)
	next.now = fixedClock("2026-08-05")
	if _, ok := next.Get("EUR"); ok {
		t.Fatal("expected stale cache miss on a new day")
	}
}

func TestGetMissingIsMiss(t *testing.T) {
	t.Parallel()

	store := NewWithDir(t.TempDir())
	if _, ok := store.Get("EUR"); ok {
		t.Fatal("expected miss for missing cache file")
	}
}

func TestPutNil(t *testing.T) {
	t.Parallel()

	store := NewWithDir(t.TempDir())
	if err := store.Put(nil); err == nil {
		t.Fatal("expected error caching nil rates")
	}
}
