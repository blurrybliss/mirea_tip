# PZ10: JWT Authentication

JWT-based auth with middleware:
- `POST /api/v1/login` — get JWT token
- `GET /api/v1/me` — get current user profile (requires auth)
- `GET /api/v1/admin/stats` — admin only endpoint

## Requirements

- Go 1.22+

## Run

```bash
# Windows PowerShell
$env:JWT_SECRET="dev-secret"; $env:JWT_TTL="2h"; $env:APP_PORT="8080"; go run ./cmd/server

# Linux/macOS
export JWT_SECRET=dev-secret; export JWT_TTL=2h; export APP_PORT=8080; go run ./cmd/server
```

## Test

```bash
# Login as admin
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"Email":"admin@example.com","Password":"secret123"}'

# Use token
TOKEN=<token_from_above>
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/me
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/admin/stats

# Login as user
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"Email":"user@example.com","Password":"secret123"}'

# User cannot access admin endpoint → 403
curl -H "Authorization: Bearer $USER_TOKEN" http://localhost:8080/api/v1/admin/stats
```

## Project Structure

```
pz10-auth/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── core/
│   │   ├── user.go
│   │   └── service.go
│   ├── repo/
│   │   └── user_mem.go
│   ├── http/
│   │   ├── middleware/
│   │   │   ├── authn.go
│   │   │   └── authz.go
│   │   └── router.go
│   └── platform/
│       ├── config/
│       │   └── config.go
│       └── jwt/
│           └── jwt.go
├── go.mod
└── README.md
```

## Dependencies

- `github.com/go-chi/chi/v5` — router
- `github.com/golang-jwt/jwt/v5` — JWT library
- `golang.org/x/crypto/bcrypt` — password hashing

## Key Concepts

- HS256 symmetric signing
- JWT claims: sub, email, role, iat, exp, iss, aud
- Middleware chain: AuthN (validate token) → AuthZ (check role)
- Context for passing claims to handlers
- 401 Unauthorized for invalid/expired tokens
- 403 Forbidden for insufficient permissions