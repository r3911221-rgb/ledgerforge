package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ledgerflow/webhook/internal/domain"
)

type fakeWHRepo struct{ eps []domain.Endpoint }

func (f *fakeWHRepo) CreateEndpoint(ctx context.Context, e domain.Endpoint) (domain.Endpoint, error) {
	e.ID = "ep-1"; f.eps = append(f.eps, e); return e, nil
}
func (f *fakeWHRepo) ListEndpoints(ctx context.Context) ([]domain.Endpoint, error) { return f.eps, nil }
func (f *fakeWHRepo) ListActiveEndpoints(ctx context.Context) ([]domain.Endpoint, error) { return f.eps, nil }
func (f *fakeWHRepo) CreateDelivery(ctx context.Context, d domain.Delivery) (domain.Delivery, error) {
	d.ID = "del-1"; return d, nil
}
func (f *fakeWHRepo) UpdateDelivery(ctx context.Context, d domain.Delivery) error { return nil }
func (f *fakeWHRepo) ListDeliveries(ctx context.Context) ([]domain.Delivery, error) { return nil, nil }

func TestWebhook_Validation(t *testing.T) {
	uc := NewWebhookUsecase(&fakeWHRepo{})
	_, err := uc.CreateEndpoint(context.Background(), "", "")
	if !errors.Is(err, domain.ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput, got %v", err) }
	_, err = uc.TriggerEvent(context.Background(), "evt", json.RawMessage(`{"a":1}`))
	if err != nil { t.Fatal(err) }
}

type errWHRepo struct {
	*fakeWHRepo
	listErr   bool
	createErr bool
}

func (e *errWHRepo) ListActiveEndpoints(ctx context.Context) ([]domain.Endpoint, error) {
	if e.listErr {
		return nil, errors.New("list failed")
	}
	return e.fakeWHRepo.ListActiveEndpoints(ctx)
}

func (e *errWHRepo) CreateDelivery(ctx context.Context, d domain.Delivery) (domain.Delivery, error) {
	if e.createErr {
		return domain.Delivery{}, errors.New("create failed")
	}
	return e.fakeWHRepo.CreateDelivery(ctx, d)
}

func TestCreateEndpoint_Success(t *testing.T) {
	uc := NewWebhookUsecase(&fakeWHRepo{})
	ep, err := uc.CreateEndpoint(context.Background(), "https://example.com/hook", "secret-1")
	if err != nil {
		t.Fatal(err)
	}
	if ep.ID != "ep-1" || !ep.Active {
		t.Fatalf("unexpected endpoint: %+v", ep)
	}
}

func TestCreateEndpoint_MissingSecret(t *testing.T) {
	uc := NewWebhookUsecase(&fakeWHRepo{})
	if _, err := uc.CreateEndpoint(context.Background(), "https://example.com/hook", ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestListEndpointsAndDeliveries(t *testing.T) {
	repo := &fakeWHRepo{eps: []domain.Endpoint{{ID: "ep-1", URL: "https://example.com/hook"}}}
	uc := NewWebhookUsecase(repo)
	if l, err := uc.ListEndpoints(context.Background()); err != nil || len(l) != 1 {
		t.Fatalf("list endpoints: %v %v", l, err)
	}
	if _, err := uc.ListDeliveries(context.Background()); err != nil {
		t.Fatalf("list deliveries: %v", err)
	}
}

func TestTriggerEvent_InvalidInput(t *testing.T) {
	uc := NewWebhookUsecase(&fakeWHRepo{})
	if _, err := uc.TriggerEvent(context.Background(), "", json.RawMessage(`{}`)); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if _, err := uc.TriggerEvent(context.Background(), "evt", nil); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestTriggerEvent_NoEndpoints(t *testing.T) {
	uc := NewWebhookUsecase(&fakeWHRepo{})
	out, err := uc.TriggerEvent(context.Background(), "invoice.issued", json.RawMessage(`{"id":"inv-1"}`))
	if err != nil || len(out) != 0 {
		t.Fatalf("expected empty result, got %v %v", out, err)
	}
}

func TestTriggerEvent_Delivered(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	repo := &fakeWHRepo{eps: []domain.Endpoint{{ID: "ep-1", URL: srv.URL, Secret: "s3", Active: true}}}
	uc := NewWebhookUsecase(repo)
	out, err := uc.TriggerEvent(context.Background(), "invoice.issued", json.RawMessage(`{"id":"inv-1"}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].Status != "delivered" || out[0].Attempts != 1 || out[0].ResponseCode != 200 {
		t.Fatalf("unexpected delivery: %+v", out)
	}
}

func TestTriggerEvent_FailedAfterRetries(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	repo := &fakeWHRepo{eps: []domain.Endpoint{{ID: "ep-1", URL: srv.URL, Secret: "s3", Active: true}}}
	uc := NewWebhookUsecase(repo)
	out, err := uc.TriggerEvent(context.Background(), "invoice.issued", json.RawMessage(`{"id":"inv-1"}`))
	if err != nil {
		t.Fatal(err)
	}
	if out[0].Status != "failed" || out[0].Attempts != 3 || out[0].ResponseCode != 500 {
		t.Fatalf("unexpected delivery: %+v", out[0])
	}
}

func TestTriggerEvent_BadEndpointURL(t *testing.T) {
	repo := &fakeWHRepo{eps: []domain.Endpoint{{ID: "ep-1", URL: "http://127.0.0.1:1/nope", Secret: "s3", Active: true}}}
	uc := NewWebhookUsecase(repo)
	out, err := uc.TriggerEvent(context.Background(), "invoice.issued", json.RawMessage(`{"id":"inv-1"}`))
	if err != nil {
		t.Fatal(err)
	}
	if out[0].Status != "failed" || out[0].Attempts != 3 {
		t.Fatalf("unexpected delivery: %+v", out[0])
	}
}

func TestTriggerEvent_RepoErrors(t *testing.T) {
	base := &fakeWHRepo{eps: []domain.Endpoint{{ID: "ep-1", URL: "http://127.0.0.1:1/nope", Secret: "s3", Active: true}}}
	uc := NewWebhookUsecase(&errWHRepo{fakeWHRepo: base, listErr: true})
	if _, err := uc.TriggerEvent(context.Background(), "evt", json.RawMessage(`{}`)); err == nil {
		t.Fatal("expected list error")
	}
	uc2 := NewWebhookUsecase(&errWHRepo{fakeWHRepo: base, createErr: true})
	if _, err := uc2.TriggerEvent(context.Background(), "evt", json.RawMessage(`{}`)); err == nil {
		t.Fatal("expected create error")
	}
}
