#!/usr/bin/env bash
# Runs db_migrate.sh against fake migrate and sqlc commands that record their arguments.
set -uo pipefail
script="$(cd "$(dirname "$0")/.." && pwd)/db_migrate.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/bin" "$tmp/migrations"
touch "$tmp/sqlc.yaml"

cat > "$tmp/bin/migrate" <<'STUB'
#!/usr/bin/env bash
echo "migrate $*" >> "$CALLS"
exit "${MIGRATE_EXIT:-0}"
STUB
cat > "$tmp/bin/sqlc" <<'STUB'
#!/usr/bin/env bash
echo "sqlc $*" >> "$CALLS"
STUB
chmod +x "$tmp"/bin/*

run() {
  : > "$tmp/calls"
  env -u DATABASE_URL PATH="$tmp/bin:$PATH" CALLS="$tmp/calls" \
    MIGRATIONS_DIR="$tmp/migrations" SQLC_CONFIG="$tmp/sqlc.yaml" "$@" bash "$script" >/dev/null 2>&1
}

failures=0
check() {
  if eval "$2"; then echo "ok   $1"; else echo "FAIL $1"; failures=$((failures + 1)); fi
}

run DATABASE_URL=postgres://test MIGRATE_EXIT=1; code=$?
check "a failed migration exits with an error" '[[ $code -ne 0 ]]'
check "a failed migration never drops the database" '! grep -q " drop" "$tmp/calls"'
check "a failed migration skips code generation" '! grep -q "^sqlc" "$tmp/calls"'

run DATABASE_URL=postgres://test; code=$?
check "a successful migration generates code" '[[ $code -eq 0 ]] && grep -q "^sqlc generate" "$tmp/calls"'

run; code=$?
check "without DATABASE_URL nothing is run" '[[ $code -ne 0 && ! -s "$tmp/calls" ]]'

exit $((failures > 0))
