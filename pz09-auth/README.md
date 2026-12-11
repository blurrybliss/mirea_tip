# PZ9: User Registration & Login with bcrypt

Auth endpoints:
- `POST /auth/register` — register user (email + password)
- `POST /auth/login` — login user (email + password)

## Requirements

- PostgreSQL 14+
- Go 1.22+

## Setup

```bash
# Windows PowerShell
setx DB_DSN "postgres://postgres:password@localhost:5432/pz9?sslmode=disable"

# Linux/macOS
export DB_DSN=postgres://postgres:password@localhost:5432/pz9?sslmode=disable
```

Create database:
```sql
CREATE DATABASE pz9;
```

## Run

```bash
go run ./cmd/api
```

Server starts on `:8080` (configurable via `APP_ADDR`).

## Test

```bash
# Register
curl -i -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"Secret123!"}'

# Duplicate register → 409
curl -i -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"AnotherPass"}'

# Login (valid)
curl -i -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"Secret123!"}'

# Login (invalid) → 401
curl -i -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"wrong"}'
```

## Project Structure

```
pz9-auth/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── core/
│   │   └── user.go
│   ├── repo/
│   │   ├── postgres.go
│   │   └── user_repo.go
│   ├── http/
│   │   └── handlers/
│   │       └── auth.go
│   └── platform/
│       └── config/
│           └── config.go
├── go.mod
└── README.md
```

## Dependencies

- `github.com/go-chi/chi/v5` — router
- `gorm.io/gorm` — ORM
- `gorm.io/driver/postgres` — PostgreSQL driver
- `golang.org/x/crypto/bcrypt` — password hashing

## Security Notes

- Passwords hashed with bcrypt (cost configurable via `BCRYPT_COST`, default 12)
- Generic error messages (no user enumeration)
- Password never logged
- HTTPS required in production