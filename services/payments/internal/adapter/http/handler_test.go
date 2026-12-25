package httpadapter

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ledgerflow/payments/internal/domain"
	"github.com/ledgerflow/payments/internal/usecase"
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

type fakePayRepo struct{ intents map[string]domain.PaymentIntent }

func newFakePayRepo() *fakePayRepo {
	return &fakePayRepo{intents: map[string]domain.PaymentIntent{}}
}

func (f *fakePayRepo) CreateIntent(ctx context.Context, p domain.PaymentIntent) (domain.PaymentIntent, error) {
	for _, x := range f.intents {
		if x.IdempotencyKey == p.IdempotencyKey {
			return domain.PaymentIntent{}, domain.ErrDuplicateKey
		}
	}
	p.ID = "pay-1"
	f.intents[p.ID] = p
	return p, nil
}

func (f *fakePayRepo) GetIntent(ctx context.Context, id string) (domain.PaymentIntent, error) {
	p, ok := f.intents[id]
	if !ok {
		return p, domain.ErrNotFound
	}
	return p, nil
}

func (f *fakePayRepo) ListIntents(ctx context.Context) ([]domain.PaymentIntent, error) {
	out := []domain.PaymentIntent{}
	for _, p := range f.intents {
		out = append(out, p)
	}
	return out, nil
}

func (f *fakePayRepo) UpdateStatus(ctx context.Context, id, status string) error {
	p := f.intents[id]
	p.Status = status
	f.intents[id] = p
	return nil
}

type fakeBilling struct{ err error }

func (f *fakeBilling) PayInvoice(ctx context.Context, invoiceID string) error { return f.err }

type fakeFraud struct{ decision string }

func (f *fakeFraud) ScoreRisk(ctx context.Context, accountID string, amount int64) (int, string, error) {
	if f.decision == "" {
		return 10, "allow", nil
	}
	return 90, f.decision, nil
}

func newPaymentsServer(repo *fakePayRepo, fraud *fakeFraud) http.Handler {
	uc := usecase.NewPaymentUsecase(repo, &fakeBilling{}, fraud, nil)
	return NewHandler(uc, nil).Routes()
}

func TestPaymentsHandler_CreateIntent(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(`{"invoice_id":"inv-1","amount":1999,"currency":"USD","idempotency_key":"k1"}`))
	newPaymentsServer(newFakePayRepo(), &fakeFraud{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestPaymentsHandler_CreateIntentInvalid(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(`{"invoice_id":"inv-1","amount":1999,"currency":"USD"}`))
	newPaymentsServer(newFakePayRepo(), &fakeFraud{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestPaymentsHandler_CreateIntentBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(`{bad`))
	newPaymentsServer(newFakePayRepo(), &fakeFraud{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestPaymentsHandler_CreateIntentDuplicate(t *testing.T) {
	repo := newFakePayRepo()
	srv := newPaymentsServer(repo, &fakeFraud{})
	body := `{"invoice_id":"inv-1","amount":1999,"currency":"USD","idempotency_key":"dup"}`
	srv.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(body)))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(body)))
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}

func TestPaymentsHandler_ListIntents(t *testing.T) {
	rec := httptest.NewRecorder()
	newPaymentsServer(newFakePayRepo(), &fakeFraud{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/payments", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestPaymentsHandler_ConfirmIntent(t *testing.T) {
	repo := newFakePayRepo()
	srv := newPaymentsServer(repo, &fakeFraud{})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/payments/pay-1/confirm", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing intent, got %d", rec.Code)
	}
	repo.intents["pay-1"] = domain.PaymentIntent{ID: "pay-1", InvoiceID: "inv-1", Amount: 100, Currency: "USD", Status: "pending"}
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/payments/pay-1/confirm", nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec2.Code)
	}
}

func TestPaymentsHandler_ConfirmIntentAlreadyConfirmed(t *testing.T) {
	repo := newFakePayRepo()
	repo.intents["pay-1"] = domain.PaymentIntent{ID: "pay-1", InvoiceID: "inv-1", Amount: 100, Currency: "USD", Status: "succeeded"}
	rec := httptest.NewRecorder()
	newPaymentsServer(repo, &fakeFraud{}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/payments/pay-1/confirm", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}

func TestPaymentsHandler_ConfirmIntentBlockedByFraud(t *testing.T) {
	repo := newFakePayRepo()
	repo.intents["pay-1"] = domain.PaymentIntent{ID: "pay-1", InvoiceID: "inv-1", Amount: 100, Currency: "USD", Status: "pending"}
	rec := httptest.NewRecorder()
	newPaymentsServer(repo, &fakeFraud{decision: "block"}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/payments/pay-1/confirm", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
