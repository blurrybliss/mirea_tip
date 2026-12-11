# PZ11: Notes REST API Design

CRUD API for notes:
- `POST /api/v1/notes` — create note
- `GET /api/v1/notes` — list notes
- `GET /api/v1/notes/{id}` — get note
- `PATCH /api/v1/notes/{id}` — update note
- `DELETE /api/v1/notes/{id}` — delete note

## Run

```bash
go run ./cmd/api
```

Server starts on `:8080`.

## Test

```bash
# Create
curl -X POST http://localhost:8080/api/v1/notes \
  -H "Content-Type: application/json" \
  -d '{"title":"First note","content":"This is a test"}'

# List
curl http://localhost:8080/api/v1/notes

# Get by ID
curl http://localhost:8080/api/v1/notes/1

# Update
curl -X PATCH http://localhost:8080/api/v1/notes/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Updated title"}'

# Delete
curl -i -X DELETE http://localhost:8080/api/v1/notes/1
```

## Project Structure

```
notes-api/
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
└── README.md
```

## Dependencies

- `github.com/go-chi/chi/v5` — router

## Architecture

- **Handler layer**: HTTP request/response handling
- **Service layer**: Business logic
- **Repository layer**: Data access (in-memory)
- **Core models**: Data structures

## Next Steps

- Add database persistence (PostgreSQL/MongoDB)
- Add authentication (JWT from PZ10)
- Add OpenAPI documentation (PZ12)