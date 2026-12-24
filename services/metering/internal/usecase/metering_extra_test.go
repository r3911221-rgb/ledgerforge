package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/metering/internal/domain"
)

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
