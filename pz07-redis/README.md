# PZ7: Redis Cache

Simple HTTP API demonstrating Redis operations:
- `GET /set?key=...&value=...` — set key with 10s TTL
- `GET /get?key=...` — get value by key
- `GET /ttl?key=...` — get remaining TTL

## Requirements

- Redis (local or Docker)
- Go 1.22+

## Run Redis

```bash
docker run --name redis -p 6379:6379 redis
```

## Run Server

```bash
go run ./cmd/server
```

Server starts on `:8080`.

## Test

```bash
curl "http://localhost:8080/set?key=test&value=hello"
curl "http://localhost:8080/get?key=test"
curl "http://localhost:8080/ttl?key=test"
```

## Project Structure

```
pz7-redis/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   └── cache/
│       └── cache.go
├── go.mod
└── README.md
```

## Dependencies

- `github.com/redis/go-redis/v9` — Redis client

## Key Concepts

- `SET` / `GET` / `TTL` commands
- TTL (Time-To-Live) for automatic expiration
- Connection via `redis.NewClient`
- Context for all operations