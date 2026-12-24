package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/reconciliation/internal/domain"
)

type lookupErrRepo struct{ *fakeReconRepo }

func (lookupErrRepo) FindSucceededPaymentByInvoice(ctx context.Context, invoiceID string) (string, int64, string, error) {
	return "", 0, "", errors.New("lookup failed")
}

type upsertErrRepo struct{ *fakeReconRepo }

func (upsertErrRepo) UpsertRecord(ctx context.Context, r domain.ReconResult) (domain.ReconResult, error) {
	return domain.ReconResult{}, errors.New("upsert failed")
}

func TestImportRecords_Empty(t *testing.T) {
	uc := NewReconciliationUsecase(&fakeReconRepo{})
	if _, err := uc.ImportRecords(context.Background(), nil); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestImportRecords_InvalidFields(t *testing.T) {
	uc := NewReconciliationUsecase(&fakeReconRepo{})
	bad := [][]domain.ExternalRecord{
		{{ExternalID: "", InvoiceID: "inv-ok", Amount: 1000}},
		{{ExternalID: "e1", InvoiceID: "", Amount: 1000}},
		{{ExternalID: "e1", InvoiceID: "inv-ok", Amount: 0}},
	}
	for _, recs := range bad {
		if _, err := uc.ImportRecords(context.Background(), recs); err == nil {
			t.Fatalf("expected error for %+v", recs)
		}
	}
}

func TestImportRecords_DefaultsAndMismatches(t *testing.T) {
	uc := NewReconciliationUsecase(&fakeReconRepo{})
	res, err := uc.ImportRecords(context.Background(), []domain.ExternalRecord{
		{ExternalID: "e1", InvoiceID: "inv-ok", Amount: 1000},
		{ExternalID: "e2", InvoiceID: "inv-ok", Amount: 999, Currency: "USD"},
		{ExternalID: "e3", InvoiceID: "inv-ok", Amount: 1000, Currency: "EUR"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res[0].Status != "matched" || res[0].Currency != "USD" || res[0].Provider != "unknown" {
		t.Fatalf("unexpected matched record: %+v", res[0])
	}
	if res[1].Status != "unmatched" || res[1].Reason != "amount_mismatch" {
		t.Fatalf("unexpected amount mismatch: %+v", res[1])
	}
	if res[2].Status != "unmatched" || res[2].Reason != "currency_mismatch" {
		t.Fatalf("unexpected currency mismatch: %+v", res[2])
	}
}

func TestImportRecords_LookupError(t *testing.T) {
	uc := NewReconciliationUsecase(lookupErrRepo{&fakeReconRepo{}})
	if _, err := uc.ImportRecords(context.Background(), []domain.ExternalRecord{{ExternalID: "e1", InvoiceID: "inv-ok", Amount: 1000}}); err == nil {
		t.Fatal("expected lookup error")
	}
}

func TestImportRecords_UpsertError(t *testing.T) {
	uc := NewReconciliationUsecase(upsertErrRepo{&fakeReconRepo{}})
	if _, err := uc.ImportRecords(context.Background(), []domain.ExternalRecord{{ExternalID: "e1", InvoiceID: "inv-ok", Amount: 1000}}); err == nil {
		t.Fatal("expected upsert error")
	}
}

func TestListRecordsAndExceptions(t *testing.T) {
	repo := &fakeReconRepo{recs: []domain.ReconResult{{ID: "rec-1"}}}
	uc := NewReconciliationUsecase(repo)
	if l, err := uc.ListRecords(context.Background()); err != nil || len(l) != 1 {
		t.Fatalf("list records: %v %v", l, err)
	}
	if _, err := uc.ListExceptions(context.Background()); err != nil {
		t.Fatal(err)
	}
}
