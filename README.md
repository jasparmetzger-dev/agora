# Agora

An MVP of a secure and unaddictive social media app, with a focus on infrastructure: an HTTP API in Go with _gin_, and a small web client on top. People post short videos; the feed is chronological, nothing autoplays, and the feed ends.

## Parts

| Path | What it is |
| --- | --- |
| `backend/` | Go API (Gin, pgx, sqlc) |
| `frontend/` | Web client (Vite, TypeScript), served by nginx |
| `ranker/` | FastAPI service; only health endpoints so far |
| `scripts/` | Test, migration and curl scripts |

## Quick start

You need Docker with Compose.

1. Create `.env` in the repo root:

   ```sh
   POSTGRES_USER=postgres
   POSTGRES_PASSWORD=<password>
   POSTGRES_DB=agora
   DATABASE_URL=postgresql://postgres:<password>@postgres:5432/agora?sslmode=disable
   SECRET_STRING=<long random string, e.g. from: openssl rand -hex 32>
   BACKEND_PORT=:8080
   ```

2. Start the stack:

   ```sh
   docker compose up --build -d
   ```

3. Apply the migrations. Compose does not do this. From the host, the database is on `localhost`, not `postgres`:

   ```sh
   DATABASE_URL='postgresql://postgres:<password>@localhost:5432/agora?sslmode=disable'
   docker run --rm --network host -v "$PWD/backend/cmd/database/migrations:/m" \
     migrate/migrate -path=/m -database "$DATABASE_URL" up
   ```

4. Open http://localhost:3000. The API is on http://localhost:8080.

Run the tests with `./scripts/test.sh`.

## More

- [Architecture](docs/architecture.md)
- [API reference](docs/api.md)
- [Development](docs/development.md)
- [Known issues and to-do list](TODO.md)
