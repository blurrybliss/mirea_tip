# PZ01: Минимальный HTTP сервер с UUID

Go HTTP сервер с тремя эндпоинтами:
- `/hello` — возвращает обычный текст
- `/user` — возвращает JSON сгенерированным UUID
- `/health` — проверка здоровья сервиса

## Требования

- Go 1.22+
- Git

## Запуск

```bash
go run ./cmd/server
```

Сервер запускается на порту `:8080` (настраивается через переменную окружения `APP_PORT`).

## Тестирование

```bash
curl http://localhost:8080/hello
curl http://localhost:8080/user
curl http://localhost:8080/health
```

## Сборка

```bash
go build -o server.exe ./cmd/server
./server.exe
```

## Переменные окружения

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| APP_PORT   | 8080         | Порт HTTP сервера |

## Структура проекта

```
pz01/
├── cmd/
│   └── server/
│       ├── main.go
│       ├── main_test.go
│       └── health_test.go
├── go.mod
├── go.sum
├── Makefile
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Зависимости

- `github.com/google/uuid` — генерация UUID