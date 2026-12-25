package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/ledger/internal/domain"
)

// fakeRepo is an in-memory mock repository for unit testing
type fakeRepo struct {
	accounts []domain.Account
	txns     map[string]domain.Transaction
}

func (f *fakeRepo) CreateAccount(ctx context.Context, a domain.Account) (domain.Account, error) {
	a.ID = "acc-1"
	f.accounts = append(f.accounts, a)
	return a, nil
}

func (f *fakeRepo) ListAccounts(ctx context.Context) ([]domain.Account, error) {
	return f.accounts, nil
}

func (f *fakeRepo) PostTransaction(ctx context.Context, t domain.Transaction) (string, error) {
	if f.txns == nil {
		f.txns = map[string]domain.Transaction{}
	}
	if _, exists := f.txns[t.Reference]; exists {
		return "", domain.ErrDuplicateRef
	}
	f.txns[t.Reference] = t
	return "txn-1", nil
}

func (f *fakeRepo) ReverseTransaction(ctx context.Context, origID string) (string, error) {
	return "rev-1", nil
}

func (f *fakeRepo) ListTransactions(ctx context.Context, limit, offset int) ([]domain.Transaction, error) {
	return nil, nil
}

func (f *fakeRepo) ListAccountEntries(ctx context.Context, accountID string, limit, offset int) ([]domain.LedgerEntry, error) {
	return nil, nil
}

// TestCreateAccount_Validation checks required fields
func TestCreateAccount_Validation(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	_, err := uc.CreateAccount(context.Background(), "", "liability", "USD")
	if err == nil {
		t.Fatal("expected error for empty name")
	}
}

// TestPostTransaction_Unbalanced checks debit != credit rejection
func TestPostTransaction_Unbalanced(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	_, err := uc.PostTransaction(context.Background(), domain.Transaction{
		Reference: "ref1",
		Entries: []domain.Entry{
			{AccountID: "a1", Direction: "debit", Amount: 100},
			{AccountID: "a2", Direction: "credit", Amount: 90},
		},
	})
	if !errors.Is(err, domain.ErrUnbalanced) {
		t.Fatalf("expected ErrUnbalanced, got %v", err)
	}
}

// TestPostTransaction_DuplicateRef checks idempotency on reference
func TestPostTransaction_DuplicateRef(t *testing.T) {
	repo := &fakeRepo{txns: map[string]domain.Transaction{"ref1": {}}}
	uc := NewLedgerUsecase(repo)
	_, err := uc.PostTransaction(context.Background(), domain.Transaction{
		Reference: "ref1",
		Entries: []domain.Entry{
			{AccountID: "a1", Direction: "debit", Amount: 100},
			{AccountID: "a2", Direction: "credit", Amount: 100},
		},
	})
	if !errors.Is(err, domain.ErrDuplicateRef) {
		t.Fatalf("expected ErrDuplicateRef, got %v", err)
	}
}

// TestPostTransaction_Success checks balanced transaction succeeds
func TestPostTransaction_Success(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	id, err := uc.PostTransaction(context.Background(), domain.Transaction{
		Reference: "ref_ok",
		Entries: []domain.Entry{
			{AccountID: "a1", Direction: "debit", Amount: 500},
			{AccountID: "a2", Direction: "credit", Amount: 500},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id == "" {
		t.Fatal("expected transaction id")
	}
}

func (f *fakeRepo) GetAccountBalance(ctx context.Context, accountID string) (domain.Account, error) {
	return domain.Account{ID: accountID, Balance: 0}, nil
}

func TestCreateAccount_Success(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	a, err := uc.CreateAccount(context.Background(), "Cash", "asset", "")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != "acc-1" || a.Currency != "USD" {
		t.Fatalf("unexpected account: %+v", a)
	}
}

func TestCreateAccount_EmptyType(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	if _, err := uc.CreateAccount(context.Background(), "Cash", "", "USD"); err == nil {
		t.Fatal("expected error")
	}
}

func TestListAccounts(t *testing.T) {
	repo := &fakeRepo{accounts: []domain.Account{{ID: "a1", Name: "Cash"}}}
	uc := NewLedgerUsecase(repo)
	if l, err := uc.ListAccounts(context.Background()); err != nil || len(l) != 1 {
		t.Fatalf("list accounts: %v %v", l, err)
	}
}

func TestGetAccountBalance(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	if _, err := uc.GetAccountBalance(context.Background(), ""); err == nil {
		t.Fatal("expected error for empty id")
	}
	acc, err := uc.GetAccountBalance(context.Background(), "acc-1")
	if err != nil || acc.ID != "acc-1" {
		t.Fatalf("unexpected: %+v %v", acc, err)
	}
}

func TestPostTransaction_EmptyReference(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	if _, err := uc.PostTransaction(context.Background(), domain.Transaction{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostTransaction_InvalidAmount(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	_, err := uc.PostTransaction(context.Background(), domain.Transaction{
		Reference: "r",
		Entries: []domain.Entry{
			{AccountID: "a1", Direction: "debit", Amount: 0},
			{AccountID: "a2", Direction: "credit", Amount: 0},
		},
	})
	if !errors.Is(err, domain.ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
}

func TestPostTransaction_InvalidDirection(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	_, err := uc.PostTransaction(context.Background(), domain.Transaction{
		Reference: "r",
		Entries: []domain.Entry{
			{AccountID: "a1", Direction: "sideways", Amount: 10},
			{AccountID: "a2", Direction: "credit", Amount: 10},
		},
	})
	if !errors.Is(err, domain.ErrInvalidDirection) {
		t.Fatalf("expected ErrInvalidDirection, got %v", err)
	}
}

func TestPostTransaction_TooFewEntries(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	_, err := uc.PostTransaction(context.Background(), domain.Transaction{
		Reference: "r",
		Entries:   []domain.Entry{{AccountID: "a1", Direction: "debit", Amount: 10}},
	})
	if !errors.Is(err, domain.ErrUnbalanced) {
		t.Fatalf("expected ErrUnbalanced, got %v", err)
	}
}

func TestReverseTransaction(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	if _, err := uc.ReverseTransaction(context.Background(), ""); err == nil {
		t.Fatal("expected error for empty id")
	}
	id, err := uc.ReverseTransaction(context.Background(), "txn-1")
	if err != nil || id != "rev-1" {
		t.Fatalf("unexpected: %q %v", id, err)
	}
}

func TestListTransactionsAndEntries(t *testing.T) {
	uc := NewLedgerUsecase(&fakeRepo{})
	if _, err := uc.ListTransactions(context.Background(), 0, -1); err != nil {
		t.Fatalf("list transactions: %v", err)
	}
	if _, err := uc.ListTransactions(context.Background(), 500, 0); err != nil {
		t.Fatalf("list transactions limit: %v", err)
	}
	if _, err := uc.ListAccountEntries(context.Background(), "", 10, 0); err == nil {
		t.Fatal("expected error for empty account id")
	}
	if _, err := uc.ListAccountEntries(context.Background(), "acc-1", 0, -5); err != nil {
		t.Fatalf("list entries: %v", err)
	}
}
