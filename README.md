# Task API

Функционал:
- CRUD для задач: `POST /tasks`, `GET /tasks`, `GET /tasks/{id}`, `PUT /tasks/{id}`, `PATCH /tasks/{id}`, `DELETE /tasks/{id}`
- Фильтрация по статусу: `status=todo|in_progress|done`
- Пагинация: `limit`, `offset`
- Сортировка: `sort_by=id|created_at|updated_at`, `order=asc|desc`
- Асинхронные JSON‑логи в stdout
- Метрики: `/metrics` (Prometheus‑совместимый text exposition)
- Healthcheck: `/healthz`
- Graceful shutdown
- Только стандартные библиотеки

## Сборка и запуск

```bash
go run ./cmd/taskapi
# или
go build ./cmd/taskapi && ./taskapi
Сервис слушает :8080.
# Создать задачу (POST /tasks)
curl -s -X POST localhost:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Write tests","status":"in_progress"}' | jq .

# Получить все задачи (GET /tasks)
curl -s localhost:8080/tasks | jq .

# Получить задачу по ID (GET /tasks/{id})
curl -s localhost:8080/tasks/1 | jq .

# Обновить задачу полностью (PUT /tasks/{id})
curl -s -X PUT localhost:8080/tasks/1 \
  -H 'Content-Type: application/json' \
  -d '{"title":"Write more tests","status":"done"}' | jq .

# Частично обновить задачу (PATCH /tasks/{id})
curl -s -X PATCH localhost:8080/tasks/1 \
  -H 'Content-Type: application/json' \
  -d '{"status":"todo"}' | jq .

# Удалить задачу (DELETE /tasks/{id})
curl -s -X DELETE localhost:8080/tasks/1 | jq .

# Получить задачи с фильтрацией по статусу, пагинацией и сортировкой
curl -s 'localhost:8080/tasks?status=todo&sort_by=updated_at&order=desc&limit=10&offset=0' | jq .

# Получить список с пагинацией и сортировкой
curl -s 'localhost:8080/tasks?status=todo&sort_by=updated_at&order=desc&limit=10&offset=0' | jq .

# Метрики
curl -s localhost:8080/metrics

#Тесты
go test ./...
