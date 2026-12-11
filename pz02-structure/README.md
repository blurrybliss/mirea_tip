# PZ2: Go Project Structure

Minimal Go project with proper structure:
- `cmd/myapp/main.go` — entry point
- `internal/app/app.go` — HTTP server with handlers
- `utils/logger.go` — request logging utilities

## Endpoints

- `GET /` — plain text response
- `GET /ping` — JSON response with status and timestamp

## Run

```bash
go run ./cmd/myapp
```

Server starts on `:8080`.

## Test

```bash
curl -i http://localhost:8080/
curl -i http://localhost:8080/ping
```

## Project Structure

```
myapp/
├── cmd/
│   └── myapp/
│       └── main.go
├── internal/
│   └── app/
│       └── app.go
├── utils/
│   └── logger.go
├── go.mod
└── README.md
```

## Build

```bash
go build -o bin/myapp.exe ./cmd/myapp
./bin/myapp.exe
```