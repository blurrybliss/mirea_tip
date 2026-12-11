# PZ16: Интеграционное тестирование с Docker

Интеграционные тесты для Notes API с реальным PostgreSQL в Docker.

## Варианты

### А. docker-compose (ручное управление БД)

```bash
# Запуск тестовой БД
docker compose up -d

# Запуск тестов
DB_DSN="postgres://test:test@localhost:54321/notes_test?sslmode=disable" go test -v ./integration/...

# Остановка БД
docker compose down -v
```

### Б. testcontainers-go (автоматическое управление БД)

```bash
# Тесты сами поднимают/останавливают БД
go test -v ./integration/...
```

## Покрытие тестов

- `POST /notes` — создание заметки → 201 Created
- `GET /notes/{id}` — получение заметки → 200 OK
- `GET /notes` — список заметок
- `PATCH /notes/{id}` — обновление заметки
- `DELETE /notes/{id}` — удаление заметки → 204 No Content

## Структура проекта

```
pz16/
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
│   ├── notes_integration_test.go    # Вариант А (docker-compose)
│   └── notes_tc_integration_test.go # Вариант Б (testcontainers)
├── docker-compose.yml
├── go.mod
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Зависимости

- `github.com/gin-gonic/gin` — веб фреймворк
- `github.com/lib/pq` — PostgreSQL драйвер
- `github.com/testcontainers/testcontainers-go` — testcontainers
- `github.com/testcontainers/testcontainers-go/modules/postgres` — PostgreSQL модуль

## Ключевые концепции

### Изоляция тестов
- Каждый тест получает свехую схему БД через `MustApplyMigrations`
- Testcontainers: новый контейнер на каждый запуск
- docker-compose: ручная очистка между тестами

### Паттерны тестов
```go
// Вариант А: подключение к существующей БД
dsn := os.Getenv("DB_DSN")
srv := newServer(t, dsn)

// Вариант Б: testcontainers управляет жизненным циклом БД
dsn, stop := withPostgres(t)
defer stop()
```

### CI интеграция
```yaml
# GitHub Actions пример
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

## Запуск

```bash
# Вариант А
docker compose up -d
DB_DSN="postgres://test:test@localhost:54321/notes_test?sslmode=disable" go test -v ./integration/...

# Вариант Б (требует Docker)
go test -v ./integration/...
```