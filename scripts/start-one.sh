#!/data/data/com.termux/files/usr/bin/bash
set -e
SVC="$1"
export DATABASE_URL="postgres://u0_a222@localhost:5432/ledgerforge?sslmode=disable"
export AUTH_URL=http://127.0.0.1:8086
export ADMIN_KEY=dev-admin-key
export FRAUD_API_KEY=fraud-dev-key
export FRAUD_API_KEY=fraud-dev-key
export LEDGER_URL=http://127.0.0.1:8080
export BILLING_URL=http://127.0.0.1:8081
export FRAUD_URL=http://127.0.0.1:8089
export WEBHOOK_URL=http://127.0.0.1:8083
export NOTIFICATION_URL=http://127.0.0.1:8088
pkill -f "$SVC-api" || true
sleep 0.3
nohup $HOME/ledgerforge/bin/$SVC-api > ~/$SVC.log 2>&1 &
sleep 2
cat ~/$SVC.log
