package httpadapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ledgerflow/webhook/internal/domain"
	"github.com/ledgerflow/webhook/internal/usecase"
)

type fakeWHRepo struct{ eps []domain.Endpoint }

func (f *fakeWHRepo) CreateEndpoint(ctx context.Context, e domain.Endpoint) (domain.Endpoint, error) {
	e.ID = "ep-1"
	f.eps = append(f.eps, e)
	return e, nil
}
func (f *fakeWHRepo) ListEndpoints(ctx context.Context) ([]domain.Endpoint, error) { return f.eps, nil }
func (f *fakeWHRepo) ListActiveEndpoints(ctx context.Context) ([]domain.Endpoint, error) {
	return f.eps, nil
}
func (f *fakeWHRepo) CreateDelivery(ctx context.Context, d domain.Delivery) (domain.Delivery, error) {
	d.ID = "del-1"
	return d, nil
}
func (f *fakeWHRepo) UpdateDelivery(ctx context.Context, d domain.Delivery) error { return nil }
func (f *fakeWHRepo) ListDeliveries(ctx context.Context) ([]domain.Delivery, error) {
	return nil, nil
}

func newWebhookServer(repo *fakeWHRepo) http.Handler {
	return NewHandler(usecase.NewWebhookUsecase(repo), nil).Routes()
}

func TestWebhookHandler_CreateEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/endpoints", strings.NewReader(`{"url":"https://example.com/hook","secret":"s1"}`))
	newWebhookServer(&fakeWHRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestWebhookHandler_CreateEndpointInvalid(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/endpoints", strings.NewReader(`{"url":"https://example.com/hook"}`))
	newWebhookServer(&fakeWHRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestWebhookHandler_CreateEndpointBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/endpoints", strings.NewReader(`{bad`))
	newWebhookServer(&fakeWHRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestWebhookHandler_ListEndpoints(t *testing.T) {
	rec := httptest.NewRecorder()
	newWebhookServer(&fakeWHRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/endpoints", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestWebhookHandler_TriggerEvent(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(`{"event_type":"invoice.issued","payload":{"id":"inv-1"}}`))
	newWebhookServer(&fakeWHRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestWebhookHandler_TriggerEventInvalid(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(`{"event_type":"","payload":{}}`))
	newWebhookServer(&fakeWHRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestWebhookHandler_TriggerEventBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(`{bad`))
	newWebhookServer(&fakeWHRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestWebhookHandler_ListDeliveries(t *testing.T) {
	rec := httptest.NewRecorder()
	newWebhookServer(&fakeWHRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/deliveries", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
