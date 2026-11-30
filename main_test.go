
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHomeHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()

	homeHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	var response Response
	err := json.Unmarshal(rec.Body.Bytes(), &response)

	if err != nil {
		t.Fatal("Invalid JSON response")
	}

	if response.Status != "success" {
		t.Errorf("Expected success, got %s", response.Status)
	}
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()

	healthHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	var response Response
	err := json.Unmarshal(rec.Body.Bytes(), &response)

	if err != nil {
		t.Fatal("Invalid JSON response")
	}

	if response.Status != "healthy" {
		t.Errorf("Expected healthy, got %s", response.Status)
	}
}
