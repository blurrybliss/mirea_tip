# PZ8: MongoDB CRUD API

REST API for notes using MongoDB:
- `POST /api/v1/notes` — create note
- `GET /api/v1/notes` — list notes (supports `?q=&limit=&skip=`)
- `GET /api/v1/notes/{id}` — get note by ID
- `PATCH /api/v1/notes/{id}` — partial update
- `DELETE /api/v1/notes/{id}` — delete note

## Requirements

- MongoDB (local or Docker)
- Go 1.22+

## Run with Docker

```bash
docker compose up -d
```

## Run Server

```bash
go run ./cmd/api
```

Server starts on `:8080`.

## Test

```bash
# Create
curl -X POST http://localhost:8080/api/v1/notes -H "Content-Type: application/json" -d '{"title":"First note","content":"Hello Mongo!"}'

# List
curl "http://localhost:8080/api/v1/notes?limit=5&skip=0&q=first"

# Get by ID
curl http://localhost:8080/api/v1/notes/<id>

# Update
curl -X PATCH http://localhost:8080/api/v1/notes/<id> -H "Content-Type: application/json" -d '{"content":"Updated content"}'

# Delete
curl -i -X DELETE http://localhost:8080/api/v1/notes/<id>
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| MONGO_URI | mongodb://root:secret@localhost:27017/?authSource=admin | MongoDB connection string |
| MONGO_DB | pz8 | Database name |
| HTTP_ADDR | :8080 | Server address |

## Project Structure

```
pz8-mongo/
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
└── README.md
```

## Dependencies

- `github.com/go-chi/chi/v5` — router
- `go.mongodb.org/mongo-driver` — MongoDB driver

## Key Concepts

- BSON serialization with `bson` tags
- ObjectID for `_id` field
- Context with timeout for all operations
- Indexes (unique on title)
- Regex search for title filtering
- Keyset-like pagination with skip/limit