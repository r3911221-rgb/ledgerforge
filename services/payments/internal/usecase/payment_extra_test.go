package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/payments/internal/domain"
)

type failingFraud struct{}

func (failingFraud) ScoreRisk(ctx context.Context, accountID string, amount int64) (int, string, error) {
	return 0, "", errors.New("fraud down")
}

type blockingFraud struct{}

func (blockingFraud) ScoreRisk(ctx context.Context, accountID string, amount int64) (int, string, error) {
	return 90, "block", nil
}

type failingBilling struct{}

func (failingBilling) PayInvoice(ctx context.Context, invoiceID string) error {
	return errors.New("billing down")
}

type failingRepo struct{ *fakeRepo }

func (failingRepo) UpdateStatus(ctx context.Context, id, status string) error {
	return errors.New("update failed")
}

func TestCreateIntent_Invalid(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, nil, nil)
	if _, err := uc.CreateIntent(context.Background(), "", 100, "USD", "k1"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if _, err := uc.CreateIntent(context.Background(), "inv-1", 0, "USD", "k1"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if _, err := uc.CreateIntent(context.Background(), "inv-1", 100, "USD", ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateIntent_RoutingAndDefaultCurrency(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, nil, nil)
	small, err := uc.CreateIntent(context.Background(), "inv-1", 5000, "", "k1")
	if err != nil {
		t.Fatal(err)
	}
	if small.Currency != "USD" || small.Provider != "mock_stripe" || small.Status != "pending" {
		t.Fatalf("unexpected intent: %+v", small)
	}
	big, err := uc.CreateIntent(context.Background(), "inv-2", 5001, "INR", "k2")
	if err != nil {
		t.Fatal(err)
	}
	if big.Provider != "mock_razorpay" || big.Currency != "INR" {
		t.Fatalf("unexpected intent: %+v", big)
	}
}

func TestCreateIntent_DuplicateKey(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, nil, nil)
	if _, err := uc.CreateIntent(context.Background(), "inv-1", 100, "USD", "dup"); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.CreateIntent(context.Background(), "inv-2", 100, "USD", "dup"); !errors.Is(err, domain.ErrDuplicateKey) {
		t.Fatalf("expected ErrDuplicateKey, got %v", err)
	}
}

func TestListIntents(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, nil, nil)
	if _, err := uc.ListIntents(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestConfirmIntent_NoID(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, nil, nil)
	if _, err := uc.ConfirmIntent(context.Background(), ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestConfirmIntent_NotFound(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, nil, nil)
	if _, err := uc.ConfirmIntent(context.Background(), "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestConfirmIntent_FraudError(t *testing.T) {
	repo := newFakeRepo()
	uc := NewPaymentUsecase(repo, &fakeBilling{}, failingFraud{}, nil)
	intent, _ := uc.CreateIntent(context.Background(), "inv-1", 100, "USD", "k1")
	if _, err := uc.ConfirmIntent(context.Background(), intent.ID); err == nil {
		t.Fatal("expected fraud error")
	}
	if repo.intents[intent.ID].Status != "failed" {
		t.Fatalf("expected failed status, got %s", repo.intents[intent.ID].Status)
	}
}

func TestConfirmIntent_FraudBlocked(t *testing.T) {
	repo := newFakeRepo()
	uc := NewPaymentUsecase(repo, &fakeBilling{}, blockingFraud{}, nil)
	intent, _ := uc.CreateIntent(context.Background(), "inv-1", 100, "USD", "k1")
	if _, err := uc.ConfirmIntent(context.Background(), intent.ID); err == nil {
		t.Fatal("expected fraud block error")
	}
	if repo.intents[intent.ID].Status != "failed" {
		t.Fatalf("expected failed status, got %s", repo.intents[intent.ID].Status)
	}
}

func TestConfirmIntent_BillingError(t *testing.T) {
	repo := newFakeRepo()
	uc := NewPaymentUsecase(repo, failingBilling{}, &fakeFraud{}, nil)
	intent, _ := uc.CreateIntent(context.Background(), "inv-1", 100, "USD", "k1")
	if _, err := uc.ConfirmIntent(context.Background(), intent.ID); err == nil {
		t.Fatal("expected billing error")
	}
	if repo.intents[intent.ID].Status != "failed" {
		t.Fatalf("expected failed status, got %s", repo.intents[intent.ID].Status)
	}
}

func TestConfirmIntent_NoFraudAndNoEvents(t *testing.T) {
	uc := NewPaymentUsecase(newFakeRepo(), &fakeBilling{}, nil, nil)
	intent, _ := uc.CreateIntent(context.Background(), "inv-1", 100, "USD", "k1")
	confirmed, err := uc.ConfirmIntent(context.Background(), intent.ID)
	if err != nil || confirmed.Status != "succeeded" {
		t.Fatalf("unexpected: %+v %v", confirmed, err)
	}
}

func TestConfirmIntent_UpdateStatusError(t *testing.T) {
	base := newFakeRepo()
	uc := NewPaymentUsecase(failingRepo{fakeRepo: base}, &fakeBilling{}, nil, nil)
	intent, _ := uc.CreateIntent(context.Background(), "inv-1", 100, "USD", "k1")
	if _, err := uc.ConfirmIntent(context.Background(), intent.ID); err == nil {
		t.Fatal("expected update error")
	}
}
