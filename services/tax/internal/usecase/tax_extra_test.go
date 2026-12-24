package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/tax/internal/domain"
)

func TestListRules(t *testing.T) {
	uc := NewTaxUsecase(newFakeTaxRepo())
	if _, err := uc.ListRules(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestUpsertRule_Invalid(t *testing.T) {
	uc := NewTaxUsecase(newFakeTaxRepo())
	if _, err := uc.UpsertRule(context.Background(), "", "GST", 1800); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if _, err := uc.UpsertRule(context.Background(), "IN", "", 1800); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if _, err := uc.UpsertRule(context.Background(), "IN", "GST", -1); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestUpsertRule_Success(t *testing.T) {
	uc := NewTaxUsecase(newFakeTaxRepo())
	r, err := uc.UpsertRule(context.Background(), " in ", "India GST", 1800)
	if err != nil {
		t.Fatal(err)
	}
	if r.Country != "IN" || r.RateBps != 1800 {
		t.Fatalf("unexpected rule: %+v", r)
	}
}

func TestCalculate_Invalid(t *testing.T) {
	uc := NewTaxUsecase(newFakeTaxRepo())
	if _, err := uc.Calculate(context.Background(), "", 100); err == nil {
		t.Fatal("expected error for empty country")
	}
	if _, err := uc.Calculate(context.Background(), "IN", 0); err == nil {
		t.Fatal("expected error for zero amount")
	}
	if _, err := uc.Calculate(context.Background(), "IN", -5); err == nil {
		t.Fatal("expected error for negative amount")
	}
}
