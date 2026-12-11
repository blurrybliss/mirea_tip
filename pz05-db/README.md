# PZ5: PostgreSQL with database/sql

Simple CLI app demonstrating PostgreSQL connection, INSERT and SELECT using `database/sql` with `pgx` driver.

## Requirements

- PostgreSQL 14+
- Go 1.22+

## Setup

1. Create database and table:
```sql
CREATE DATABASE todo;
\c todo
CREATE TABLE IF NOT EXISTS tasks (
  id         SERIAL PRIMARY KEY,
  title      TEXT        NOT NULL,
  done       BOOLEAN     NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

2. Set environment variable:
```bash
# Windows PowerShell
setx DATABASE_URL "postgres://postgres:password@localhost:5432/todo?sslmode=disable"

# Linux/macOS
export DATABASE_URL=postgres://postgres:password@localhost:5432/todo?sslmode=disable
```

## Run

```bash
go run .
```

## What it does

1. Connects to PostgreSQL with connection pool settings
2. Inserts 3 sample tasks
3. Lists all tasks with formatted output

## Project Structure

```
pz5-db/
├── main.go
├── db.go
├── repository.go
├── go.mod
└── README.md
```

## Key Concepts

- `database/sql` — standard interface
- `pgx` driver — PostgreSQL driver
- Connection pool: `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`
- Parameterized queries with `$1`, `$2` placeholders (prevents SQL injection)
- `context.WithTimeout` for all DB operations