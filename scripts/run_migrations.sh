#!/usr/bin/env bash
# Runs db_migrate.sh from the folder its default paths expect.
set -euo pipefail
cd "$(dirname "$0")/../backend"
exec bash ../scripts/db_migrate.sh
