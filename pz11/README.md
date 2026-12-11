# PZ11: REST API для заметок

CRUD API для заметок:
- `POST /api/v1/notes` — создание заметки
- `GET /api/v1/notes` — список заметок
- `GET /api/v1/notes/{id}` — получение заметки
- `PATCH /api/v1/notes/{id}` — обновление заметки
- `DELETE /api/v1/notes/{id}` — удаление заметки

## Запуск

```bash
go run ./cmd/api
```

Сервер запускается на `:8080`.

## Тестирование

```bash
# Создание
curl -X POST http://localhost:8080/api/v1/notes \
  -H "Content-Type: application/json" \
  -d '{"title":"Первая заметка","content":"Это тест"}'

# Список
curl http://localhost:8080/api/v1/notes

# Получить по ID
curl http://localhost:8080/api/v1/notes/1

# Обновление
curl -X PATCH http://localhost:8080/api/v1/notes/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Обновленный заголовок"}'

# Удаление
curl -i -X DELETE http://localhost:8080/api/v1/notes/1
```

## Структура проекта

```
pz11/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── core/
│   │   ├── note.go
│   │   └── service/
│   │       └── note_service.go
│   ├── http/
│   │   ├── handlers/
│   │   │   └── notes.go
│   │   └── router.go
│   └── repo/
│       └── note_mem.go
├── api/
│   └── openapi.yaml
├── go.mod
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Зависимости

- `github.com/go-chi/chi/v5` — роутер

## Архитектура

- **Handler layer**: обработка HTTP запросов/ответов
- **Service layer**: бизнес-логика
- **Repository layer**: доступ к данным (in-memory)
- **Core models**: структуры данных

## Дальнейшие шаги

- Добавить персистентность БД (PostgreSQL/MongoDB)
- Добавить аутентификацию (JWT из PZ10)
- Добавить OpenAPI документацию (PZ12)