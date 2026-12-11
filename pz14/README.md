# PZ14: Оптимизация БД и пул соединений

Notes API с оптимизациями PostgreSQL:
- Настройка пула соединений
- Подготовленные выражения
- Keyset пагинация (вместо OFFSET/LIMIT)
- Батч запросы (предотвращение N+1)
- Индексы

## Требования

- PostgreSQL 14+
- Go 1.22+

## Настройка

```bash
# Windows PowerShell
setx DATABASE_URL "postgres://postgres:password@localhost:5432/notes?sslmode=disable"

# Linux/macOS
export DATABASE_URL=postgres://postgres:password@localhost:5432/notes?sslmode=disable
```

Создайте базу данных и таблицу:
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

## Запуск

```bash
go run ./cmd/api
```

Сервер запускается на `:8080`.

## Эндпоинты

```
POST   /api/v1/notes           # Создание
GET    /api/v1/notes           # Список (OFFSET/LIMIT)
GET    /api/v1/notes/keyset    # Список (keyset пагинация)
GET    /api/v1/notes/batch     # Батч получение по IDs
GET    /api/v1/notes/{id}      # Получить по ID
PATCH  /api/v1/notes/{id}      # Обновление
DELETE /api/v1/notes/{id}      # Удаление
```

## Тестирование

```bash
# Создание
curl -X POST http://localhost:8080/api/v1/notes \
  -H "Content-Type: application/json" \
  -d '{"title":"Заметка 1","content":"Содержимое 1"}'

# Список с offset
curl "http://localhost:8080/api/v1/notes?limit=10&offset=0"

# Keyset пагинация
curl "http://localhost:8080/api/v1/notes/keyset?limit=10"
curl "http://localhost:8080/api/v1/notes/keyset?limit=10&cursor_created=2025-01-15T10:00:00Z&cursor_id=5"

# Батч получение
curl "http://localhost:8080/api/v1/notes/batch?ids=1,2,3"

# Получить по ID
curl http://localhost:8080/api/v1/notes/1

# Обновление
curl -X PATCH http://localhost:8080/api/v1/notes/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Обновлено"}'

# Удаление
curl -i -X DELETE http://localhost:8080/api/v1/notes/1
```

## Структура проекта

```
pz14/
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
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Оптимизации

1. **Пул соединений**: `SetMaxOpenConns(20)`, `SetMaxIdleConns(10)`, `SetConnMaxLifetime(30min)`, `SetConnMaxIdleTime(5min)`

2. **Подготовленные выражения**: переиспользование планов запросов для insert, get, list

3. **Keyset пагинация**: `WHERE (created_at, id) < (?, ?)` вместо OFFSET

4. **Батч запросы**: `WHERE id IN (...)` для предотвращения N+1

5. **Индексы**: составной индекс на `(created_at DESC, id DESC)`

## Нагрузочное тестирование

```bash
# Установка hey
go install github.com/rakyll/hey@latest

# Тестирование разных эндпоинтов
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