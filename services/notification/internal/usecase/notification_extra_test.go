package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ledgerflow/notification/internal/domain"
)

type failingCreateRepo struct{ *fakeNotifRepo }

func (failingCreateRepo) Create(ctx context.Context, n domain.Notification) (domain.Notification, error) {
	return domain.Notification{}, errors.New("create failed")
}

type failingUpdateRepo struct{ *fakeNotifRepo }

func (failingUpdateRepo) Update(ctx context.Context, n domain.Notification) error {
	return errors.New("update failed")
}

func TestSend_InvalidInput(t *testing.T) {
	uc := NewNotificationUsecase(&fakeNotifRepo{})
	if _, err := uc.Send(context.Background(), "email", "", "s", "b"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
	if _, err := uc.Send(context.Background(), "email", "a@b.com", "s", ""); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestSend_SMSAndPush(t *testing.T) {
	uc := NewNotificationUsecase(&fakeNotifRepo{})
	for _, ch := range []string{"sms", "push"} {
		n, err := uc.Send(context.Background(), ch, "9999999999", "Sub", "Body")
		if err != nil || n.Status != "sent" || n.Attempts != 1 {
			t.Fatalf("channel %s: unexpected %+v %v", ch, n, err)
		}
	}
}

func TestSend_CreateError(t *testing.T) {
	uc := NewNotificationUsecase(failingCreateRepo{&fakeNotifRepo{}})
	if _, err := uc.Send(context.Background(), "email", "a@b.com", "s", "b"); err == nil {
		t.Fatal("expected create error")
	}
}

func TestSend_UpdateError(t *testing.T) {
	uc := NewNotificationUsecase(failingUpdateRepo{&fakeNotifRepo{}})
	if _, err := uc.Send(context.Background(), "email", "a@b.com", "s", "b"); err == nil {
		t.Fatal("expected update error")
	}
}

func TestListAndGet(t *testing.T) {
	uc := NewNotificationUsecase(&fakeNotifRepo{n: domain.Notification{ID: "n-1"}})
	if l, err := uc.List(context.Background()); err != nil || len(l) != 1 {
		t.Fatalf("list: %v %v", l, err)
	}
	if _, err := uc.Get(context.Background(), ""); err == nil {
		t.Fatal("expected error for empty id")
	}
	n, err := uc.Get(context.Background(), "n-1")
	if err != nil || n.ID != "n-1" {
		t.Fatalf("get: %+v %v", n, err)
	}
}
