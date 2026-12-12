package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpdatesHandlerReturnsSampleUpdates(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/updates", nil)
	response := httptest.NewRecorder()

	updatesHandler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want JSON", got)
	}

	var updates []Update
	if err := json.NewDecoder(response.Body).Decode(&updates); err != nil {
		t.Fatalf("decode updates: %v", err)
	}
	if len(updates) == 0 {
		t.Fatal("expected sample updates")
	}
	if updates[0].Exchange != "NSE" && updates[0].Exchange != "BSE" {
		t.Errorf("unexpected exchange %q", updates[0].Exchange)
	}
}

func TestHealthHandler(t *testing.T) {
	response := httptest.NewRecorder()
	healthHandler(response, httptest.NewRequest(http.MethodGet, "/api/healthz", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}
