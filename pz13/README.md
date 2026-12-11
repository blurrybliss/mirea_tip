# PZ13: Профилирование Go (pprof)

Демонстрация CPU профилирования, бенчмарков и оптимизации.

## Запуск

```bash
go run ./cmd/api
```

Сервер запускается на `:8080` с pprof на `/debug/pprof/`.

## Профилирование

```bash
# CPU профиль (30 секунд)
go tool pprof -http=:9999 http://localhost:8080/debug/pprof/profile?seconds=30

# Heap профиль
go tool pprof -http=:9998 http://localhost:8080/debug/pprof/heap

# Goroutine профиль
go tool pprof -http=:9997 http://localhost:8080/debug/pprof/goroutine

# Block/Mutex профили (включить в коде)
# runtime.SetBlockProfileRate(1)
# runtime.SetMutexProfileFraction(1)
```

## Нагрузочное тестирование

```bash
# Установка hey
go install github.com/rakyll/hey@latest

# Запуск нагрузки
hey -n 200 -c 8 http://localhost:8080/work
hey -n 200 -c 8 http://localhost:8080/work-fast
```

## Бенчмарки

```bash
go test -bench=. -benchmem ./internal/work
```

## Структура проекта

```
pz13/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   └── work/
│       ├── slow.go
│       └── slow_test.go
├── go.mod
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Эндпоинты

- `GET /work` — медленный рекурсивный Фибоначчи (n=38)
- `GET /work-fast` — быстрый итеративный Фибоначчи (n=38)
- `/debug/pprof/*` — pprof эндпоинты

## Ключевые концепции

- `import _ "net/http/pprof"` — регистрация pprof хендлеров
- `go tool pprof -http=:PORT` — веб UI для анализа профилей
- `testing.B` — бенчмарки с ns/op, B/op, allocs/op
- Ручной замер времени через `defer work.TimeIt("name")()`
- Оптимизация: рекурсивный → итеративный Фибоначчи

## Команды pprof

```bash
# Консоль
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30
(pprof) top          # топ функций
(pprof) list Fib     # исходник с аннотациями
(pprof) web          # SVG граф вызовов

# Веб UI (рекомендуется)
go tool pprof -http=:9999 http://localhost:8080/debug/pprof/profile?seconds=30
```