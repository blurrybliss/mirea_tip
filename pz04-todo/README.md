# PZ4: CRUD with Chi Router

REST API for tasks using `chi` router:
- `GET /health` — health check
- `GET /api/tasks` — list tasks
- `POST /api/tasks` — create task
- `GET /api/tasks/{id}` — get task
- `PUT /api/tasks/{id}` — update task
- `DELETE /api/tasks/{id}` — delete task

## Run

```bash
go run .
```

Server starts on `:8080`.

## Test

```bash
# Create
curl -X POST http://localhost:8080/api/tasks -H "Content-Type: application/json" -d '{"title":"Learn chi"}'

# List
curl http://localhost:8080/api/tasks

# Get by ID
curl http://localhost:8080/api/tasks/1

# Update
curl -X PUT http://localhost:8080/api/tasks/1 -H "Content-Type: application/json" -d '{"title":"Learn chi deeper","done":true}'

# Delete
curl -X DELETE http://localhost:8080/api/tasks/1
```

## Project Structure

```
pz4-todo/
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
└── README.md
```

## Dependencies

- `github.com/go-chi/chi/v5` — router
- `github.com/go-chi/chi/v5/middleware` — built-in middleware