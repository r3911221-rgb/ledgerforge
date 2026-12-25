-- Reconciliation records table for matching PSP/bank statements against internal payments
CREATE TABLE IF NOT EXISTS recon_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id TEXT NOT NULL UNIQUE,
    invoice_id TEXT NOT NULL,
    amount BIGINT NOT NULL,
    currency TEXT NOT NULL,
    provider TEXT NOT NULL,
    status TEXT NOT NULL,
    reason TEXT,
    matched_payment_id TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE recon_records ADD COLUMN IF NOT EXISTS tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

CREATE INDEX IF NOT EXISTS idx_recon_records_tenant ON recon_records(tenant_id);

ALTER TABLE recon_records DROP CONSTRAINT IF EXISTS recon_records_external_id_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_recon_records_tenant_external ON recon_records(tenant_id, external_id);
