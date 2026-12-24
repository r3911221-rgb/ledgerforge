# LedgerForge

Open-source billing, metering and payment orchestration platform.

[![CI](https://github.com/r3911221-rgb/ledgerforge/actions/workflows/ci.yml/badge.svg)](https://github.com/r3911221-rgb/ledgerforge/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go)
![License](https://img.shields.io/badge/License-Apache%202.0-blue)

## What is LedgerForge?

A set of Go microservices for double-entry ledger, billing, payments, metering, tax, dunning, webhooks and reconciliation.

## Services

| Service | Port | Responsibility |
|---|---|---|
| ledger | 8080 | double-entry accounts, transactions, reversal |
| billing | 8081 | plans, subscriptions, invoices |
| payments | 8082 | payment intents, provider routing |
| webhook | 8083 | endpoints, deliveries, HMAC signatures |
| reconciliation | 8084 | payment matching, exceptions |
| dunning | 8085 | failed payment retries |
| auth | 8086 | tenants, API keys |
| metering | 8087 | usage events, summaries |
| notification | 8088 | email, sms, push |
| fraud | 8089 | risk scoring (Python) |
| tax | 8090 | tax rules, calculation |

## Quick start

    cp .env.example .env
    docker compose up --build

## Local development (no Docker)

    pkg install golang postgresql
    initdb $PREFIX/var/lib/postgresql
    pg_ctl -D $PREFIX/var/lib/postgresql start
    createdb ledgerforge
    make test

## Security

Every service requires an `X-API-Key` header (except `/health` and the fraud service).
Tenant endpoints on auth require `X-Admin-Key`.

## License

Apache License 2.0 — see [LICENSE](LICENSE).
