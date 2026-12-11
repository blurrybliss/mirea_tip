# PZ04: CRUD с Chi Router

REST API для задач с роутером `chi`:
- `GET /health` — проверка здоровья
- `GET /api/tasks` — список задач
- `POST /api/tasks` — создание задачи
- `GET /api/tasks/{id}` — получение задачи
- `PUT /api/tasks/{id}` — обновление задачи
- `DELETE /api/tasks/{id}` — удаление задачи

## Запуск

```bash
go run .
```

Сервер запускается на `:8080`.

## Тестирование

```bash
# Создание
curl -X POST http://localhost:8080/api/tasks -H "Content-Type: application/json" -d '{"title":"Изучить chi"}'

# Список
curl http://localhost:8080/api/tasks

# Получить по ID
curl http://localhost:8080/api/tasks/1

# Обновление
curl -X PUT http://localhost:8080/api/tasks/1 -H "Content-Type: application/json" -d '{"title":"Изучить chi глубже","done":true}'

# Удаление
curl -X DELETE http://localhost:8080/api/tasks/1
```

## Структура проекта

```
pz04/
├── main.go
├── internal/
│   └── task/
│       ├── model.go
│       ├── repo.go
│       └── handler.go
├── pkg/
│   └── middleware/
│       ├── logger.go
│       └── cors.go
├── go.mod
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Зависимости

- `github.com/go-chi/chi/v5` — роутер
- `github.com/go-chi/chi/v5/middleware` — встроенные middleware