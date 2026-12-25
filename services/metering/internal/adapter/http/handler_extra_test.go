package httpadapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ledgerflow/metering/internal/domain"
	"github.com/ledgerflow/metering/internal/usecase"
)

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
