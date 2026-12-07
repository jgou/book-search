# Book Search

Book Search is a full-stack app that lets you search books by author using the Open Library API.

- Backend: two Go HTTP services
  - `backend/searcher`: searches books by author via Open Library
  - `backend/collector`: CRUD API for a personal book collection (PostgreSQL)
- Frontend: Angular app served by Nginx
- Orchestration: Docker Compose

## Prerequisites

- Docker Desktop (or Docker Engine + Docker Compose plugin)

Verify installation:

```bash
docker --version
docker compose version
```

## Start frontend and backend with Docker Compose

From the repository root:

```bash
docker compose up --build
```

This command will:

1. Start the postgres container and initialize the collector database schema
2. Build the searcher image from `backend/searcher/Dockerfile`
3. Build the collector image from `backend/collector/Dockerfile`
4. Build the frontend image from `frontend/Dockerfile`
5. Start the searcher, collector and frontend containers, and run the collector tests (`collector-test`)

Collector data is stored in the `postgres-data` Docker volume, so it persists across restarts.

## URLs

- Frontend UI: http://localhost:3000
- Searcher API (direct): http://localhost:8080
- Searcher health: http://localhost:8080/health
- Collector API (direct): http://localhost:8000

The frontend calls `/api/*`, and Nginx proxies those requests to the searcher container. The target is set by the `BACKEND_URL` environment variable (`http://searcher:8080` in `docker-compose.yml`). The collector is not proxied by Nginx.

## Stop the stack

```bash
docker compose down
```

To stop and also remove images built by compose:

```bash
docker compose down --rmi local
```

## Useful commands

Show running services:

```bash
docker compose ps
```

View logs:

```bash
docker compose logs -f
```

Rebuild after code changes:

```bash
docker compose up --build
```

## API quick reference

### Searcher (port 8080)

| Method | Path | Query params | Description |
|--------|------|-------------|-------------|
| GET | `/api/books` | `author` (required), `limit` (default 20, max 100) | Search books by author |
| GET | `/health` | none | Health check |

Example:

```text
GET http://localhost:8080/api/books?author=tolkien&limit=10
```

### Collector (port 8000)

| Method | Path | Body | Description |
|--------|------|------|-------------|
| GET | `/books` | none | List all books |
| POST | `/books` | Book JSON | Create a book (201) |
| GET | `/books/{id}` | none | Get a book by ID (404 if missing) |
| PUT | `/books/{id}` | Book JSON | Update a book |
| DELETE | `/books/{id}` | none | Delete a book (204, 404 if missing) |

Book JSON fields: `title`, `authors` (array), `first_publish_year`, `cover_url`, `isbn`.

Example:

```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"title": "Go Programming", "authors": ["John Doe"]}' \
  http://localhost:8000/books
```

## Running tests

Collector integration tests run as the `collector-test` compose service:

```bash
docker compose run --rm collector-test
```

## Troubleshooting

- Port already in use:
  - If `3000`, `5432`, `8000` or `8080` is occupied, stop the conflicting process/container and retry.
- Frontend loads but API fails:
  - Confirm the searcher is healthy at `http://localhost:8080/health`.
  - Check logs with `docker compose logs -f searcher frontend`.
- Build issues:
  - Retry with a clean build: `docker compose build --no-cache` then `docker compose up`.
