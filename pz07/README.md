# PZ07: Redis кэш

Простой HTTP API для демонстрации операций Redis:
- `GET /set?key=...&value=...` — установить ключ с TTL 10 сек
- `GET /get?key=...` — получить значение по ключу
- `GET /ttl?key=...` — проверить оставшийся TTL

## Требования

- Redis (локально или Docker)
- Go 1.22+

## Запуск Redis

```bash
docker run --name redis -p 6379:6379 redis
```

## Запуск сервера

```bash
go run ./cmd/server
```

Сервер запускается на `:8080`.

## Тестирование

```bash
curl "http://localhost:8080/set?key=test&value=hello"
curl "http://localhost:8080/get?key=test"
curl "http://localhost:8080/ttl?key=test"
```

## Структура проекта

```
pz07/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   └── cache/
│       └── cache.go
├── go.mod
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Зависимости

- `github.com/redis/go-redis/v9` — Redis клиент

## Ключевые концепции

- Команды `SET` / `GET` / `TTL`
- TTL (Time-To-Live) для автоматического удаления ключей
- Подключение через `redis.NewClient`
- Context для всех операций