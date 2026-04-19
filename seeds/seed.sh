#!/usr/bin/env bash
# -----------------------------------------------------------------------------
# Medlink development seed runner.
#
# Applies ./seeds/dev_seed.sql to the Postgres database defined in ../.env.
# Prefers a local `psql` binary; falls back to `docker compose exec postgres psql`
# when `psql` is not installed. Safe to re-run (seed TRUNCATEs + reloads).
#
# Usage (from medlink-api/):
#   ./seeds/seed.sh                 # run ./seeds/dev_seed.sql
#   ./seeds/seed.sh other_file.sql  # run a different .sql file
# -----------------------------------------------------------------------------
set -euo pipefail

# Resolve directories relative to this script so it works from any cwd.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
SEED_FILE="${1:-$SCRIPT_DIR/dev_seed.sql}"

if [[ ! -f "$SEED_FILE" ]]; then
  echo "error: seed file not found: $SEED_FILE" >&2
  exit 1
fi

ENV_FILE="$REPO_DIR/.env"
if [[ ! -f "$ENV_FILE" ]]; then
  echo "error: $ENV_FILE not found. Copy .env.example to .env first." >&2
  exit 1
fi

# Load required variables from .env without exporting the whole file.
# shellcheck disable=SC2046
export $(grep -Ev '^\s*(#|$)' "$ENV_FILE" | xargs)

: "${PG_USER:?PG_USER missing from .env}"
: "${PG_PASS:?PG_PASS missing from .env}"
: "${PG_DB:?PG_DB missing from .env}"
: "${PG_HOST:=localhost}"
: "${PG_PORT:=5432}"

echo "▶ Seeding database '$PG_DB' on $PG_HOST:$PG_PORT with $(basename "$SEED_FILE")"

if command -v psql >/dev/null 2>&1; then
  echo "  using host psql"
  PGPASSWORD="$PG_PASS" psql \
    -h "$PG_HOST" \
    -p "$PG_PORT" \
    -U "$PG_USER" \
    -d "$PG_DB" \
    -v ON_ERROR_STOP=1 \
    -f "$SEED_FILE"
elif command -v docker >/dev/null 2>&1; then
  echo "  host psql not found; falling back to docker compose exec"
  (cd "$REPO_DIR" && docker compose exec -T \
    -e PGPASSWORD="$PG_PASS" \
    postgres \
    psql -U "$PG_USER" -d "$PG_DB" -v ON_ERROR_STOP=1) < "$SEED_FILE"
else
  echo "error: neither psql nor docker is installed. Install one and retry." >&2
  exit 1
fi

echo "✔ Seed complete"
