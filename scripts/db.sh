#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd -- "$SCRIPT_DIR/.." && pwd)"

POSTGRES_ENV_FILE="$ROOT_DIR/deploy/postgres/.env"

url_encode() {
  local value="$1"
  local encoded=""
  local character
  local idx

  local LC_ALL=C
  for ((idx = 0; idx < ${#value}; idx++)); do
    character="${value:idx:1}"
    case "$character" in
      [a-zA-Z0-9.~_-])
        encoded+="$character"
        ;;
      *)
        printf -v character '%%%02X' "'$character"
        encoded+="$character"
        ;;
    esac
  done

  printf '%s' "$encoded"
}

usage() {
  echo "Usage: $0 <plan|apply> <database>" >&2
  exit 1
}

if [[ $# -ne 2 ]]; then
  usage
fi

mode="$1"
name="$2"

if [[ ! -f "$POSTGRES_ENV_FILE" ]]; then
  echo "Missing Postgres local environment file: $POSTGRES_ENV_FILE" >&2
  exit 1
fi

# shellcheck disable=SC1090
source "$POSTGRES_ENV_FILE"

encoded_password="$(url_encode "$POSTGRES_PASSWORD")"

db_url="postgres://${POSTGRES_USER}:${encoded_password}@postgres:5432/${name}?sslmode=disable"
dev_url="postgres://${POSTGRES_USER}:${encoded_password}@postgres:5432/dev?sslmode=disable"
schema_url="file:///db/${name}/schema/schema.sql"
db_dir="$ROOT_DIR/db/$name/schema"

run_atlas() {
  "$SCRIPT_DIR/infra.sh" --profile dbmigrate run --rm dbmigrator "$@"
}

diff_schema() {
  run_atlas schema diff \
    --from "$db_url" \
    --to "$schema_url" \
    --dev-url "$dev_url" \
    --schema public \
    --format '{{ sql . }}'
}

case "$mode" in
  plan)
    diff_schema
    ;;
  apply)
    plan_file="$(mktemp)"
    trap 'rm -f "$plan_file"' EXIT
    diff_schema 2>/dev/null > "$plan_file"
    cat "$plan_file" \
      "$db_dir/functions.sql" \
      "$db_dir/grants.sql" \
      "$db_dir/triggers.sql" |
      "$SCRIPT_DIR/infra.sh" exec -T postgres \
        psql -U "$POSTGRES_USER" -d "$name" -v ON_ERROR_STOP=1 -1
    ;;
  *)
    usage
    ;;
esac
