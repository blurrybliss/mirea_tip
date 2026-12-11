# PZ14: Database Optimization & Connection Pool

Notes API with PostgreSQL optimizations:
- Connection pool tuning
- Prepared statements
- Keyset pagination (vs OFFSET/LIMIT)
- Batch queries (N+1 prevention)
- Indexes

## Requirements

- PostgreSQL 14+
- Go 1.22+

## Setup

```bash
# Windows PowerShell
setx DATABASE_URL "postgres://postgres:password@localhost:5432/notes?sslmode=disable"

# Linux/macOS
export DATABASE_URL=postgres://postgres:password@localhost:5432/notes?sslmode=disable
```

Create database and table:
```sql
CREATE DATABASE notes;
\c notes
CREATE TABLE IF NOT EXISTS notes (
  id BIGSERIAL PRIMARY KEY,
  title TEXT NOT NULL,
  content TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_notes_created_id ON notes (created_at DESC, id DESC);
```

## Run

```bash
go run ./cmd/api
```

Server starts on `:8080`.

## Endpoints

```
POST   /api/v1/notes           # Create
GET    /api/v1/notes           # List (OFFSET/LIMIT)
GET    /api/v1/notes/keyset    # List (keyset pagination)
GET    /api/v1/notes/batch     # Batch get by IDs
GET    /api/v1/notes/{id}      # Get by ID
PATCH  /api/v1/notes/{id}      # Update
DELETE /api/v1/notes/{id}      # Delete
```

## Test

```bash
# Create
curl -X POST http://localhost:8080/api/v1/notes \
  -H "Content-Type: application/json" \
  -d '{"title":"Note 1","content":"Content 1"}'

# List with offset
curl "http://localhost:8080/api/v1/notes?limit=10&offset=0"

# Keyset pagination
curl "http://localhost:8080/api/v1/notes/keyset?limit=10"
curl "http://localhost:8080/api/v1/notes/keyset?limit=10&cursor_created=2025-01-15T10:00:00Z&cursor_id=5"

# Batch get
curl "http://localhost:8080/api/v1/notes/batch?ids=1,2,3"

# Get by ID
curl http://localhost:8080/api/v1/notes/1

# Update
curl -X PATCH http://localhost:8080/api/v1/notes/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Updated"}'

# Delete
curl -i -X DELETE http://localhost:8080/api/v1/notes/1
```

## Project Structure

```
pz14-dbopt/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── db/
│   │   └── db.go
│   └── notes/
│       ├── model.go
│       ├── repo.go
│       └── handler.go
├── go.mod
└── README.md
```

## Optimizations

1. **Connection Pool**: `SetMaxOpenConns(20)`, `SetMaxIdleConns(10)`, `SetConnMaxLifetime(30min)`, `SetConnMaxIdleTime(5min)`

2. **Prepared Statements**: Reusable query plans for insert, get, list

3. **Keyset Pagination**: `WHERE (created_at, id) < (?, ?)` instead of OFFSET

4. **Batch Queries**: `WHERE id IN (...)` to prevent N+1

5. **Indexes**: Composite index on `(created_at DESC, id DESC)`

## Load Testing

```bash
# Install hey
go install github.com/rakyll/hey@latest

# Test different endpoints
hey -n 1000 -c 20 http://localhost:8080/api/v1/notes?limit=20
hey -n 1000 -c 20 http://localhost:8080/api/v1/notes/keyset?limit=20
```

## EXPLAIN ANALYZE

```sql
EXPLAIN (ANALYZE, BUFFERS) 
SELECT * FROM notes ORDER BY created_at DESC, id DESC LIMIT 20 OFFSET 1000;

EXPLAIN (ANALYZE, BUFFERS) 
SELECT * FROM notes WHERE (created_at, id) < ('2025-01-15', 1000) ORDER BY created_at DESC, id DESC LIMIT 20;
```