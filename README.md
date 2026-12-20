# URL Shortener

This repository contains a simple, but fully‑featured URL shortening service written in Go.
The project demonstrates how to build a micro‑service with a clean architecture, dependency injection, and multiple storage back‑ends while keeping the public API stable.

## Features

* **Shortening** – Create a short ID for a long URL. The ID is deterministic and collision‑resistant thanks to a SHA‑3 based MAC. The resulting identifier is 9 bytes (72 bits) encoded using `base64.RawURLEncoding`, so it contains only URL‑safe characters.
* **Retrieval** – Resolve a short ID back to the original URL. If the ID has been marked as deleted the service returns `410 Gone`.
* **History** – Each authenticated user has a history of all short URLs they have created.
* **Batch creation** – Send an array of URLs and get back an array of short URLs.
* **Deletion** – Mark a list of short URLs as deleted. Deleted URLs are ignored by the lookup and cannot be reused.
* **Health check** – `/ping` endpoint that pings the database when using the PostgreSQL backend.
* **Authentication** – A simple session cookie (`auth`) is created on first visit. The cookie contains a user ID and an HMAC‑SHA256 signature. All endpoints that modify or read data expect this cookie and return a new one if it is missing or invalid.
* **Storage** – Three back‑ends are available:
  * **In‑memory** – Pure Go data structures. Useful for tests and quick demos.
  * **File** – Persists URLs in a text file. Each line contains `uid\tshortURL\tlongURL\tstate`.
  * **PostgreSQL** – Uses the `pgx` driver (via the standard `database/sql` wrapper) and creates three tables: `users`, `urls`, and `url_to_user`.

## Project layout

```
cmd/shortener
    └─ main.go          – Application entry point, parses flags and starts the HTTP server.
config/config.go
    └─ Load()           – Loads configuration from command line flags or environment variables.
internal/
    ├─ adapter/
    │   ├─ macer/       – MAC implementations (SHA3) used to generate short IDs.
    │   ├─ storage/     – Storage interface and concrete adapters.
    │   │   ├─ mem/      – In‑memory implementation.
    │   │   ├─ file/     – File‑based implementation.
    │   │   └─ database/– PostgreSQL implementation.
    │   └─ macer/sha3/ – Concrete SHA3 MAC.
    ├─ entity/        – Domain entities and validation helpers.
    │   ├─ id.go
    │   ├─ uid.go
    │   └─ history.go
    ├─ interface/
    │   ├─ api/       – Public API abstractions.
    │   ├─ http/      – Router, middlewares and health endpoints.
    │   │   └─ middleware/
    │   │        ├─ auth/      – Cookie based session handling.
    │   │        └─ compress/   – Optional gzip compression.
    ├─ security/      – Cookie generation and validation.
    └─ usecase/      – Application logic that orchestrates the adapters.
```

## Building and running

The project requires Go 1.26.

```bash
# Install dependencies
go mod tidy

# Build the binary
go build -o url-shortener ./cmd/shortener

# Run with default in‑memory storage
./url-shortener -b http://localhost:8080/
```

### Docker

The project can also be run in a container. A `Dockerfile` is provided that builds a minimal
image with the binary. A `docker‑compose.yml` file is included to start the URL shortener together
with a PostgreSQL database.

#### Build the image

```bash
docker build -t url-shortener:latest .
```

#### Run the service (in‑memory storage)

```bash
docker run --rm -p 8080:8080 url-shortener:latest -b http://localhost:8080/
```

#### Run the full stack with PostgreSQL using Docker Compose

```bash
docker compose up -d
```

The compose file will start a `postgres` container and the `shortener` service will be
configured to use it via the following environment variables:

| Variable | Value |
|---|---|
| `SERVER_ADDRESS` | `0.0.0.0:8080` |
| `BASE_URL` | `http://localhost:8080/` |
| `DATABASE_DSN` | `postgres://urlshortener:urlshortener@db:5432/urlshorten?sslmode=disable` |
| `SECRET_KEY` | (any random string; defaults to a 32‑byte hex value in the example) |

Once the containers are up, you can access the API at `http://localhost:8080`.

### Command line flags

| Flag | Description | Default |
|------|-------------|---------|
| `-a` | Host and port to bind. | `[::]:8080` |
| `-b` | Base URL for the service (used to build full short URLs). | `http://localhost:8080/` |
| `-f` | Path to a file used as storage backend. | `""` (disabled) |
| `-d` | PostgreSQL DSN. | `""` (disabled) |

Environment variables can override the flags:

* `SERVER_ADDRESS` – value for `-a`.
* `BASE_URL` – value for `-b`.
* `FILE_STORAGE_PATH` – value for `-f`.
* `DATABASE_DSN` – value for `-d`.

When `-d` (or `DATABASE_DSN`) is provided the service will use the PostgreSQL adapter; otherwise, if `-f` (or `FILE_STORAGE_PATH`) is set it will use the file adapter. If neither is set, the default in‑memory adapter is used.

### Health check

When the database is used, the `/ping` endpoint returns `200 OK` if the database connection is alive. For the other adapters it is omitted.

## API endpoints

All endpoints expect a cookie named `auth` (created automatically). If the cookie is missing or invalid, a new one is set.

| Method | Path | Description | Body | Response |
|--------|------|-------------|------|----------|
| POST | `/` | Create short URL. Accepts plain text body containing the long URL. | `text/plain` | `201 Created` with short URL in the body (plain text). |
| GET | `/{id}` | Resolve short URL. | N/A | `302 TemporaryRedirect` to the original URL. |
| POST | `/api/shorten` | JSON body: `{ "url": "http://example.com" }`. | `application/json` | `201 Created` with `{ "result": "<full short URL>" }`. |
| GET | `/api/user/urls` | Get history of all short URLs for the authenticated user. | N/A | `200 OK` with JSON array of `{ "short_url": "<id>", "original_url": "<long>" }`. |
| POST | `/api/shorten/batch` | JSON array of `{ "correlation_id": "<id>", "original_url": "<url>" }`. | `application/json` | `201 Created` with array of `{ "correlation_id": "<id>", "short_url": "<full>" }`. |
| DELETE | `/api/user/urls` | JSON array of short URLs to delete. | `application/json` | `202 Accepted`. |

### Example using `curl`

```bash
# Shorten a URL
curl -X POST -H "Content-Type: application/json" \
     -d '{"url":"https://golang.org"}' \
     http://localhost:8080/api/shorten -c cookie.txt -b cookie.txt

# Get history
curl http://localhost:8080/api/user/urls -b cookie.txt
```

## Testing

Run all tests with:

```bash
go test ./...
```

The test suite covers the adapters, the use‑case layer, and the HTTP handlers.

## License

```
MIT
```
