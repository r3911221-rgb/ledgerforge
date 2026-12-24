ALTER TABLE accounts ADD COLUMN IF NOT EXISTS tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';
ALTER TABLE ledger_entries ADD COLUMN IF NOT EXISTS tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_reference_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_transactions_tenant_reference ON transactions(tenant_id, reference);

CREATE INDEX IF NOT EXISTS idx_accounts_tenant ON accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_transactions_tenant ON transactions(tenant_id);
CREATE INDEX IF NOT EXISTS idx_entries_tenant ON ledger_entries(tenant_id);

DROP VIEW IF EXISTS account_balances;
CREATE VIEW account_balances AS
SELECT a.tenant_id, a.id AS account_id, a.name, a.type, a.currency,
       COALESCE(SUM(CASE WHEN e.direction = 'credit' THEN e.amount ELSE -e.amount END), 0) AS balance
FROM accounts a
LEFT JOIN ledger_entries e ON e.account_id = a.id
GROUP BY a.tenant_id, a.id, a.name, a.type, a.currency;
