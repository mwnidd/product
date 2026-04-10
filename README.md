# Product Service

Fiber-based Golang service implementing `POST /product` and `PATCH /product/{id}` with clean architecture, dependency injection, PostgreSQL persistence, Swagger docs, and layered tests.

## Structure

```text
main.go                 application entrypoint
internal/app            dependency injection bootstrap
internal/config         environment configuration
internal/platform       infrastructure concerns
internal/product
  /delivery/http        Fiber handlers and request decoding
  /domain               entities and domain rules
  /port                 inbound/outbound interfaces for adapters
  /repository           PostgreSQL implementation
  /usecase              orchestration/use cases
tests/e2e               component tests within the service
docs                    API contract document
```

Dependency direction points inward:
- `internal/product/delivery/http` -> `internal/product/usecase`
- `internal/product/repository` -> `internal/product/port` and `internal/product/domain`
- `internal/product/usecase` -> `internal/product/port` and `internal/product/domain`

The composition root in `internal/app` is the only place that wires concrete adapters into use cases.

## Requirements

- Go 1.24+
- PostgreSQL 14+

## Environment

```bash
export APP_PORT=8080
export DATABASE_URL=postgres://postgres:postgres@localhost:5432/productdb?sslmode=disable
```

## Start PostgreSQL

```bash
docker compose up -d postgres
```

## Apply Migration

```bash
psql "$DATABASE_URL" -f migrations/001_create_products.sql
```

## Start Service

```bash
go mod tidy
go run .
```

The service will be available at `http://localhost:8080` and Swagger UI at `http://localhost:8080/api-docs`.
The source API contract lives in `docs/api_contract.yaml`, and the server exposes the embedded spec at `http://localhost:8080/api-docs/swagger-spec.yaml`.

## Tests

```bash
go test ./...
```

Repository integration test requires PostgreSQL:

```bash
export TEST_POSTGRES_DSN=$DATABASE_URL
go test ./internal/product/repository -run Integration
```

## API Examples

Create product:

```bash
curl -X POST http://localhost:8080/product \
  -H 'Content-Type: application/json' \
  -d '{
    "name":"Notebook",
    "description":"Starter pack",
    "sale_price":99.99,
    "price":149.99
  }'
```

Patch selected fields only:

```bash
curl -X PATCH http://localhost:8080/product/PRODUCT_ID \
  -H 'Content-Type: application/json' \
  -d '{
    "description": null,
    "price": 159.99
  }'
```
