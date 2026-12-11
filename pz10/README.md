# PZ10: JWT аутентификация

JWT аутентификация с middleware:
- `POST /api/v1/login` — получить JWT токен
- `GET /api/v1/me` — профиль текущего пользователя (требует auth)
- `GET /api/v1/admin/stats` — только для админа

## Требования

- Go 1.22+

## Запуск

```bash
# Windows PowerShell
$env:JWT_SECRET="dev-secret"; $env:JWT_TTL="2h"; $env:APP_PORT="8080"; go run ./cmd/server

# Linux/macOS
export JWT_SECRET=dev-secret; export JWT_TTL=2h; export APP_PORT=8080; go run ./cmd/server
```

## Тестирование

```bash
# Вход как админ
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"Email":"admin@example.com","Password":"secret123"}'

# Использование токена
TOKEN=<token_from_above>
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/me
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/admin/stats

# Вход как пользователь
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"Email":"user@example.com","Password":"secret123"}'

# Пользователь не может получить доступ к админ эндпоинту → 403
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/admin/stats
```

## Структура проекта

```
pz10/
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
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Зависимости

- `github.com/go-chi/chi/v5` — роутер
- `github.com/golang-jwt/jwt/v5` — JWT библиотека
- `golang.org/x/crypto/bcrypt` — хэширование паролей

## Ключевые концепции

- HS256 симметричное подписание
- JWT claims: sub, email, role, iat, exp, iss, aud
- Цепочка middleware: AuthN (валидация токена) → AuthZ (проверка роли)
- Context для передачи claims в хендлеры
- 401 Unauthorized для неверных/просроченных токенов
- 403 Forbidden для недостаточных прав