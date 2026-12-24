# Changelog

## [0.5.0] - 2026-12-24
### Added
- shared-go packages: config, httpx, auth
- auth middleware in all services (X-API-Key)
- tenant_id migration and tenant filter (ledger, billing, payments, webhook, dunning, metering, notification, reconciliation, tax)
- admin key protection for auth tenant endpoints

### Security
- 401 for missing or invalid API key
- cross-tenant isolation
- admin key required for tenant and api-key management

## [0.4.0] - 2026-12-24
### Added
- Tax service (:8090) with country rules and bps calculation
- Billing auto-events (invoice.issued -> webhook + notification)
- Docker + CI + start-all updates for tax service

## [0.3.0] - 2026-12-24
### Added
- Auth service with tenants and API keys
- Metering service (usage events + summary)

## [0.2.0] - 2026-12-24
### Added
- Dunning, notification, reconciliation services
- Docker compose for core services

## [0.1.0] - 2026-12-24
### Added
- Ledger, billing, payments, webhook services
- PostgreSQL migrations and unit tests
