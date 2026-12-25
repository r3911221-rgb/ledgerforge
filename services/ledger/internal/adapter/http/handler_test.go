package httpadapter

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ledgerflow/ledger/internal/domain"
	"github.com/ledgerflow/ledger/internal/usecase"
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

type fakeLedgerRepo struct{ accounts []domain.Account }

func (f *fakeLedgerRepo) CreateAccount(ctx context.Context, a domain.Account) (domain.Account, error) {
	a.ID = "acc-1"
	f.accounts = append(f.accounts, a)
	return a, nil
}

func (f *fakeLedgerRepo) ListAccounts(ctx context.Context) ([]domain.Account, error) {
	return f.accounts, nil
}

func (f *fakeLedgerRepo) GetAccountBalance(ctx context.Context, id string) (domain.Account, error) {
	if id == "missing" {
		return domain.Account{}, domain.ErrNotFound
	}
	return domain.Account{ID: id, Balance: 0}, nil
}

func (f *fakeLedgerRepo) PostTransaction(ctx context.Context, t domain.Transaction) (string, error) {
	return "txn-1", nil
}

func (f *fakeLedgerRepo) ReverseTransaction(ctx context.Context, origID string) (string, error) {
	return "rev-1", nil
}

func (f *fakeLedgerRepo) ListTransactions(ctx context.Context, limit, offset int) ([]domain.Transaction, error) {
	return nil, nil
}

func (f *fakeLedgerRepo) ListAccountEntries(ctx context.Context, accountID string, limit, offset int) ([]domain.LedgerEntry, error) {
	return nil, nil
}

func newLedgerServer() http.Handler {
	return NewHandler(usecase.NewLedgerUsecase(&fakeLedgerRepo{}), nil).Routes()
}

func TestLedgerHandler_CreateAccount(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(`{"name":"Cash","type":"asset"}`))
	rec := httptest.NewRecorder()
	newLedgerServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestLedgerHandler_CreateAccountBadJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(`{bad`))
	rec := httptest.NewRecorder()
	newLedgerServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestLedgerHandler_ListAccounts(t *testing.T) {
	rec := httptest.NewRecorder()
	newLedgerServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/accounts", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestLedgerHandler_AccountBalance(t *testing.T) {
	rec := httptest.NewRecorder()
	newLedgerServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/accounts/acc-1/balance", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	rec2 := httptest.NewRecorder()
	newLedgerServer().ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/accounts/missing/balance", nil))
	if rec2.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec2.Code)
	}
}

func TestLedgerHandler_AccountEntries(t *testing.T) {
	rec := httptest.NewRecorder()
	newLedgerServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/accounts/acc-1/entries?limit=5&offset=2", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestLedgerHandler_PostTransaction(t *testing.T) {
	body := `{"reference":"ref-1","entries":[{"account_id":"a1","direction":"debit","amount":100},{"account_id":"a2","direction":"credit","amount":100}]}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(body))
	rec := httptest.NewRecorder()
	newLedgerServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestLedgerHandler_PostTransactionUnbalanced(t *testing.T) {
	body := `{"reference":"ref-1","entries":[{"account_id":"a1","direction":"debit","amount":100},{"account_id":"a2","direction":"credit","amount":90}]}`
	req := httptest.NewRequest(http.MethodPost, "/transactions", strings.NewReader(body))
	rec := httptest.NewRecorder()
	newLedgerServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestLedgerHandler_ListTransactions(t *testing.T) {
	rec := httptest.NewRecorder()
	newLedgerServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/transactions?limit=10&offset=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestLedgerHandler_ReverseTransaction(t *testing.T) {
	rec := httptest.NewRecorder()
	newLedgerServer().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/transactions/txn-1/reverse", nil))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}
