# PZ03: HTTP сервер на net/http

REST API для задач:
- `GET /health` — проверка здоровья
- `GET /tasks` — список задач (поддерживает фильтр `?q=`)
- `POST /tasks` — создание задачи (JSON: `{"title": "..."}`)
- `GET /tasks/{id}` — получение задачи по ID

## Запуск

```bash
go run ./cmd/server
```

Сервер запускается на `:8080`.

## Тестирование

```bash
curl -i http://localhost:8080/health
curl -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"Купить молоко"}'
curl -i http://localhost:8080/tasks
curl -i "http://localhost:8080/tasks?q=молоко"
curl -i http://localhost:8080/tasks/1
```

## Структура проекта

```
pz03/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── api/
│   │   ├── handlers.go
│   │   ├── middleware.go
│   │   └── responses.go
│   └── storage/
│       └── memory.go
├── go.mod
├── go.sum
├── Makefile
├── requests.md
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Особенности

- Только стандартная библиотека `net/http`
- Middleware логирования (метод, путь, статус, длительность)
- Обработка JSON запросов/ответов
- Фильтрация по query параметрам
- Парсинг path параметров
- Корректные HTTP коды статуса