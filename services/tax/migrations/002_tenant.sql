ALTER TABLE tax_rules ADD COLUMN IF NOT EXISTS tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

CREATE INDEX IF NOT EXISTS idx_tax_rules_tenant ON tax_rules(tenant_id);

ALTER TABLE tax_rules DROP CONSTRAINT IF EXISTS tax_rules_country_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_tax_rules_tenant_country ON tax_rules(tenant_id, country);
