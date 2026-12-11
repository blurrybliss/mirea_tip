# PZ15: Unit Testing with testing & testify

Unit tests for Go packages using standard library `testing` and `testify`.

## Run Tests

```bash
# All tests
go test ./...

# Verbose
go test -v ./...

# Coverage
go test -cover ./...

# HTML coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Benchmarks
go test -bench=. ./internal/mathx
```

## Project Structure

```
pz15-tests/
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
└── README.md
```

## Test Patterns

### Table-Driven Tests
```go
cases := []struct{a, b, want int}{{2, 3, 5}, {10, -5, 5}}
for _, c := range cases {
    assert.Equal(t, c.want, Sum(c.a, c.b))
}
```

### Subtests with t.Run
```go
for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        assert.Equal(t, tt.expected, Clip(tt.input, tt.max))
    })
}
```

### Error Testing
```go
_, err := Divide(10, 0)
assert.Error(t, err)
assert.Equal(t, "divide by zero", err.Error())
```

### testify assert vs require
- `assert` — continues test on failure
- `require` — stops test on failure (use for preconditions)

### Stub/Mock for Isolation
```go
type stubRepo struct{ users map[string]User }
func (r stubRepo) ByEmail(email string) (User, error) { ... }

svc := New(stubRepo{users: map[string]User{...}})
```

### Benchmarks
```go
func BenchmarkSum(b *testing.B) {
    for i := 0; i < b.N; i++ { _ = Sum(123, 456) }
}
```

Run: `go test -bench=. -benchmem ./internal/mathx`

## Coverage Target

≥ 70% coverage in `mathx`, `stringsx`, `service` packages.