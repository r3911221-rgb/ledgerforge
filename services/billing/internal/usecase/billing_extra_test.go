package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/billing/internal/domain"
)

type failingLedger struct{}

func (failingLedger) PostTransaction(ctx context.Context, reference, description string, entries []domain.PostingEntry) error {
	return errors.New("ledger down")
}

type fakeSink struct{ issued int }

func (s *fakeSink) OnInvoiceIssued(ctx context.Context, invoiceID string, amount int64, currency string) {
	s.issued++
}

type paidInvoiceRepo struct{ *fakeBillingRepo }

func (p paidInvoiceRepo) GetInvoiceWithAccount(ctx context.Context, invoiceID string) (domain.Invoice, string, error) {
	return domain.Invoice{ID: invoiceID, Amount: 1999, Currency: "USD", Status: "paid"}, "acc-1", nil
}

func TestCreatePlan_Success(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, &fakeLedger{}, "rev-1", "cash-1")
	p, err := uc.CreatePlan(context.Background(), "Pro", "", "monthly", 999)
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "plan-1" || p.Currency != "USD" {
		t.Fatalf("unexpected plan: %+v", p)
	}
}

func TestCreatePlan_EmptyName(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, &fakeLedger{}, "rev-1", "cash-1")
	if _, err := uc.CreatePlan(context.Background(), "", "USD", "monthly", 999); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreatePlan_ZeroAmount(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, &fakeLedger{}, "rev-1", "cash-1")
	if _, err := uc.CreatePlan(context.Background(), "Pro", "USD", "monthly", 0); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateSubscription_Invalid(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, &fakeLedger{}, "rev-1", "cash-1")
	if _, err := uc.CreateSubscription(context.Background(), "", "plan-1"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateSubscription_Success(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, &fakeLedger{}, "rev-1", "cash-1")
	s, err := uc.CreateSubscription(context.Background(), "acc-1", "plan-1")
	if err != nil || s.ID != "sub-1" || s.Status != "active" {
		t.Fatalf("unexpected subscription: %+v err=%v", s, err)
	}
}

func TestListPlansSubscriptionsInvoices(t *testing.T) {
	repo := &fakeBillingRepo{plans: []domain.Plan{{ID: "p1"}}, subs: []domain.Subscription{{ID: "s1"}}, invoices: []domain.Invoice{{ID: "i1"}}}
	uc := NewBillingUsecase(repo, &fakeLedger{}, "rev-1", "cash-1")
	if l, err := uc.ListPlans(context.Background()); err != nil || len(l) != 1 {
		t.Fatalf("list plans: %v %v", l, err)
	}
	if l, err := uc.ListSubscriptions(context.Background()); err != nil || len(l) != 1 {
		t.Fatalf("list subscriptions: %v %v", l, err)
	}
	if l, err := uc.ListInvoices(context.Background()); err != nil || len(l) != 1 {
		t.Fatalf("list invoices: %v %v", l, err)
	}
}

func TestGenerateInvoice_NoSubscription(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, &fakeLedger{}, "rev-1", "cash-1")
	if _, err := uc.GenerateInvoice(context.Background(), ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestGenerateInvoice_NoRevenueAccount(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, &fakeLedger{}, "", "cash-1")
	if _, err := uc.GenerateInvoice(context.Background(), "sub-1"); err == nil {
		t.Fatal("expected error")
	}
}

func TestGenerateInvoice_Success(t *testing.T) {
	ledger := &fakeLedger{}
	sink := &fakeSink{}
	uc := NewBillingUsecase(&fakeBillingRepo{}, ledger, "rev-1", "cash-1", sink)
	inv, err := uc.GenerateInvoice(context.Background(), "sub-1")
	if err != nil {
		t.Fatal(err)
	}
	if inv.Status != "issued" || ledger.calls != 1 || sink.issued != 1 {
		t.Fatalf("unexpected: %+v calls=%d issued=%d", inv, ledger.calls, sink.issued)
	}
}

func TestGenerateInvoice_LedgerError(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, failingLedger{}, "rev-1", "cash-1")
	if _, err := uc.GenerateInvoice(context.Background(), "sub-1"); err == nil {
		t.Fatal("expected error")
	}
}

func TestPayInvoice_NoInvoiceID(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, &fakeLedger{}, "rev-1", "cash-1")
	if _, err := uc.PayInvoice(context.Background(), ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestPayInvoice_NoCashAccount(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, &fakeLedger{}, "rev-1", "")
	if _, err := uc.PayInvoice(context.Background(), "inv-1"); err == nil {
		t.Fatal("expected error")
	}
}

func TestPayInvoice_AlreadyPaid(t *testing.T) {
	uc := NewBillingUsecase(paidInvoiceRepo{&fakeBillingRepo{}}, &fakeLedger{}, "rev-1", "cash-1")
	if _, err := uc.PayInvoice(context.Background(), "inv-1"); !errors.Is(err, domain.ErrInvoiceAlreadyPaid) {
		t.Fatalf("expected ErrInvoiceAlreadyPaid, got %v", err)
	}
}

func TestPayInvoice_LedgerError(t *testing.T) {
	uc := NewBillingUsecase(&fakeBillingRepo{}, failingLedger{}, "rev-1", "cash-1")
	if _, err := uc.PayInvoice(context.Background(), "inv-1"); err == nil {
		t.Fatal("expected error")
	}
}
