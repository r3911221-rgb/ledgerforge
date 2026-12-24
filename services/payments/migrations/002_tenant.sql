ALTER TABLE payment_intents ADD COLUMN IF NOT EXISTS tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

CREATE INDEX IF NOT EXISTS idx_payment_intents_tenant ON payment_intents(tenant_id);

ALTER TABLE payment_intents DROP CONSTRAINT IF EXISTS payment_intents_idempotency_key_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_payment_intents_tenant_idem ON payment_intents(tenant_id, idempotency_key);
