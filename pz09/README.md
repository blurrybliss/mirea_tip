# PZ09: Регистрация и вход с bcrypt

Эндпоинты аутентификации:
- `POST /auth/register` — регистрация пользователя (email + пароль)
- `POST /auth/login` — вход пользователя (email + пароль)

## Требования

- PostgreSQL 14+
- Go 1.22+

## Настройка

```bash
# Windows PowerShell
setx DB_DSN "postgres://postgres:password@localhost:5432/pz9?sslmode=disable"

# Linux/macOS
export DB_DSN=postgres://postgres:password@localhost:5432/pz9?sslmode=disable
```

Создайте базу данных:
```sql
CREATE DATABASE pz9;
```

## Запуск

```bash
go run ./cmd/api
```

Сервер запускается на `:8080` (настраивается через `APP_ADDR`).

## Тестирование

```bash
# Регистрация
curl -i -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"Secret123!"}'

# Дубликат регистрации → 409
curl -i -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"AnotherPass"}'

# Вход (верный)
curl -i -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"Secret123!"}'

# Вход (неверный) → 401
curl -i -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"wrong"}'
```

## Структура проекта

```
pz09/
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
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Зависимости

- `github.com/go-chi/chi/v5` — роутер
- `gorm.io/gorm` — ORM
- `gorm.io/driver/postgres` — PostgreSQL driver
- `golang.org/x/crypto/bcrypt` — хэширование паролей

## Примечания по безопасности

- Пароли хэшируются через bcrypt (cost настраивается через `BCRYPT_COST`, по умолчанию 12)
- Общие сообщения об ошибках (нет перечисления пользователей)
- Пароль не логируется
- В продакшене нужен HTTPS