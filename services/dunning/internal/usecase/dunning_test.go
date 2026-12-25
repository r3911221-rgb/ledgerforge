package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/dunning/internal/domain"
)

type fakeDunningRepo struct{ cases map[string]domain.DunningCase }

func (f *fakeDunningRepo) CreateCase(ctx context.Context, c domain.DunningCase) (domain.DunningCase, error) {
	c.ID = "case-1"
	if f.cases == nil { f.cases = map[string]domain.DunningCase{} }
	f.cases[c.ID] = c
	return c, nil
}
func (f *fakeDunningRepo) GetCase(ctx context.Context, id string) (domain.DunningCase, error) {
	c, ok := f.cases[id]
	if !ok { return c, domain.ErrNotFound }
	return c, nil
}
func (f *fakeDunningRepo) ListCases(ctx context.Context) ([]domain.DunningCase, error) { return nil, nil }
func (f *fakeDunningRepo) UpdateCase(ctx context.Context, c domain.DunningCase) error {
	f.cases[c.ID] = c
	return nil
}

func TestDunning_Exhausted(t *testing.T) {
	repo := &fakeDunningRepo{}
	uc := NewDunningUsecase(repo)
	c, err := uc.StartCase(context.Background(), "inv-1", 2)
	if err != nil { t.Fatal(err) }
	_, _ = uc.RetryCase(context.Background(), c.ID, "fail1")
	c2, err := uc.RetryCase(context.Background(), c.ID, "fail2")
	if err != nil || c2.Status != "exhausted" {
		t.Fatalf("expected exhausted, got %v / %s", err, c2.Status)
	}
	_, err = uc.RetryCase(context.Background(), c.ID, "fail3")
	if !errors.Is(err, domain.ErrNotActive) {
		t.Fatalf("expected ErrNotActive, got %v", err)
	}
}

type updateErrRepo struct{ *fakeDunningRepo }

func (updateErrRepo) UpdateCase(ctx context.Context, c domain.DunningCase) error {
	return errors.New("update failed")
}

func TestStartCase_InvalidInvoice(t *testing.T) {
	uc := NewDunningUsecase(&fakeDunningRepo{})
	if _, err := uc.StartCase(context.Background(), "", 3); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestStartCase_DefaultMaxAttempts(t *testing.T) {
	uc := NewDunningUsecase(&fakeDunningRepo{})
	c, err := uc.StartCase(context.Background(), "inv-1", 0)
	if err != nil || c.MaxAttempts != 3 || c.Status != "active" {
		t.Fatalf("unexpected: %+v %v", c, err)
	}
}

func TestListCases(t *testing.T) {
	uc := NewDunningUsecase(&fakeDunningRepo{})
	if _, err := uc.ListCases(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRetryCase_NoID(t *testing.T) {
	uc := NewDunningUsecase(&fakeDunningRepo{})
	if _, err := uc.RetryCase(context.Background(), "", "e"); err == nil {
		t.Fatal("expected error")
	}
}

func TestRetryCase_NotFound(t *testing.T) {
	uc := NewDunningUsecase(&fakeDunningRepo{})
	if _, err := uc.RetryCase(context.Background(), "missing", "e"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestRetryCase_StillActive(t *testing.T) {
	uc := NewDunningUsecase(&fakeDunningRepo{})
	c, _ := uc.StartCase(context.Background(), "inv-1", 5)
	c2, err := uc.RetryCase(context.Background(), c.ID, "first fail")
	if err != nil || c2.Status != "active" || c2.Attempts != 1 || c2.LastError != "first fail" {
		t.Fatalf("unexpected: %+v %v", c2, err)
	}
}

func TestRetryCase_UpdateError(t *testing.T) {
	base := &fakeDunningRepo{cases: map[string]domain.DunningCase{"case-1": {ID: "case-1", InvoiceID: "inv-1", MaxAttempts: 3, Status: "active"}}}
	uc := NewDunningUsecase(updateErrRepo{base})
	if _, err := uc.RetryCase(context.Background(), "case-1", "e"); err == nil {
		t.Fatal("expected update error")
	}
}

func TestResolveCase_NoID(t *testing.T) {
	uc := NewDunningUsecase(&fakeDunningRepo{})
	if _, err := uc.ResolveCase(context.Background(), ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestResolveCase_NotFound(t *testing.T) {
	uc := NewDunningUsecase(&fakeDunningRepo{})
	if _, err := uc.ResolveCase(context.Background(), "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestResolveCase_Success(t *testing.T) {
	repo := &fakeDunningRepo{}
	uc := NewDunningUsecase(repo)
	c, _ := uc.StartCase(context.Background(), "inv-1", 3)
	r, err := uc.ResolveCase(context.Background(), c.ID)
	if err != nil || r.Status != "recovered" || r.LastError != "" {
		t.Fatalf("unexpected: %+v %v", r, err)
	}
	r2, err := uc.ResolveCase(context.Background(), c.ID)
	if err != nil || r2.Status != "recovered" {
		t.Fatalf("expected already recovered: %+v %v", r2, err)
	}
}

func TestResolveCase_UpdateError(t *testing.T) {
	base := &fakeDunningRepo{cases: map[string]domain.DunningCase{"case-1": {ID: "case-1", InvoiceID: "inv-1", MaxAttempts: 3, Status: "active"}}}
	uc := NewDunningUsecase(updateErrRepo{base})
	if _, err := uc.ResolveCase(context.Background(), "case-1"); err == nil {
		t.Fatal("expected update error")
	}
}
