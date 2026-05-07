#!/usr/bin/env bash
set -e

DB_URL=${DB_URL:-"postgres://postgres:password@localhost:5432/exchange?sslmode=disable"}
MIGRATIONS_DIR="./migrations"

show_help() {
  echo "Usage: ./migrate.sh [up|down|goto|version|create]"
  echo ""
  echo "Commands:"
  echo "  up             Apply all up migrations"
  echo "  down [N]       Apply down migrations (N defaults to 1)"
  echo "  goto [V]       Migrate to specific version V"
  echo "  version        Show current migration version"
  echo "  create [name]  Create a new migration file"
}

if [ -z "$1" ]; then
  show_help
  exit 1
fi

case "$1" in
  up)
    echo "Running migrate up..."
    migrate -path "$MIGRATIONS_DIR" -database "$DB_URL" up
    ;;
  down)
    N=${2:-1}
    echo "Running migrate down $N..."
    migrate -path "$MIGRATIONS_DIR" -database "$DB_URL" down "$N"
    ;;
  goto)
    if [ -z "$2" ]; then echo "Version required"; exit 1; fi
    echo "Running migrate goto $2..."
    migrate -path "$MIGRATIONS_DIR" -database "$DB_URL" goto "$2"
    ;;
  version)
    migrate -path "$MIGRATIONS_DIR" -database "$DB_URL" version
    ;;
  create)
    if [ -z "$2" ]; then echo "Name required"; exit 1; fi
    migrate create -ext sql -dir "$MIGRATIONS_DIR" -seq "$2"
    echo "Created migration $2"
    ;;
  *)
    show_help
    exit 1
    ;;
esac
