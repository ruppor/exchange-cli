// Package cache persists downloaded exchange rates on disk so the API is
// queried at most once per day per base currency.
package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/N729584/exchange-cli/internal/api"
)

// entry is the on-disk representation of a cached rates set.
type entry struct {
	Fetched string     `json:"fetched"` // local date (YYYY-MM-DD) the rates were downloaded
	Rates   *api.Rates `json:"rates"`
}

// Store reads and writes cached rates in a directory.
type Store struct {
	dir string
	now func() time.Time
}

// New creates a Store rooted at the user cache directory
// (e.g. ~/Library/Caches/exchange-cli). The directory is created on demand.
func New() (*Store, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("locate cache dir: %w", err)
	}
	return NewWithDir(filepath.Join(base, "exchange-cli")), nil
}

// NewWithDir creates a Store rooted at an explicit directory.
func NewWithDir(dir string) *Store {
	return &Store{dir: dir, now: time.Now}
}

// Dir returns the directory backing the store.
func (s *Store) Dir() string {
	return s.dir
}

// Get returns cached rates for base when they were downloaded today.
// The boolean reports whether a fresh cache entry was found.
func (s *Store) Get(base string) (*api.Rates, bool) {
	path := s.path(base)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}

	var e entry
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, false
	}
	if e.Rates == nil || e.Fetched != s.today() {
		return nil, false
	}
	return e.Rates, true
}

// Put stores rates for their base currency, stamped with today's date.
func (s *Store) Put(rates *api.Rates) error {
	if rates == nil {
		return fmt.Errorf("cannot cache nil rates")
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return fmt.Errorf("create cache dir: %w", err)
	}

	e := entry{Fetched: s.today(), Rates: rates}
	data, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return fmt.Errorf("encode cache: %w", err)
	}

	path := s.path(rates.Base)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write cache: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("finalize cache: %w", err)
	}
	return nil
}

// path returns the cache file path for a base currency.
func (s *Store) path(base string) string {
	base = strings.ToUpper(strings.TrimSpace(base))
	return filepath.Join(s.dir, "rates_"+base+".json")
}

// today returns the current local date as YYYY-MM-DD.
func (s *Store) today() string {
	return s.now().Format("2006-01-02")
}
