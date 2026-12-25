package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/metering/internal/domain"
)

type fakeMeterRepo struct{ total int64; count int }

func (f *fakeMeterRepo) IngestEvents(ctx context.Context, events []domain.UsageEvent) (int, int, error) {
	for _, e := range events { f.total += e.Quantity; f.count++ }
	return len(events), 0, nil
}
func (f *fakeMeterRepo) ListEvents(ctx context.Context, limit, offset int) ([]domain.UsageEvent, error) { return nil, nil }
func (f *fakeMeterRepo) GetSummary(ctx context.Context, accountID, metric string) (domain.UsageSummary, error) {
	return domain.UsageSummary{AccountID: accountID, Metric: metric, TotalQuantity: f.total, EventCount: f.count}, nil
}

func TestMetering_IngestAndSummary(t *testing.T) {
	repo := &fakeMeterRepo{}
	uc := NewMeteringUsecase(repo)
	_, _, err := uc.IngestEvents(context.Background(), []domain.UsageEvent{})
	if err == nil { t.Fatal("expected error for empty batch") }
	_, _, err = uc.IngestEvents(context.Background(), []domain.UsageEvent{{EventID:"e1",AccountID:"a1",Metric:"api",Quantity:10}})
	if err != nil { t.Fatal(err) }
	sum, err := uc.GetSummary(context.Background(), "a1", "api")
	if err != nil || sum.TotalQuantity != 10 || sum.EventCount != 1 { t.Fatalf("bad summary: %+v %v", sum, err) }
	_, err = uc.GetSummary(context.Background(), "", "")
	if !errors.Is(err, domain.ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput, got %v", err) }
}

func TestIngestEvents_InvalidFields(t *testing.T) {
	uc := NewMeteringUsecase(&fakeMeterRepo{})
	cases := []domain.UsageEvent{
		{EventID: "", AccountID: "a1", Metric: "api", Quantity: 1},
		{EventID: "e1", AccountID: "", Metric: "api", Quantity: 1},
		{EventID: "e1", AccountID: "a1", Metric: "", Quantity: 1},
		{EventID: "e1", AccountID: "a1", Metric: "api", Quantity: 0},
	}
	for _, c := range cases {
		if _, _, err := uc.IngestEvents(context.Background(), []domain.UsageEvent{c}); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput for %+v, got %v", c, err)
		}
	}
}

func TestListEvents(t *testing.T) {
	uc := NewMeteringUsecase(&fakeMeterRepo{})
	if _, err := uc.ListEvents(context.Background(), 0, -1); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.ListEvents(context.Background(), 500, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := uc.ListEvents(context.Background(), 10, 5); err != nil {
		t.Fatal(err)
	}
}

func TestGetSummary_Success(t *testing.T) {
	uc := NewMeteringUsecase(&fakeMeterRepo{total: 42, count: 3})
	sum, err := uc.GetSummary(context.Background(), "a1", "api")
	if err != nil || sum.TotalQuantity != 42 || sum.EventCount != 3 {
		t.Fatalf("unexpected: %+v %v", sum, err)
	}
}
