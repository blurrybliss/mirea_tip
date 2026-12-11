# PZ3: HTTP Server with net/http

REST API for tasks with:
- `GET /health` — health check
- `GET /tasks` — list tasks (supports `?q=` filter)
- `POST /tasks` — create task (JSON body: `{"title": "..."}`)
- `GET /tasks/{id}` — get task by ID

## Run

```bash
go run ./cmd/server
```

Server starts on `:8080`.

## Test

```bash
curl -i http://localhost:8080/health
curl -i -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"Buy milk"}'
curl -i http://localhost:8080/tasks
curl -i "http://localhost:8080/tasks?q=milk"
curl -i http://localhost:8080/tasks/1
```

## Project Structure

```
pz3-http/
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
└── README.md
```

## Features

- Standard library `net/http` only
- Middleware logging (method, path, status, duration)
- JSON request/response handling
- Query parameter filtering
- Path parameter parsing
- Proper HTTP status codes