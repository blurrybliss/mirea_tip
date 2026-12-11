# PZ6: GORM ORM with PostgreSQL

CRUD API using GORM with:
- User, Note, Tag models
- 1:N relationship (User → Notes)
- M:N relationship (Note ↔ Tags)
- AutoMigrate for schema creation
- Preload for eager loading

## Requirements

- PostgreSQL 14+
- Go 1.22+

## Setup

```bash
# Windows PowerShell
setx DB_DSN "host=127.0.0.1 user=postgres password=*** dbname=pz6_gorm port=5432 sslmode=disable"

# Linux/macOS
export DB_DSN='host=127.0.0.1 user=postgres password=*** dbname=pz6_gorm port=5432 sslmode=disable'
```

Create database:
```sql
CREATE DATABASE pz6_gorm;
```

## Run

```bash
go run ./cmd/server
```

Server starts on `:8080`.

## Test

```bash
# Health
curl http://localhost:8080/health

# Create user
curl -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{"name":"Alice","email":"alice@example.com"}'

# Create note with tags
curl -X POST http://localhost:8080/notes -H "Content-Type: application/json" -d '{"title":"First note","content":"Hello GORM","userId":1,"tags":["go","gorm"]}'

# Get note with user and tags
curl http://localhost:8080/notes/1
```

## Project Structure

```
pz6-gorm/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── db/
│   │   └── postgres.go
│   ├── models/
│   │   └── models.go
│   └── http/
│       ├── router.go
│       └── handlers.go
├── go.mod
└── README.md
```

## Dependencies

- `gorm.io/gorm` — ORM
- `gorm.io/driver/postgres` — PostgreSQL driver
- `github.com/go-chi/chi/v5` — router