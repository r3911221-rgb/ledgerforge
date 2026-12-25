package httpadapter

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ledgerflow/metering/internal/domain"
	"github.com/ledgerflow/metering/internal/usecase"
	authmw "github.com/ledgerflow/shared-go/pkg/auth"
)

type fakeVerifier struct{}

func (fakeVerifier) VerifyAPIKey(ctx context.Context, key string) (string, error) {
	if key == "test-key" {
		return "tenant-1", nil
	}
	return "", errors.New("invalid api key")
}

func newTestServer() http.Handler {
	h := NewHandler(nil, nil)
	return authmw.Middleware(fakeVerifier{}, "/health")(h.Routes())
}

func TestHandlerRequiresAPIKey(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/protected", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestHandlerRejectsInvalidKey(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("X-API-Key", "wrong-key")
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestHandlerAcceptsValidKey(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/not-a-route", nil)
	req.Header.Set("X-API-Key", "test-key")
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, req)
	if rec.Code == http.StatusUnauthorized {
		t.Fatal("valid key should not return 401")
	}
}

type fakeMeterRepo struct {
	total int64
	count int
}

func (f *fakeMeterRepo) IngestEvents(ctx context.Context, events []domain.UsageEvent) (int, int, error) {
	for _, e := range events {
		f.total += e.Quantity
		f.count++
	}
	return len(events), 0, nil
}

func (f *fakeMeterRepo) ListEvents(ctx context.Context, limit, offset int) ([]domain.UsageEvent, error) {
	return nil, nil
}

func (f *fakeMeterRepo) GetSummary(ctx context.Context, accountID, metric string) (domain.UsageSummary, error) {
	return domain.UsageSummary{AccountID: accountID, Metric: metric, TotalQuantity: f.total, EventCount: f.count}, nil
}

func newMeteringServer(repo *fakeMeterRepo) http.Handler {
	return NewHandler(usecase.NewMeteringUsecase(repo), nil).Routes()
}

func TestMeteringHandler_IngestEvents(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/usage/events", strings.NewReader(`{"events":[{"event_id":"e1","account_id":"a1","metric":"api","quantity":10}]}`))
	newMeteringServer(&fakeMeterRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestMeteringHandler_IngestEventsEmpty(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/usage/events", strings.NewReader(`{"events":[]}`))
	newMeteringServer(&fakeMeterRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestMeteringHandler_IngestEventsInvalid(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/usage/events", strings.NewReader(`{"events":[{"event_id":"e1","account_id":"a1","metric":"api","quantity":0}]}`))
	newMeteringServer(&fakeMeterRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestMeteringHandler_IngestEventsBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/usage/events", strings.NewReader(`{bad`))
	newMeteringServer(&fakeMeterRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestMeteringHandler_ListEvents(t *testing.T) {
	rec := httptest.NewRecorder()
	newMeteringServer(&fakeMeterRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/usage/events?limit=10&offset=0", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestMeteringHandler_GetSummary(t *testing.T) {
	rec := httptest.NewRecorder()
	newMeteringServer(&fakeMeterRepo{total: 10, count: 1}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/usage/summary?account_id=a1&metric=api", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestMeteringHandler_GetSummaryInvalid(t *testing.T) {
	rec := httptest.NewRecorder()
	newMeteringServer(&fakeMeterRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/usage/summary", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
