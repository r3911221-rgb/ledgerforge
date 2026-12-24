package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSON(rec, http.StatusCreated, map[string]string{"id": "inv-1"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected json content type, got %q", ct)
	}
	if !strings.Contains(rec.Body.String(), `"id":"inv-1"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, http.StatusNotFound, "invoice_not_found", "invoice not found")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "pgx") {
		t.Fatalf("internal error leaked: %s", rec.Body.String())
	}
}

func TestDecodeBodyLimit(t *testing.T) {
	big := strings.Repeat("a", 2048)
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(big))
	rec := httptest.NewRecorder()
	var out map[string]any
	if Decode(rec, req, &out, 128) {
		t.Fatal("expected decode to fail for oversized body")
	}
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestDecodeValid(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{"name":"acme"}`))
	rec := httptest.NewRecorder()
	var out struct{ Name string `json:"name"` }
	if !Decode(rec, req, &out, 1024) {
		t.Fatal("expected decode to succeed")
	}
	if out.Name != "acme" {
		t.Fatalf("expected acme, got %q", out.Name)
	}
}
