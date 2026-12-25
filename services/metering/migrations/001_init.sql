-- Usage events table with event_id idempotency
CREATE TABLE IF NOT EXISTS usage_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id TEXT NOT NULL UNIQUE,
    account_id TEXT NOT NULL,
    metric TEXT NOT NULL,
    quantity BIGINT NOT NULL CHECK (quantity > 0),
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_usage_account_metric ON usage_events(account_id, metric);

ALTER TABLE usage_events ADD COLUMN IF NOT EXISTS tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

CREATE INDEX IF NOT EXISTS idx_usage_events_tenant ON usage_events(tenant_id);

ALTER TABLE usage_events DROP CONSTRAINT IF EXISTS usage_events_event_id_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_usage_events_tenant_event ON usage_events(tenant_id, event_id);
