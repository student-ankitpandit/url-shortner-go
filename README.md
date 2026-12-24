# URL Shortener (Go)

A backend URL shortener built with Go, Gin, MongoDB, Redis, and Apache Kafka.

## Features

- **User authentication**: Signup, login, and logout using bcrypt password hashing and JWTs stored in `HttpOnly` cookies (`access_token` and `refresh_token`), validated against the active session stored in MongoDB.
- **Deterministic Base62 short codes**: Generates collision-free short codes (zero-padded to at least 6 characters) from an atomic MongoDB counter sequence.
- **Fast redirects with caching**: Caches resolved URLs in Redis (`url:<shortcode>`, 1-hour TTL) and uses `golang.org/x/sync/singleflight` to prevent thundering-herd DB lookups on cache misses.
- **Rate limiting**: Limits `POST /shorten-url` to **10 requests per minute per user** using an atomic Redis Lua script (`INCR` + `EXPIRE`).
- **Click tracking & Kafka events**: Records clicks in MongoDB (`clicks`), increments `click_count` on the URL document, and publishes click events to the `url-clicked` Kafka topic. Analytics failures are logged without blocking the `302` redirect.
- **Request tracing**: Attaches and logs an `X-Request-ID` header and request duration on every request.
- **Graceful shutdown**: Drains the HTTP server first, then closes the Kafka producer, Kafka consumer, Redis client, and MongoDB client.

## Tech Stack

- **Language / Framework**: Go 1.26, Gin
- **Database**: MongoDB (`go.mongodb.org/mongo-driver/v2`)
- **Cache & Rate Limiting**: Redis (`go-redis/v9`)
- **Messaging**: Apache Kafka (`segmentio/kafka-go`)
- **Auth**: JWT (`golang-jwt/jwt/v5`), `bcrypt` (`golang.org/x/crypto`)
- **Containerization**: Docker & Docker Compose

## Project Structure

```text
cmd/
  api/
    main.go              # Entrypoint, wiring, and graceful shutdown
internal/
  config/                # Environment variable loading
  db/                    # MongoDB connection, collection helper, and indexes
  handlers/              # HTTP handlers and tests (users, URLs, redirects)
  kafka/                 # Click event producer and consumer
  middleware/            # Auth, Redis Lua rate limiter, and Request-ID logging
  model/                 # MongoDB/JSON models and request structs
  redis/                 # Redis client initialization
  routes/                # Gin route registration
  utils/                 # JWT generation, validation, and token DB helpers
Dockerfile
docker-compose.yml
.env.example
```

## Environment Variables

Copy `.env.example` to `.env` and fill in the values:

```env
DATABASE_URL=mongodb://localhost:27017/
DATABASE_NAME=URL-Shortener
REDIS_URL=localhost:6379
KAFKA_ADDR=localhost:9094
PORT=8000
ENV=development
SECRET_ACCESS_KEY=replace-with-a-strong-secret
SECRET_REFRESH_KEY=replace-with-another-strong-secret
```

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `DATABASE_URL` | Yes | — | MongoDB connection URI |
| `DATABASE_NAME` | Yes | — | MongoDB database name |
| `REDIS_URL` | Yes | — | Redis host and port (`host:port`) |
| `KAFKA_ADDR` | No | `localhost:9092` | Kafka broker address (`host:port`) |
| `PORT` | No | `8000` | HTTP server port (`8001` in Docker Compose) |
| `ENV` | No | `development` | Sets `Secure` flag on auth cookies when `production` (or when TLS is used) |
| `SECRET_ACCESS_KEY` | Yes | — | HMAC-SHA256 secret for access tokens |
| `SECRET_REFRESH_KEY` | Yes | — | HMAC-SHA256 secret for refresh tokens |

## Getting Started

### Option 1: Docker Compose (Recommended)

Ensure `SECRET_ACCESS_KEY` and `SECRET_REFRESH_KEY` are set in `.env` or your shell, then start the full stack (app, MongoDB, Redis, Kafka):

```bash
docker compose up --build
```

The API will be available at `http://localhost:8001`. Compose waits for MongoDB, Redis, and Kafka healthchecks to pass before starting the app.

### Option 2: Run Locally

Start MongoDB, Redis, and Kafka (or run only the dependencies with Compose):

```bash
docker compose up -d mongo redis kafka
```

Note that Kafka is exposed on `localhost:9094` from the host machine, so set `KAFKA_ADDR=localhost:9094` in `.env`, then run:

```bash
go run ./cmd/api
```

## API Endpoints

| Method | Path | Auth | Rate Limited | Description |
| --- | --- | --- | --- | --- |
| `GET` | `/` | No | No | Basic health/welcome message |
| `POST` | `/signup` | No | No | Register a new user |
| `POST` | `/login` | No | No | Log in and set `HttpOnly` JWT cookies |
| `POST` | `/logout` | Yes | No | Invalidate session tokens and clear cookies |
| `GET` | `/urls` | Yes | No | List all shortened URLs owned by the logged-in user |
| `POST` | `/shorten-url` | Yes | Yes (10/min) | Create a shortened URL |
| `GET` | `/redirect/:shortcode` | No | No | Redirect (`302 Found`) to the original URL and track the click |

### Example Usage (`curl`)

```bash
# 1. Sign up
curl -X POST http://localhost:8001/signup \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","email":"alice@example.com","password":"password123"}'

# 2. Log in (saves auth cookies to cookies.txt)
curl -c cookies.txt -X POST http://localhost:8001/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"password123"}'

# 3. Shorten a URL
curl -b cookies.txt -X POST http://localhost:8001/shorten-url \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'

# 4. List your URLs
curl -b cookies.txt http://localhost:8001/urls

# 5. Follow redirect
curl -i http://localhost:8001/redirect/000001

# 6. Log out
curl -b cookies.txt -X POST http://localhost:8001/logout
```

## Database Collections & Indexes

- **`users`**: User accounts (`password`, `access_token`, and `refresh_token` are excluded from JSON responses via `json:"-"`).
- **`urls`**: Shortened URL records keyed by `shortened_url` (unique index) and indexed by `owner_id`.
- **`counters`**: Atomic sequence counter document (`_id: "url"`) for Base62 short-code generation.
- **`clicks`**: Individual click records (`short_code`, `clicked_at`).

## Testing & Checks

```bash
# Build and static checks
go build ./...
go vet ./...

# Unit test (no external services required)
go test -v ./internal/handlers -run TestShortendUrlRejectsInvalidRequestBody

# Integration test (requires MongoDB, Redis, and .env configured)
go test -v ./internal/handlers -run TestRedirectHandler
```
