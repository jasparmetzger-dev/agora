# Development

See the [README](../README.md) for first-time setup. Known issues are in [TODO.md](../TODO.md).

## Environment variables

Compose reads these from `.env` in the repo root. Do not commit it.

| Variable | Used by | Value |
| --- | --- | --- |
| `DATABASE_URL` | go-api | `postgresql://postgres:<password>@postgres:5432/agora?sslmode=disable` |
| `SECRET_STRING` | go-api | Signs the JWTs. At least 32 random characters, or the server refuses to start |
| `BACKEND_PORT` | go-api | `:8080`, with the colon |
| `POSTGRES_PASSWORD` | postgres | Same password as in `DATABASE_URL` |
| `POSTGRES_USER` | postgres | `postgres`, which the health check expects |
| `POSTGRES_DB` | postgres | `agora`, which the health check expects |

The Postgres variables only take effect when the `postgres_data` volume is first created.

## Tests

```sh
./scripts/test.sh            # everything
./scripts/test.sh backend    # or: frontend, ranker, scripts
```

The suites run at the same time, in Docker, so Go and Node are not needed locally.

- **Backend**: unit tests plus integration tests against a throwaway Postgres. With plain `go test ./...`, the integration tests are skipped unless `TEST_DATABASE_URL` is set.
- **Frontend**: vitest.
- **Ranker**: pytest.
- **Scripts**: `db_migrate.sh` against fake `migrate` and `sqlc` commands. Runs without Docker.

The scripts in `scripts/curl_tests/` are manual checks against a running API. They need `curl` and `jq`.

## Changing the database

1. Add the next numbered pair to `backend/cmd/database/migrations/`, such as `003_add_likes.up.sql` and `003_add_likes.down.sql`.
2. Apply it from the repo root, with `DATABASE_URL` pointing at `localhost`:

   ```sh
   docker run --rm --network host -v "$PWD/backend/cmd/database/migrations:/m" \
     migrate/migrate -path=/m -database "$DATABASE_URL" up
   ```

3. Edit the SQL in `backend/cmd/database/queries/` if needed, then regenerate the Go code:

   ```sh
   docker run --rm -u "$(id -u):$(id -g)" -v "$PWD/backend:/src" -w /src sqlc/sqlc:1.30.0 generate
   ```

## Rebuilding one service

```sh
docker compose up --build -d go-api     # or: frontend, python-algo
docker compose logs -f go-api
```
