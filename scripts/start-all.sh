#!/data/data/com.termux/files/usr/bin/bash
set -e
export DATABASE_URL="postgres://u0_a222@localhost:5432/ledgerforge?sslmode=disable"
export AUTH_URL=http://127.0.0.1:8086
export LEDGER_URL=http://127.0.0.1:8080
export BILLING_URL=http://127.0.0.1:8081
export FRAUD_URL=http://127.0.0.1:8089
export WEBHOOK_URL=http://127.0.0.1:8083
export NOTIFICATION_URL=http://127.0.0.1:8088
export ADMIN_KEY=dev-admin-key
export FRAUD_API_KEY=fraud-dev-key
export FRAUD_API_KEY=fraud-dev-key

B=$HOME/ledgerforge/bin
nohup $B/auth-api > ~/auth.log 2>&1 &
nohup $B/ledger-api > ~/ledger.log 2>&1 &
nohup $B/billing-api > ~/billing.log 2>&1 &
nohup $B/payments-api > ~/payments.log 2>&1 &
nohup $B/webhook-api > ~/webhook.log 2>&1 &
nohup $B/reconciliation-api > ~/reconciliation.log 2>&1 &
nohup $B/dunning-api > ~/dunning.log 2>&1 &
nohup $B/metering-api > ~/metering.log 2>&1 &
nohup $B/notification-api > ~/notification.log 2>&1 &
nohup $B/tax-api > ~/tax.log 2>&1 &
nohup python3 $HOME/ledgerforge/services/fraud/fraud_api.py > ~/fraud.log 2>&1 &
