package httpadapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ledgerflow/reconciliation/internal/domain"
	"github.com/ledgerflow/reconciliation/internal/usecase"
)

type fakeReconRepo struct{ recs []domain.ReconResult }

func (f *fakeReconRepo) FindSucceededPaymentByInvoice(ctx context.Context, invoiceID string) (string, int64, string, error) {
	if invoiceID == "inv-ok" {
		return "pay-1", 1000, "USD", nil
	}
	return "", 0, "", nil
}
func (f *fakeReconRepo) UpsertRecord(ctx context.Context, r domain.ReconResult) (domain.ReconResult, error) {
	r.ID = "rec-1"
	f.recs = append(f.recs, r)
	return r, nil
}
func (f *fakeReconRepo) ListRecords(ctx context.Context) ([]domain.ReconResult, error) {
	return f.recs, nil
}
func (f *fakeReconRepo) ListExceptions(ctx context.Context) ([]domain.ReconResult, error) {
	return nil, nil
}

func newReconServer(repo *fakeReconRepo) http.Handler {
	return NewHandler(usecase.NewReconciliationUsecase(repo), nil).Routes()
}

func TestReconHandler_ImportRecords(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/reconciliation/import", strings.NewReader(`{"records":[{"external_id":"e1","invoice_id":"inv-ok","amount":1000,"currency":"USD"}]}`))
	newReconServer(&fakeReconRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestReconHandler_ImportEmpty(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/reconciliation/import", strings.NewReader(`{"records":[]}`))
	newReconServer(&fakeReconRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestReconHandler_ImportInvalidRecord(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/reconciliation/import", strings.NewReader(`{"records":[{"external_id":"","invoice_id":"inv-ok","amount":0}]}`))
	newReconServer(&fakeReconRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestReconHandler_ImportBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/reconciliation/import", strings.NewReader(`{bad`))
	newReconServer(&fakeReconRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestReconHandler_ListRecords(t *testing.T) {
	rec := httptest.NewRecorder()
	newReconServer(&fakeReconRepo{recs: []domain.ReconResult{{ID: "rec-1"}}}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/reconciliation/records", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestReconHandler_ListExceptions(t *testing.T) {
	rec := httptest.NewRecorder()
	newReconServer(&fakeReconRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/reconciliation/exceptions", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
