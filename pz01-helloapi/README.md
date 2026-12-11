# PZ1: Minimal HTTP Server with UUID

Go HTTP server with two endpoints:
- `/hello` — returns plain text
- `/user` — returns JSON with generated UUID

## Requirements

- Go 1.22+
- Git

## Run

```bash
go run ./cmd/server
```

Server starts on `:8080` (configurable via `APP_PORT` env var).

## Test

```bash
curl http://localhost:8080/hello
curl http://localhost:8080/user
```

## Build

```bash
go build -o helloapi.exe ./cmd/server
./helloapi.exe
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| APP_PORT | 8080    | HTTP server port |

## Project Structure

```
helloapi/
├── cmd/
│   └── server/
│       └── main.go
├── go.mod
├── go.sum
└── README.md
```

## Dependencies

- `github.com/google/uuid` — UUID generation