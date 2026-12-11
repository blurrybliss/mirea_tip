# PZ12: Swagger/OpenAPI документация

Notes API с автогенерируемой Swagger документацией.

## Запуск

```bash
# Генерация swagger документации (после изменений кода)
swag init -g cmd/api/main.go -o docs

# Запуск сервера
go run ./cmd/api
```

Сервер запускается на `:8080`.

Swagger UI: http://localhost:8080/docs/index.html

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
pz12/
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
├── docs/                 # Сгенерировано swag
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── api/
│   └── openapi.yaml
├── go.mod
├── go.sum
├── Makefile
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Зависимости

- `github.com/go-chi/chi/v5` — роутер
- `github.com/swaggo/http-swagger` — Swagger UI handler
- `github.com/swaggo/swag` — генератор кода (dev dependency)

## Swagger аннотации

Ключевые аннотации:
- `@title`, `@version`, `@description`, `@BasePath` — уровне пакета
- `@Summary`, `@Description` — описание эндпоинта
- `@Tags` — группировка
- `@Accept`, `@Produce` — типы контента
- `@Param` — параметры (path, query, body)
- `@Success`, `@Failure` — коды ответов и типы
- `@Router` — путь и HTTP метод

## Генерация документации

```bash
# Установка swag CLI
go install github.com/swaggo/swag/cmd/swag@latest

# Генерация
swag init -g cmd/api/main.go -o docs
```

## Makefile

```makefile
.PHONY: run swagger

run:
	go run ./cmd/api

swagger:
	swag init -g cmd/api/main.go -o docs
```

Запуск: `make swagger && make run`