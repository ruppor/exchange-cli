package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchRates(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("base"); got != "EUR" {
			t.Errorf("base = %q, want EUR", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"date":"2026-08-03","base":"EUR","quote":"GBP","rate":0.85},
			{"date":"2026-08-04","base":"EUR","quote":"USD","rate":1.15}
		]`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))
	rates, err := client.FetchRates(context.Background(), "eur", nil)
	if err != nil {
		t.Fatalf("FetchRates: %v", err)
	}

	if rates.Base != "EUR" {
		t.Errorf("base = %q, want EUR", rates.Base)
	}
	if rates.Date != "2026-08-04" {
		t.Errorf("date = %q, want latest 2026-08-04", rates.Date)
	}
	if rates.Rates["USD"] != 1.15 || rates.Rates["GBP"] != 0.85 {
		t.Errorf("unexpected rates: %+v", rates.Rates)
	}
}

func TestFetchRatesAPIError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"Could not find currency ABC"}`))
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))
	if _, err := client.FetchRates(context.Background(), "ABC", nil); err == nil {
		t.Fatal("expected error for 404 response")
	}
}

func TestFetchRatesEmptyBase(t *testing.T) {
	t.Parallel()

	client := NewClient()
	if _, err := client.FetchRates(context.Background(), "  ", nil); err == nil {
		t.Fatal("expected error for empty base")
	}
}
