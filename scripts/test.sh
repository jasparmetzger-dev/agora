#!/usr/bin/env bash
# Runs the tests: ./scripts/test.sh [backend|frontend|ranker|scripts]...
# Suites run at the same time. All but "scripts" run in Docker.
set -uo pipefail
cd "$(dirname "$0")/.."

compose() { docker compose -f docker-compose.test.yml "$@"; }

[[ $# -gt 0 ]] || set -- backend frontend ranker scripts
for suite in "$@"; do
  case "$suite" in
    backend|frontend|ranker|scripts) ;;
    *) echo "Unknown suite '$suite'. Use backend, frontend, ranker or scripts." >&2; exit 2 ;;
  esac
done

logs=$(mktemp -d)
trap 'compose down >/dev/null 2>&1; rm -rf "$logs"' EXIT

run() {
  if [[ "$1" == scripts ]]; then
    bash scripts/tests/db_migrate_test.sh
  else
    compose run --rm -T "$1"
  fi
}

# Creates the shared network once; suites starting together would race for it.
[[ "$*" == scripts ]] || compose create postgres >/dev/null 2>&1

pids=()
for suite in "$@"; do
  run "$suite" >"$logs/$suite" 2>&1 </dev/null &
  pids+=($!)
done

failed=()
i=0
for suite in "$@"; do
  wait "${pids[$i]}" || failed+=("$suite")
  i=$((i + 1))
  echo "=== $suite ==="
  cat "$logs/$suite"
done

if [[ ${#failed[@]} -gt 0 ]]; then
  echo "FAILED: ${failed[*]}" >&2
  exit 1
fi
echo "All suites passed."
