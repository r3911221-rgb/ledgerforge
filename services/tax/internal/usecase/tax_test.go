package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/tax/internal/domain"
)

type fakeTaxRepo struct {
	rules map[string]domain.TaxRule
}

func newFakeTaxRepo() *fakeTaxRepo {
	return &fakeTaxRepo{rules: map[string]domain.TaxRule{
		"US": {ID: "1", Country: "US", TaxName: "US Sales Tax", RateBps: 800},
		"IN": {ID: "2", Country: "IN", TaxName: "India GST", RateBps: 1800},
	}}
}

func (f *fakeTaxRepo) GetRuleByCountry(ctx context.Context, country string) (domain.TaxRule, error) {
	r, ok := f.rules[country]
	if !ok {
		return r, domain.ErrRuleNotFound
	}
	return r, nil
}
func (f *fakeTaxRepo) ListRules(ctx context.Context) ([]domain.TaxRule, error) { return nil, nil }
func (f *fakeTaxRepo) UpsertRule(ctx context.Context, r domain.TaxRule) (domain.TaxRule, error) {
	f.rules[r.Country] = r
	return r, nil
}

func TestTax_Calculate(t *testing.T) {
	uc := NewTaxUsecase(newFakeTaxRepo())
	calc, err := uc.Calculate(context.Background(), "in", 10000)
	if err != nil {
		t.Fatal(err)
	}
	if calc.TaxAmount != 1800 || calc.TotalAmount != 11800 {
		t.Fatalf("expected tax 1800 total 11800, got %+v", calc)
	}
}

func TestTax_UnknownCountry(t *testing.T) {
	uc := NewTaxUsecase(newFakeTaxRepo())
	_, err := uc.Calculate(context.Background(), "ZZ", 1000)
	if !errors.Is(err, domain.ErrRuleNotFound) {
		t.Fatalf("expected ErrRuleNotFound, got %v", err)
	}
}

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
