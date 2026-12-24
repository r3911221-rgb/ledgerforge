package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/webhook/internal/domain"
	authmw "github.com/ledgerflow/shared-go/pkg/auth"
)

// WebhookRepo implements WebhookRepository using PostgreSQL
type WebhookRepo struct {
	db *pgxpool.Pool
}

func NewWebhookRepo(db *pgxpool.Pool) *WebhookRepo {
	return &WebhookRepo{db: db}
}

func (r *WebhookRepo) CreateEndpoint(ctx context.Context, e domain.Endpoint) (domain.Endpoint, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO webhook_endpoints (tenant_id, url, secret, active) VALUES ($1,$2,$3,$4) RETURNING id`,
		authmw.TenantID(ctx), e.URL, e.Secret, e.Active,
	).Scan(&e.ID)
	return e, err
}

func (r *WebhookRepo) ListEndpoints(ctx context.Context) ([]domain.Endpoint, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, url, active FROM webhook_endpoints WHERE tenant_id = $1 ORDER BY created_at DESC`, authmw.TenantID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Endpoint{}
	for rows.Next() {
		var e domain.Endpoint
		if err := rows.Scan(&e.ID, &e.URL, &e.Active); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *WebhookRepo) ListActiveEndpoints(ctx context.Context) ([]domain.Endpoint, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, url, secret, active FROM webhook_endpoints WHERE tenant_id = $1 AND active = true`, authmw.TenantID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Endpoint{}
	for rows.Next() {
		var e domain.Endpoint
		if err := rows.Scan(&e.ID, &e.URL, &e.Secret, &e.Active); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *WebhookRepo) CreateDelivery(ctx context.Context, d domain.Delivery) (domain.Delivery, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO webhook_deliveries (tenant_id, endpoint_id, event_type, payload, status)
		VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		authmw.TenantID(ctx), d.EndpointID, d.EventType, []byte(d.Payload), d.Status,
	).Scan(&d.ID)
	return d, err
}

func (r *WebhookRepo) UpdateDelivery(ctx context.Context, d domain.Delivery) error {
	_, err := r.db.Exec(ctx, `
		UPDATE webhook_deliveries
		SET status=$1, attempts=$2, response_code=$3, last_error=$4
		WHERE id=$5 AND tenant_id=$6`,
		d.Status, d.Attempts, d.ResponseCode, d.LastError, d.ID, authmw.TenantID(ctx),
	)
	return err
}

func (r *WebhookRepo) ListDeliveries(ctx context.Context) ([]domain.Delivery, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, endpoint_id, event_type, payload, status, attempts,
		       COALESCE(response_code,0), COALESCE(last_error,'')
		FROM webhook_deliveries WHERE tenant_id = $1 ORDER BY created_at DESC`, authmw.TenantID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.Delivery{}
	for rows.Next() {
		var d domain.Delivery
		var payloadBytes []byte
		if err := rows.Scan(&d.ID, &d.EndpointID, &d.EventType, &payloadBytes, &d.Status, &d.Attempts, &d.ResponseCode, &d.LastError); err != nil {
			return nil, err
		}
		d.Payload = json.RawMessage(payloadBytes)
		out = append(out, d)
	}
	return out, rows.Err()
}

var _ = errors.Is
var _ = pgx.ErrNoRows
