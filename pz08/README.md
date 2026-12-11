# PZ08: MongoDB CRUD API

REST API для заметок с MongoDB:
- `POST /api/v1/notes` — создание заметки
- `GET /api/v1/notes` — список заметок (поддерживает `?q=&limit=&skip=`)
- `GET /api/v1/notes/{id}` — получение заметки по ID
- `PATCH /api/v1/notes/{id}` — частичное обновление
- `DELETE /api/v1/notes/{id}` — удаление заметки

## Требования

- MongoDB (локально или Docker)
- Go 1.22+

## Запуск с Docker

```bash
docker compose up -d
```

## Запуск сервера

```bash
go run ./cmd/api
```

Сервер запускается на `:8080`.

## Тестирование

```bash
# Создание
curl -X POST http://localhost:8080/api/v1/notes -H "Content-Type: application/json" -d '{"title":"Первая заметка","content":"Hello Mongo!"}'

# Список
curl "http://localhost:8080/api/v1/notes?limit=5&skip=0&q=first"

# Получить по ID
curl http://localhost:8080/api/v1/notes/<id>

# Обновление
curl -X PATCH http://localhost:8080/api/v1/notes/<id> -H "Content-Type: application/json" -d '{"content":"Updated content"}'

# Удаление
curl -i -X DELETE http://localhost:8080/api/v1/notes/<id>
```

## Переменные окружения

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| MONGO_URI | mongodb://root:secret@localhost:27017/?authSource=admin | Строка подключения MongoDB |
| MONGO_DB | pz8 | Имя базы данных |
| HTTP_ADDR | :8080 | Адрес сервера |

## Структура проекта

```
pz08/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── db/
│   │   └── mongo.go
│   └── notes/
│       ├── model.go
│       ├── repo.go
│       └── handler.go
├── docker-compose.yml
├── go.mod
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Зависимости

- `github.com/go-chi/chi/v5` — роутер
- `go.mongodb.org/mongo-driver` — MongoDB driver

## Ключевые концепции

- BSON сериализация с тегами `bson`
- ObjectID для поля `_id`
- Context с таймаутом для всех операций
- Индексы (уникальный на title)
- Regex поиск для фильтрации по заголовку
- Пагинация через skip/limit