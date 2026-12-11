# PZ16: Integration Testing with Docker

Integration tests for Notes API using real PostgreSQL in Docker.

## Variants

### A. docker-compose (Manual DB Management)

```bash
# Start test DB
docker compose up -d

# Run tests
DB_DSN="postgres://test:test@localhost:54321/notes_test?sslmode=disable" go test -v ./integration/...

# Stop DB
docker compose down -v
```

### B. testcontainers-go (Automatic DB Management)

```bash
# Tests start/stop DB automatically
go test -v ./integration/...
```

## Test Coverage

- `POST /notes` — create note → 201 Created
- `GET /notes/{id}` — get note → 200 OK
- `GET /notes` — list notes
- `PATCH /notes/{id}` — update note
- `DELETE /notes/{id}` — delete note → 204 No Content

## Project Structure

```
pz16-integration/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── db/
│   │   └── migrate.go
│   ├── httpapi/
│   │   └── handlers.go
│   ├── models/
│   │   └── note.go
│   ├── repo/
│   │   └── postgres.go
│   └── service/
│       └── service.go
├── integration/
│   ├── notes_integration_test.go    # Variant A (docker-compose)
│   └── notes_tc_integration_test.go # Variant B (testcontainers)
├── docker-compose.yml
├── go.mod
└── README.md
```

## Dependencies

- `github.com/gin-gonic/gin` — web framework
- `github.com/lib/pq` — PostgreSQL driver
- `github.com/testcontainers/testcontainers-go` — testcontainers
- `github.com/testcontainers/testcontainers-go/modules/postgres` — PostgreSQL module

## Key Concepts

### Test Isolation
- Each test gets fresh DB schema via `MustApplyMigrations`
- Testcontainers: new container per test run
- docker-compose: manual cleanup between tests

### Test Patterns
```go
// Variant A: connect to existing DB
dsn := os.Getenv("DB_DSN")
srv := newServer(t, dsn)

// Variant B: testcontainers manages DB lifecycle
dsn, stop := withPostgres(t)
defer stop()
```

### CI Integration
```yaml
# GitHub Actions example
services:
  postgres:
    image: postgres:16
    env:
      POSTGRES_USER: test
      POSTGRES_PASSWORD: test
      POSTGRES_DB: notes_test
    ports: [5432:5432]
    options: --health-cmd="pg_isready" --health-interval=10s

steps:
  - run: go test -v ./integration/...
```

## Run

```bash
# Variant A
docker compose up -d
DB_DSN="postgres://test:test@localhost:54321/notes_test?sslmode=disable" go test -v ./integration/...

# Variant B (requires Docker)
go test -v ./integration/...
```