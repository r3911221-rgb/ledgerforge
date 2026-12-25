package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/auth/internal/domain"
)

type fakeAuthRepo struct{ keys map[string]domain.APIKey }

func (f *fakeAuthRepo) CreateTenant(ctx context.Context, t domain.Tenant) (domain.Tenant, error) { return t, nil }
func (f *fakeAuthRepo) ListTenants(ctx context.Context) ([]domain.Tenant, error) { return nil, nil }
func (f *fakeAuthRepo) TenantExists(ctx context.Context, id string) (bool, error) { return id == "t1", nil }
func (f *fakeAuthRepo) CreateAPIKey(ctx context.Context, k domain.APIKey, hash string) (domain.APIKey, error) {
	k.ID = "k1"
	if f.keys == nil { f.keys = map[string]domain.APIKey{} }
	f.keys[hash] = k
	return k, nil
}
func (f *fakeAuthRepo) FindByHash(ctx context.Context, hash string) (domain.APIKey, error) {
	k, ok := f.keys[hash]
	if !ok { return k, domain.ErrNotFound }
	return k, nil
}
func (f *fakeAuthRepo) ListKeysByTenant(ctx context.Context, tenantID string) ([]domain.APIKey, error) { return nil, nil }

func TestAuth_VerifyKey(t *testing.T) {
	repo := &fakeAuthRepo{}
	uc := NewAuthUsecase(repo)
	k, err := uc.CreateAPIKey(context.Background(), "t1")
	if err != nil || k.RawKey == "" { t.Fatalf("create key failed: %v", err) }
	tid, err := uc.VerifyAPIKey(context.Background(), k.RawKey)
	if err != nil || tid != "t1" { t.Fatalf("verify failed: %v %s", err, tid) }
	_, err = uc.VerifyAPIKey(context.Background(), "bad-key")
	if !errors.Is(err, domain.ErrUnauthorized) { t.Fatalf("expected ErrUnauthorized, got %v", err) }
}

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
