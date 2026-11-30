package main

import (
	"bytes"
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
	if len(got) < 3 {
		t.Errorf("expected at least 3 students, got %d", len(got))
	}
}

func TestAddStudent(t *testing.T) {
	newStudent := Student{Name: "Neema Peter", Class: "Form 1", Age: 14}
	body, _ := json.Marshal(newStudent)
	req := httptest.NewRequest("POST", "/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	studentsHandler(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}
	var created Student
	json.Unmarshal(w.Body.Bytes(), &created)
	if created.Name != "Neema Peter" {
		t.Errorf("expected Neema Peter, got %s", created.Name)
	}
}
