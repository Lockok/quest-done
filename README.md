# Task Service

Go HTTP API for task tracking.

## Requirements

- Go `1.23+`
- Docker and Docker Compose

## Run With Docker Compose

```bash
docker compose up --build
```

The service will be available at:

```text
http://localhost:8080
```

If Postgres was already initialized with an old schema, recreate the volume:

```bash
docker compose down -v
docker compose up --build
```

The SQL files in `migrations/` are mounted into `docker-entrypoint-initdb.d`, so they run when the Postgres data volume is first initialized.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Base prefix:

```text
/api/v1
```

Task endpoints:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

Scheduling is part of the task itself. There are no separate schedule endpoints, services, repositories, or schedule IDs.

`GET /api/v1/tasks` also supports an optional `active_at` query parameter:

```text
GET /api/v1/tasks?active_at=2026-04-14
```

When `active_at` is present, the service returns only tasks whose embedded schedule is active on that date. Unscheduled tasks are not included in this filtered response.

## Schedule Model

`tasks.schedule` is nullable JSONB. Existing tasks without `schedule` remain valid.

Supported schedule shapes:

```json
{
  "type": "daily",
  "every_n_days": 2
}
```

```json
{
  "type": "monthly",
  "days_of_month": [1, 15, 30]
}
```

```json
{
  "type": "dates",
  "dates": ["2026-04-14", "2026-04-20"]
}
```

```json
{
  "type": "even_odd",
  "even_odd": "even"
}
```

Validation rules:

- `daily`: `every_n_days` is required and must be positive.
- `monthly`: `days_of_month` is required and each day must be from `1` to `30`.
- `dates`: `dates` is required and uses `YYYY-MM-DD`.
- `even_odd`: `even_odd` must be `even` or `odd`.

## Scheduler

The background scheduler reads tasks through the task usecase and evaluates `Task.Schedule` with `IsTaskActiveOnDate`. It logs scheduled tasks that are active for the current date.

It does not create task rows and does not use a separate scheduling table.

The interval is configured with:

```yaml
SCHEDULER_INTERVAL: 1h
```

## Example

Create a scheduled task:

```json
{
  "title": "Water plants",
  "description": "Kitchen and balcony",
  "status": "new",
  "schedule": {
    "type": "daily",
    "every_n_days": 2
  }
}
```

Create a normal unscheduled task:

```json
{
  "title": "Buy milk",
  "description": "2 liters",
  "status": "new"
}
```
