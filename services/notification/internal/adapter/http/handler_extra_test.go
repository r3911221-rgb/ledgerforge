package httpadapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ledgerflow/notification/internal/domain"
	"github.com/ledgerflow/notification/internal/usecase"
)

type fakeNotifRepo struct{ n domain.Notification }

func (f *fakeNotifRepo) Create(ctx context.Context, n domain.Notification) (domain.Notification, error) {
	n.ID = "n-1"
	f.n = n
	return n, nil
}
func (f *fakeNotifRepo) Get(ctx context.Context, id string) (domain.Notification, error) {
	if id != "n-1" {
		return domain.Notification{}, domain.ErrNotFound
	}
	return f.n, nil
}
func (f *fakeNotifRepo) List(ctx context.Context) ([]domain.Notification, error) {
	return []domain.Notification{f.n}, nil
}
func (f *fakeNotifRepo) Update(ctx context.Context, n domain.Notification) error {
	f.n = n
	return nil
}

func newNotificationServer(repo *fakeNotifRepo) http.Handler {
	return NewHandler(usecase.NewNotificationUsecase(repo), nil).Routes()
}

func TestNotificationHandler_Send(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/notifications", strings.NewReader(`{"channel":"email","recipient":"a@b.com","subject":"Hi","body":"Body"}`))
	newNotificationServer(&fakeNotifRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestNotificationHandler_SendInvalid(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/notifications", strings.NewReader(`{"channel":"fax","recipient":"a@b.com","body":"Body"}`))
	newNotificationServer(&fakeNotifRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestNotificationHandler_SendBadJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/notifications", strings.NewReader(`{bad`))
	newNotificationServer(&fakeNotifRepo{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestNotificationHandler_List(t *testing.T) {
	rec := httptest.NewRecorder()
	newNotificationServer(&fakeNotifRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/notifications", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestNotificationHandler_Get(t *testing.T) {
	srv := newNotificationServer(&fakeNotifRepo{n: domain.Notification{ID: "n-1", Channel: "email"}})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/notifications/n-1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/notifications/missing", nil))
	if rec2.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec2.Code)
	}
}
