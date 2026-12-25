package httpadapter

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ledgerflow/tax/internal/domain"
	"github.com/ledgerflow/tax/internal/usecase"
	authmw "github.com/ledgerflow/shared-go/pkg/auth"
)

type fakeVerifier struct{}

func (fakeVerifier) VerifyAPIKey(ctx context.Context, key string) (string, error) {
	if key == "test-key" {
		return "tenant-1", nil
	}
	return "", errors.New("invalid api key")
}

func newTestServer() http.Handler {
	h := NewHandler(nil, nil)
	return authmw.Middleware(fakeVerifier{}, "/health")(h.Routes())
}

func TestHandlerRequiresAPIKey(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/protected", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestHandlerRejectsInvalidKey(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("X-API-Key", "wrong-key")
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestHandlerAcceptsValidKey(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/not-a-route", nil)
	req.Header.Set("X-API-Key", "test-key")
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	if rec.Code == http.StatusUnauthorized {
		t.Fatal("valid key should not return 401")
	}
}

type fakeTaxRepo struct{ rules map[string]domain.TaxRule }

func newFakeTaxRepo() *fakeTaxRepo {
	return &fakeTaxRepo{rules: map[string]domain.TaxRule{
		"US": {ID: "1", Country: "US", TaxName: "US Sales Tax", RateBps: 800},
		"IN": {ID: "2", Country: "IN", TaxName: "India GST", RateBps: 1800},
	}}
}

func (f *fakeTaxRepo) GetRuleByCountry(ctx context.Context, country string) (domain.TaxRule, error) {
	r, ok := f.rules[country]
	if !ok {
		return r, domain.ErrRuleNotFound
	}
	return r, nil
}
func (f *fakeTaxRepo) ListRules(ctx context.Context) ([]domain.TaxRule, error) { return nil, nil }
func (f *fakeTaxRepo) UpsertRule(ctx context.Context, r domain.TaxRule) (domain.TaxRule, error) {
	f.rules[r.Country] = r
	return r, nil
}

func newTaxServer(repo *fakeTaxRepo) http.Handler {
	return NewHandler(usecase.NewTaxUsecase(repo), nil).Routes()
}

func TestTaxHandler_ListRules(t *testing.T) {
	rec := httptest.NewRecorder()
	newTaxServer(newFakeTaxRepo()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tax/rules", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestTaxHandler_UpsertRule(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tax/rules", strings.NewReader(`{"country":"in","tax_name":"India GST","rate_bps":1800}`))
	newTaxServer(newFakeTaxRepo()).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestTaxHandler_UpsertRuleInvalid(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tax/rules", strings.NewReader(`{"country":"","tax_name":"X","rate_bps":100}`))
	newTaxServer(newFakeTaxRepo()).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestTaxHandler_UpsertRuleBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tax/rules", strings.NewReader(`{bad`))
	newTaxServer(newFakeTaxRepo()).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestTaxHandler_Calculate(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tax/calculate", strings.NewReader(`{"country":"in","amount":10000}`))
	newTaxServer(newFakeTaxRepo()).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestTaxHandler_CalculateUnknownCountry(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tax/calculate", strings.NewReader(`{"country":"ZZ","amount":1000}`))
	newTaxServer(newFakeTaxRepo()).ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestTaxHandler_CalculateBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tax/calculate", strings.NewReader(`{bad`))
	newTaxServer(newFakeTaxRepo()).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
