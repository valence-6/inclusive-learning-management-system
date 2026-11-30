package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHomeHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	homeHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Welcome") {
		t.Errorf("expected Welcome message")
	}
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	healthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestStudentsHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/students", nil)
	w := httptest.NewRecorder()
	studentsHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var got []Student
	err := json.Unmarshal(w.Body.Bytes(), &got)
	if err != nil {
		t.Fatalf("failed to parse json: %v", err)
	}
	if len(got) != 3 {
		t.Errorf("expected 3 students, got %d", len(got))
	}
	if got[0].Name != "Valence Beatus" {
		t.Errorf("expected Valence Beatus, got %s", got[0].Name)
	}
}
