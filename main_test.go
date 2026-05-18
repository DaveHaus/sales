package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSalesHandler_ValidRequest(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"quantity": 31,
		"buyer":    "John Doe",
	})

	req := httptest.NewRequest(http.MethodPost, "/sales", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	salesHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp SaleResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	if resp.Sale.Buyer != "John Doe" {
		t.Errorf("expected buyer 'John Doe', got '%s'", resp.Sale.Buyer)
	}
	if resp.Sale.Quantity != 31 {
		t.Errorf("expected quantity 31, got %d", resp.Sale.Quantity)
	}
}

func TestSalesHandler_WrongMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/sales", nil)
	w := httptest.NewRecorder()

	salesHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", w.Code)
	}
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	healthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}
