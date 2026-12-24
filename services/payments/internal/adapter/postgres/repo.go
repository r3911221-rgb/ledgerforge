package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ledgerflow/payments/internal/domain"
	authmw "github.com/ledgerflow/shared-go/pkg/auth"
)

// PaymentRepo implements PaymentRepository using PostgreSQL
type PaymentRepo struct {
	db *pgxpool.Pool
}

func NewPaymentRepo(db *pgxpool.Pool) *PaymentRepo {
	return &PaymentRepo{db: db}
}

func (r *PaymentRepo) CreateIntent(ctx context.Context, p domain.PaymentIntent) (domain.PaymentIntent, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO payment_intents (tenant_id, invoice_id, amount, currency, provider, status, idempotency_key)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id`,
		authmw.TenantID(ctx), p.InvoiceID, p.Amount, p.Currency, p.Provider, p.Status, p.IdempotencyKey,
	).Scan(&p.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.PaymentIntent{}, domain.ErrDuplicateKey
		}
		return domain.PaymentIntent{}, err
	}
	return p, nil
}

func (r *PaymentRepo) GetIntent(ctx context.Context, id string) (domain.PaymentIntent, error) {
	var p domain.PaymentIntent
	err := r.db.QueryRow(ctx, `
		SELECT id, invoice_id, amount, currency, provider, status, idempotency_key
		FROM payment_intents WHERE id = $1 AND tenant_id = $2`, id, authmw.TenantID(ctx)).
		Scan(&p.ID, &p.InvoiceID, &p.Amount, &p.Currency, &p.Provider, &p.Status, &p.IdempotencyKey)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return p, domain.ErrNotFound
		}
		return p, err
	}
	return p, nil
}

func (r *PaymentRepo) ListIntents(ctx context.Context) ([]domain.PaymentIntent, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, invoice_id, amount, currency, provider, status, idempotency_key
		FROM payment_intents WHERE tenant_id = $1 ORDER BY created_at DESC`, authmw.TenantID(ctx))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []domain.PaymentIntent{}
	for rows.Next() {
		var p domain.PaymentIntent
		if err := rows.Scan(&p.ID, &p.InvoiceID, &p.Amount, &p.Currency, &p.Provider, &p.Status, &p.IdempotencyKey); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *PaymentRepo) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := r.db.Exec(ctx, `UPDATE payment_intents SET status=$1 WHERE id=$2 AND tenant_id=$3`, status, id, authmw.TenantID(ctx))
	return err
}
