package httpadapter

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ledgerflow/dunning/internal/domain"
	"github.com/ledgerflow/dunning/internal/usecase"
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

type fakeDunningRepo struct{ cases map[string]domain.DunningCase }

func (f *fakeDunningRepo) CreateCase(ctx context.Context, c domain.DunningCase) (domain.DunningCase, error) {
	c.ID = "case-1"
	if f.cases == nil {
		f.cases = map[string]domain.DunningCase{}
	}
	f.cases[c.ID] = c
	return c, nil
}
func (f *fakeDunningRepo) GetCase(ctx context.Context, id string) (domain.DunningCase, error) {
	c, ok := f.cases[id]
	if !ok {
		return c, domain.ErrNotFound
	}
	return c, nil
}
func (f *fakeDunningRepo) ListCases(ctx context.Context) ([]domain.DunningCase, error) {
	return nil, nil
}
func (f *fakeDunningRepo) UpdateCase(ctx context.Context, c domain.DunningCase) error {
	f.cases[c.ID] = c
	return nil
}

func newDunningServer(repo *fakeDunningRepo) http.Handler {
	return NewHandler(usecase.NewDunningUsecase(repo), nil).Routes()
}

func TestDunningHandler_StartCase(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/dunning/cases", strings.NewReader(`{"invoice_id":"inv-1","max_attempts":3}`))
	newDunningServer(&fakeDunningRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestDunningHandler_StartCaseInvalid(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/dunning/cases", strings.NewReader(`{"invoice_id":""}`))
	newDunningServer(&fakeDunningRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestDunningHandler_StartCaseBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/dunning/cases", strings.NewReader(`{bad`))
	newDunningServer(&fakeDunningRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestDunningHandler_ListCases(t *testing.T) {
	rec := httptest.NewRecorder()
	newDunningServer(&fakeDunningRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/dunning/cases", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestDunningHandler_RetryAndResolve(t *testing.T) {
	repo := &fakeDunningRepo{}
	srv := newDunningServer(repo)
	repo.cases = map[string]domain.DunningCase{
		"case-1": {ID: "case-1", InvoiceID: "inv-1", MaxAttempts: 5, Status: "active"},
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/dunning/cases/case-1/retry", strings.NewReader(`{"error":"card declined"}`))
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 retry, got %d", rec.Code)
	}

	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/dunning/cases/case-1/resolve", nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 resolve, got %d", rec2.Code)
	}
}

func TestDunningHandler_NotFound(t *testing.T) {
	srv := newDunningServer(&fakeDunningRepo{})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/dunning/cases/missing/retry", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/dunning/cases/missing/resolve", nil))
	if rec2.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec2.Code)
	}
}
