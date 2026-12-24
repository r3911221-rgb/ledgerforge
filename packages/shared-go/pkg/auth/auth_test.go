package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeVerifier struct {
	key      string
	tenantID string
}

func (f fakeVerifier) VerifyAPIKey(ctx context.Context, rawKey string) (string, error) {
	if rawKey == f.key {
		return f.tenantID, nil
	}
	return "", errors.New("invalid")
}

func TestMiddlewareRejectsMissingKey(t *testing.T) {
	h := Middleware(fakeVerifier{key: "k1", tenantID: "t1"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/invoices", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestMiddlewareRejectsBadKey(t *testing.T) {
	h := Middleware(fakeVerifier{key: "k1", tenantID: "t1"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))
	req := httptest.NewRequest(http.MethodGet, "/v1/invoices", nil)
	req.Header.Set("X-API-Key", "wrong")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestMiddlewareSetsTenant(t *testing.T) {
	var got string
	h := Middleware(fakeVerifier{key: "k1", tenantID: "t1"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = TenantID(r.Context())
	}))
	req := httptest.NewRequest(http.MethodGet, "/v1/invoices", nil)
	req.Header.Set("X-API-Key", "k1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got != "t1" {
		t.Fatalf("expected tenant t1, got %q", got)
	}
}

func TestMiddlewareAllowsPublicPath(t *testing.T) {
	h := Middleware(fakeVerifier{key: "k1", tenantID: "t1"}, "/health")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
