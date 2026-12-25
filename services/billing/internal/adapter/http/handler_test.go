package httpadapter

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ledgerflow/billing/internal/domain"
	"github.com/ledgerflow/billing/internal/usecase"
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

type fakeBillingRepo struct {
	plans     []domain.Plan
	subs      []domain.Subscription
	invoices  []domain.Invoice
	activeInv bool
	paid      bool
}

func (f *fakeBillingRepo) CreatePlan(ctx context.Context, p domain.Plan) (domain.Plan, error) {
	p.ID = "plan-1"
	f.plans = append(f.plans, p)
	return p, nil
}
func (f *fakeBillingRepo) ListPlans(ctx context.Context) ([]domain.Plan, error) { return f.plans, nil }
func (f *fakeBillingRepo) CreateSubscription(ctx context.Context, s domain.Subscription) (domain.Subscription, error) {
	s.ID = "sub-1"
	f.subs = append(f.subs, s)
	return s, nil
}
func (f *fakeBillingRepo) ListSubscriptions(ctx context.Context) ([]domain.Subscription, error) { return f.subs, nil }
func (f *fakeBillingRepo) GetSubscriptionWithPlan(ctx context.Context, subID string) (domain.Subscription, domain.Plan, error) {
	return domain.Subscription{ID: subID, AccountID: "acc-1"}, domain.Plan{ID: "plan-1", Amount: 1999, Currency: "USD"}, nil
}
func (f *fakeBillingRepo) InsertInvoice(ctx context.Context, inv domain.Invoice) (domain.Invoice, error) {
	inv.ID = "inv-1"
	f.invoices = append(f.invoices, inv)
	return inv, nil
}
func (f *fakeBillingRepo) UpdateInvoiceStatus(ctx context.Context, invoiceID, status string) error {
	return nil
}
func (f *fakeBillingRepo) ListInvoices(ctx context.Context) ([]domain.Invoice, error) {
	return f.invoices, nil
}
func (f *fakeBillingRepo) HasActiveInvoiceForSubscription(ctx context.Context, subID string) (bool, error) {
	return f.activeInv, nil
}
func (f *fakeBillingRepo) GetInvoiceWithAccount(ctx context.Context, invoiceID string) (domain.Invoice, string, error) {
	status := "issued"
	if f.paid {
		status = "paid"
	}
	return domain.Invoice{ID: invoiceID, Amount: 1999, Currency: "USD", Status: status}, "acc-1", nil
}

type fakeLedger struct{}

func (fakeLedger) PostTransaction(ctx context.Context, reference, description string, entries []domain.PostingEntry) error {
	return nil
}

func newBillingServer(repo *fakeBillingRepo) http.Handler {
	uc := usecase.NewBillingUsecase(repo, fakeLedger{}, "rev-1", "cash-1")
	return NewHandler(uc, nil).Routes()
}

func TestBillingHandler_CreatePlan(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/plans", strings.NewReader(`{"name":"Pro","amount":999,"currency":"USD","interval":"monthly"}`))
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestBillingHandler_CreatePlanInvalid(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/plans", strings.NewReader(`{"name":"Pro","amount":999,"currency":"USD","interval":"weekly"}`))
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestBillingHandler_CreatePlanBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/plans", strings.NewReader(`{bad`))
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestBillingHandler_ListPlans(t *testing.T) {
	rec := httptest.NewRecorder()
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/plans", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestBillingHandler_CreateSubscription(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/subscriptions", strings.NewReader(`{"account_id":"acc-1","plan_id":"plan-1"}`))
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestBillingHandler_CreateSubscriptionInvalid(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/subscriptions", strings.NewReader(`{"account_id":"","plan_id":"plan-1"}`))
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestBillingHandler_ListSubscriptions(t *testing.T) {
	rec := httptest.NewRecorder()
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/subscriptions", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestBillingHandler_GenerateInvoice(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/invoices/generate", strings.NewReader(`{"subscription_id":"sub-1"}`))
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestBillingHandler_GenerateInvoiceDuplicate(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/invoices/generate", strings.NewReader(`{"subscription_id":"sub-1"}`))
	newBillingServer(&fakeBillingRepo{activeInv: true}).ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}

func TestBillingHandler_GenerateInvoiceBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/invoices/generate", strings.NewReader(`{bad`))
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestBillingHandler_ListInvoices(t *testing.T) {
	rec := httptest.NewRecorder()
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/invoices", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestBillingHandler_PayInvoice(t *testing.T) {
	rec := httptest.NewRecorder()
	newBillingServer(&fakeBillingRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/invoices/inv-1/pay", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestBillingHandler_PayInvoiceAlreadyPaid(t *testing.T) {
	rec := httptest.NewRecorder()
	newBillingServer(&fakeBillingRepo{paid: true}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/invoices/inv-1/pay", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}
