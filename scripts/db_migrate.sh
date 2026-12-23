#!/usr/bin/env bash
set -euo pipefail

# ─── Config ────────────────────────────────────────────────────────────────────
DB_URL="${DATABASE_URL:?Set DATABASE_URL, for example postgresql://postgres:<password>@localhost:5432/agora?sslmode=disable}"
MIGRATIONS_DIR="${MIGRATIONS_DIR:-./cmd/database/migrations}"
SQLC_CONFIG="${SQLC_CONFIG:-./sqlc.yaml}"

# ─── Helpers ───────────────────────────────────────────────────────────────────
log()  { echo "[INFO]  $*"; }
err()  { echo "[ERROR] $*" >&2; }
die()  { err "$*"; exit 1; }

require() {
  command -v "$1" &>/dev/null || die "'$1' not found in PATH. Please install it."
}

# ─── Dependency checks ─────────────────────────────────────────────────────────
require migrate
require sqlc

# ─── Step 1: Run migrations ────────────────────────────────────────────────────
run_migrations() {
  log "Applying migrations from '$MIGRATIONS_DIR'..."
  if ! migrate -database "$DB_URL" -path "$MIGRATIONS_DIR" up; then
    err "Migration failed. Nothing was rolled back automatically, to protect your data."
    err "Check the schema and fix the migration. If the database is marked dirty, run:"
    err "  migrate -database \"\$DATABASE_URL\" -path $MIGRATIONS_DIR force <last good version>"
    die "Then run this script again."
  fi
  log "Migration successful."
}

# ─── Step 2: Generate Go code with sqlc ───────────────────────────────────────
run_sqlc() {
  log "Running sqlc generate (config: $SQLC_CONFIG)..."
  if ! sqlc generate --file "$SQLC_CONFIG"; then
    die "sqlc generate failed. Check your SQL queries and sqlc.yaml."
  fi
  log "sqlc generate completed successfully."
}

# ─── Main ──────────────────────────────────────────────────────────────────────
main() {
  log "=== DB Migration & Code Generation ==="

  [[ -d "$MIGRATIONS_DIR" ]] || die "Migrations directory '$MIGRATIONS_DIR' does not exist."
  [[ -f "$SQLC_CONFIG" ]]    || die "sqlc config '$SQLC_CONFIG' does not exist."

  run_migrations
  run_sqlc

  log "=== Done ==="
}

main "$@"
