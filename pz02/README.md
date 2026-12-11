# PZ02: Структура Go проекта

Минимальный Go проект с правильной структурой:
- `cmd/myapp/main.go` — точка входа
- `internal/app/app.go` — HTTP сервер с обработчиками
- `utils/logger.go` — утилиты логирования запросов

## Эндпоинты

- `GET /` — обычный текст
- `GET /ping` — JSON с статусом и временной меткой

## Запуск

```bash
go run ./cmd/myapp
```

Сервер запускается на `:8080`.

## Тестирование

```bash
curl -i http://localhost:8080/
curl -i http://localhost:8080/ping
```

## Структура проекта

```
pz02/
├── cmd/
│   └── myapp/
│       └── main.go
├── internal/
│   └── app/
│       └── app.go
├── utils/
│   └── logger.go
├── go.mod
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Сборка

```bash
go build -o bin/myapp.exe ./cmd/myapp
./bin/myapp.exe
```