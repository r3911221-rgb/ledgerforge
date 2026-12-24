ALTER TABLE usage_events ADD COLUMN IF NOT EXISTS tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

CREATE INDEX IF NOT EXISTS idx_usage_events_tenant ON usage_events(tenant_id);

ALTER TABLE usage_events DROP CONSTRAINT IF EXISTS usage_events_event_id_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_usage_events_tenant_event ON usage_events(tenant_id, event_id);
