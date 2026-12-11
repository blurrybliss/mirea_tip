# PZ06: GORM ORM с PostgreSQL

CRUD API используя GORM:
- Модели User, Note, Tag
- Связь 1:N (User → Notes)
- Связь M:N (Note ↔ Tags)
- AutoMigrate для создания схемы
- Preload для жадной загрузки

## Требования

- PostgreSQL 14+
- Go 1.22+

## Настройка

```bash
# Windows PowerShell
setx DB_DSN "host=127.0.0.1 user=postgres password=*** dbname=pz6_gorm port=5432 sslmode=disable"

# Linux/macOS
export DB_DSN='host=127.0.0.1 user=postgres password=*** dbname=pz6_gorm port=5432 sslmode=disable'
```

Создайте базу данных:
```sql
CREATE DATABASE pz6_gorm;
```

## Запуск

```bash
go run ./cmd/server
```

Сервер запускается на `:8080`.

## Тестирование

```bash
# Health
curl http://localhost:8080/health

# Создать пользователя
curl -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{"name":"Alice","email":"alice@example.com"}'

# Создать заметку с тегами
curl -X POST http://localhost:8080/notes -H "Content-Type: application/json" -d '{"title":"Первая заметка","content":"Hello GORM","userId":1,"tags":["go","gorm"]}'

# Получить заметку с пользователем и тегами
curl http://localhost:8080/notes/1
```

## Структура проекта

```
pz06/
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
├── go.sum
├── compose.yaml
├── .env.example
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Зависимости

- `gorm.io/gorm` — ORM
- `gorm.io/driver/postgres` — PostgreSQL driver
- `github.com/go-chi/chi/v5` — router