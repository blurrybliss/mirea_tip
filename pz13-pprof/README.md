# PZ13: Go Profiling with pprof

Demonstrates CPU profiling, benchmarking, and optimization.

## Run

```bash
go run ./cmd/api
```

Server starts on `:8080` with pprof at `/debug/pprof/`.

## Profiling

```bash
# CPU profile (30 seconds)
go tool pprof -http=:9999 http://localhost:8080/debug/pprof/profile?seconds=30

# Heap profile
go tool pprof -http=:9998 http://localhost:8080/debug/pprof/heap

# Goroutine profile
go tool pprof -http=:9997 http://localhost:8080/debug/pprof/goroutine

# Block/Mutex profiles (enable first in code)
# runtime.SetBlockProfileRate(1)
# runtime.SetMutexProfileFraction(1)
```

## Load Test

```bash
# Install hey
go install github.com/rakyll/hey@latest

# Run load
hey -n 200 -c 8 http://localhost:8080/work
hey -n 200 -c 8 http://localhost:8080/work-fast
```

## Benchmarks

```bash
go test -bench=. -benchmem ./internal/work
```

## Project Structure

```
pz13-pprof/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   └── work/
│       ├── slow.go
│       └── slow_test.go
├── go.mod
└── README.md
```

## Endpoints

- `GET /work` — slow recursive Fibonacci (n=38)
- `GET /work-fast` — fast iterative Fibonacci (n=38)
- `/debug/pprof/*` — pprof endpoints

## Key Concepts

- `import _ "net/http/pprof"` — registers pprof handlers
- `go tool pprof -http=:PORT` — web UI for profile analysis
- `testing.B` — benchmarks with ns/op, B/op, allocs/op
- Manual timing with `defer work.TimeIt("name")()`
- Optimization: recursive → iterative Fibonacci

## pprof Commands

```bash
# Console
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30
(pprof) top          # top functions
(pprof) list Fib     # source with annotations
(pprof) web          # SVG call graph

# Web UI (recommended)
go tool pprof -http=:9999 http://localhost:8080/debug/pprof/profile?seconds=30
```