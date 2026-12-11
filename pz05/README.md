# PZ05: PostgreSQL с database/sql

Простое CLI приложение для демонстрации подключения к PostgreSQL, INSERT и SELECT с использованием `database/sql` и драйвера `pgx`.

## Требования

- PostgreSQL 14+
- Go 1.22+

## Настройка

1. Создайте базу данных и таблицу:
```sql
CREATE DATABASE todo;
\c todo
CREATE TABLE IF NOT EXISTS tasks (
  id         SERIAL PRIMARY KEY,
  title      TEXT        NOT NULL,
  done       BOOLEAN     NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

2. Установите переменную окружения:
```bash
# Windows PowerShell
setx DATABASE_URL "postgres://postgres:password@localhost:5432/todo?sslmode=disable"

# Linux/macOS
export DATABASE_URL=postgres://postgres:password@localhost:5432/todo?sslmode=disable
```

## Запуск

```bash
go run .
```

## Что делает

1. Подключается к PostgreSQL с настройками пула соединений
2. Вставляет 3 примера задач
3. Выводит список всех задач с форматированием

## Структура проекта

```
pz05/
├── main.go
├── db.go
├── repository.go
├── extra.go
├── compose.yaml
├── .env.example
├── go.mod
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Ключевые концепции

- `database/sql` — стандартный интерфейс
- `pgx` driver — драйвер PostgreSQL
- Пул соединений: `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`
- Параметризованные запросы с плейсхолдерами `$1`, `$2` (защита от SQL инъекций)
- `context.WithTimeout` для всех операций с БД