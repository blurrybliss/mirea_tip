# PZ15: Unit тестирование (testing, testify)

Unit тесты для Go пакетов с использованием стандартной библиотеки `testing` и `testify`.

## Запуск тестов

```bash
# Все тесты
go test ./...

# Подробный вывод
go test -v ./...

# Покрытие
go test -cover ./...

# HTML отчёт покрытия
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Бенчмарки
go test -bench=. ./internal/mathx
```

## Структура проекта

```
pz15/
├── internal/
│   ├── mathx/
│   │   ├── mathx.go
│   │   └── mathx_test.go
│   ├── stringsx/
│   │   ├── stringsx.go
│   │   └── stringsx_test.go
│   └── service/
│       ├── service.go
│       └── service_test.go
├── go.mod
├── go.sum
├── verification.txt
├── ОТЧЕТ.md
└── README.md
```

## Паттерны тестирования

### Табличные тесты
```go
cases := []struct{a, b, want int}{{2, 3, 5}, {10, -5, 5}}
for _, c := range cases {
    assert.Equal(t, c.want, Sum(c.a, c.b))
}
```

### Подтесты с t.Run
```go
for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        assert.Equal(t, tt.expected, Clip(tt.input, tt.max))
    })
}
```

### Тестирование ошибок
```go
_, err := Divide(10, 0)
assert.Error(t, err)
assert.Equal(t, "divide by zero", err.Error())
```

### testify assert vs require
- `assert` — продолжает тест при ошибке
- `require` — останавливает тест при ошибке (для предусловий)

### Стаб/Мок для изоляции
```go
type stubRepo struct{ users map[string]User }
func (r stubRepo) ByEmail(email string) (User, error) { ... }

svc := New(stubRepo{users: map[string]User{...}})
```

### Бенчмарки
```go
func BenchmarkSum(b *testing.B) {
    for i := 0; i < b.N; i++ { _ = Sum(123, 456) }
}
```

Запуск: `go test -bench=. -benchmem ./internal/mathx`

## Целевое покрытие

≥ 70% покрытие в пакетах `mathx`, `stringsx`, `service`.