package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/auth/internal/domain"
)

type tenantErrRepo struct{ *fakeAuthRepo }

func (tenantErrRepo) TenantExists(ctx context.Context, id string) (bool, error) {
	return false, errors.New("db down")
}

type createKeyErrRepo struct{ *fakeAuthRepo }

func (createKeyErrRepo) CreateAPIKey(ctx context.Context, k domain.APIKey, hash string) (domain.APIKey, error) {
	return domain.APIKey{}, errors.New("insert failed")
}

func TestCreateTenant_Invalid(t *testing.T) {
	uc := NewAuthUsecase(&fakeAuthRepo{})
	if _, err := uc.CreateTenant(context.Background(), ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateTenant_Success(t *testing.T) {
	uc := NewAuthUsecase(&fakeAuthRepo{})
	tn, err := uc.CreateTenant(context.Background(), "Acme")
	if err != nil || tn.Name != "Acme" {
		t.Fatalf("unexpected: %+v %v", tn, err)
	}
}

func TestListTenants(t *testing.T) {
	uc := NewAuthUsecase(&fakeAuthRepo{})
	if _, err := uc.ListTenants(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestCreateAPIKey_InvalidTenantID(t *testing.T) {
	uc := NewAuthUsecase(&fakeAuthRepo{})
	if _, err := uc.CreateAPIKey(context.Background(), ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateAPIKey_TenantNotFound(t *testing.T) {
	uc := NewAuthUsecase(&fakeAuthRepo{})
	if _, err := uc.CreateAPIKey(context.Background(), "nope"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestCreateAPIKey_TenantExistsError(t *testing.T) {
	uc := NewAuthUsecase(tenantErrRepo{&fakeAuthRepo{}})
	if _, err := uc.CreateAPIKey(context.Background(), "t1"); err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateAPIKey_RepoError(t *testing.T) {
	uc := NewAuthUsecase(createKeyErrRepo{&fakeAuthRepo{}})
	if _, err := uc.CreateAPIKey(context.Background(), "t1"); err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateAPIKey_KeyFormat(t *testing.T) {
	uc := NewAuthUsecase(&fakeAuthRepo{})
	k, err := uc.CreateAPIKey(context.Background(), "t1")
	if err != nil {
		t.Fatal(err)
	}
	if len(k.RawKey) != 56 || k.Prefix != k.RawKey[:12] || !k.Active {
		t.Fatalf("unexpected key: %+v", k)
	}
}

func TestVerifyAPIKey_Empty(t *testing.T) {
	uc := NewAuthUsecase(&fakeAuthRepo{})
	if _, err := uc.VerifyAPIKey(context.Background(), ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestVerifyAPIKey_Inactive(t *testing.T) {
	repo := &fakeAuthRepo{keys: map[string]domain.APIKey{hashKey("raw-key"): {TenantID: "t1", Active: false}}}
	uc := NewAuthUsecase(repo)
	if _, err := uc.VerifyAPIKey(context.Background(), "raw-key"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
}

func TestListKeysByTenant(t *testing.T) {
	uc := NewAuthUsecase(&fakeAuthRepo{})
	if _, err := uc.ListKeysByTenant(context.Background(), ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if _, err := uc.ListKeysByTenant(context.Background(), "t1"); err != nil {
		t.Fatal(err)
	}
}
