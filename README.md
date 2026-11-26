# Subscription Service (Go)

REST service for storing users' online subscriptions and calculating how much they cost over a period.

## Stack

- Go, Gin
- PostgreSQL 15, `pgx` connection pool
- golang-migrate (runs as a separate container before the app starts)
- Swagger / OpenAPI docs generated with swaggo
- Docker, Docker Compose

## API

| Method | Path | Description |
|---|---|---|
| POST | `/subscriptions/` | Create a subscription |
| GET | `/subscriptions/{id}` | Get one subscription |
| PUT | `/subscriptions/{id}` | Update a subscription |
| DELETE | `/subscriptions/{id}` | Delete a subscription |
| GET | `/subscriptions/` | List subscriptions |
| GET | `/subscriptions/total?from=MM-YYYY&to=MM-YYYY` | Total cost for a period, optionally filtered by `user_id` and `service_name` |
| GET | `/ping` | Liveness check |
| GET | `/swagger/index.html` | Swagger UI |

## Project layout

```
sub_service/
├── cmd/app/main.go            # config, DB pool, router
├── internal/subscription/     # model, DTOs, repository, handlers
├── internal/middleware/       # request logging
├── pkg/db/                    # PostgreSQL connection
├── migrations/                # SQL up/down migrations
└── docs/                      # generated Swagger files
```

## Run

```sh
cd sub_service
cp .env.example .env      # set your own password
docker compose up --build
```

Compose starts PostgreSQL, waits for its health check, applies the migrations and then starts the API on port 8080.
