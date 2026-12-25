-- Tax rules per country with basis points (bps)
CREATE TABLE IF NOT EXISTS tax_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    country TEXT NOT NULL UNIQUE,
    tax_name TEXT NOT NULL,
    rate_bps INT NOT NULL CHECK (rate_bps >= 0)
);

INSERT INTO tax_rules (country, tax_name, rate_bps) VALUES
  ('US', 'US Sales Tax', 800),
  ('IN', 'India GST', 1800),
  ('EU', 'EU VAT', 2000),
  ('GB', 'UK VAT', 2000)
ON CONFLICT (country) DO NOTHING;

ALTER TABLE tax_rules ADD COLUMN IF NOT EXISTS tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

CREATE INDEX IF NOT EXISTS idx_tax_rules_tenant ON tax_rules(tenant_id);

ALTER TABLE tax_rules DROP CONSTRAINT IF EXISTS tax_rules_country_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_tax_rules_tenant_country ON tax_rules(tenant_id, country);
