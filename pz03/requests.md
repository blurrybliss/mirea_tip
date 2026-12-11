# Test Requests for PZ3

## Health check
```bash
curl -i http://localhost:8080/health
```

## Create task
```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Купить молоко"}'
```

## List tasks
```bash
curl -i http://localhost:8080/tasks
```

## List tasks with filter
```bash
curl -i "http://localhost:8080/tasks?q=молоко"
```

## Get task by ID
```bash
curl -i http://localhost:8080/tasks/1
```

## Error cases
```bash
# POST without title -> 400
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{}'

# GET invalid ID -> 400
curl -i http://localhost:8080/tasks/abc

# GET non-existent ID -> 404
curl -i http://localhost:8080/tasks/9999
```
