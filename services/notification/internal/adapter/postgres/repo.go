package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/notification/internal/domain"
	authmw "github.com/ledgerflow/shared-go/pkg/auth"
)

// NotificationRepo implements NotificationRepository using PostgreSQL
type NotificationRepo struct {
	db *pgxpool.Pool
}

func NewNotificationRepo(db *pgxpool.Pool) *NotificationRepo {
	return &NotificationRepo{db: db}
}

func (r *NotificationRepo) Create(ctx context.Context, n domain.Notification) (domain.Notification, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO notifications (tenant_id, channel, recipient, subject, body, status)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		authmw.TenantID(ctx), n.Channel, n.Recipient, n.Subject, n.Body, n.Status,
	).Scan(&n.ID)
	return n, err
}

func (r *NotificationRepo) Get(ctx context.Context, id string) (domain.Notification, error) {
	var n domain.Notification
	err := r.db.QueryRow(ctx, `
		SELECT id, channel, recipient, COALESCE(subject,''), body, status, attempts, COALESCE(last_error,'')
		FROM notifications WHERE id=$1 AND tenant_id=$2`, id, authmw.TenantID(ctx)).
		Scan(&n.ID, &n.Channel, &n.Recipient, &n.Subject, &n.Body, &n.Status, &n.Attempts, &n.LastError)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return n, domain.ErrNotFound
		}
		return n, err
	}
	return n, nil
}

func (r *NotificationRepo) List(ctx context.Context) ([]domain.Notification, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, channel, recipient, COALESCE(subject,''), body, status, attempts, COALESCE(last_error,'')
		FROM notifications WHERE tenant_id = $1 ORDER BY created_at DESC`, authmw.TenantID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Notification{}
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.Channel, &n.Recipient, &n.Subject, &n.Body, &n.Status, &n.Attempts, &n.LastError); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *NotificationRepo) Update(ctx context.Context, n domain.Notification) error {
	_, err := r.db.Exec(ctx, `
		UPDATE notifications SET status=$1, attempts=$2, last_error=$3 WHERE id=$4 AND tenant_id=$5`,
		n.Status, n.Attempts, n.LastError, n.ID, authmw.TenantID(ctx),
	)
	return err
}
