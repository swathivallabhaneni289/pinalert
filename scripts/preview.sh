#!/bin/sh
# Local preview with made up people, added 2026-12-09 (owner: made up accounts
# that already posted reports, ready to show, then "yes make the one command").
#
#   make preview        (or: sh scripts/preview.sh)
#
# It builds the server, migrate and seedprofiles commands into a temporary
# folder, makes the local database p9_preview again from nothing, applies the
# schema, fills it with the made up people of cmd/seedprofiles and their reports
# around Benz Circle, Vijayawada, and starts the server on this machine. Run it
# just before showing the app: the seeded live reports end 3 to 5 hours later.
#
# Every account is made up (<username>@example.com), and the database is local
# and made again on every run. The server starts with env -i, so no setting from
# your shell reaches it (no real database, key or address). With ENV=development
# and no RESEND_API_KEY it prints sign in codes in this window instead of sending
# email.
#
# Nearby opens at the browser's own position when the browser shares it, and at the
# signed in person's home area (Benz Circle) when it does not, so the printed
# lines say to choose Don't Allow.
#
# Needs Go and a local Postgres. PREVIEW_PORT changes the port (default 8788).
# Ctrl+C stops the server and removes the temporary folder.
set -eu

cd "$(dirname "$0")/.."

DB=p9_preview
PORT=${PREVIEW_PORT:-8788}
DBURL="postgres://localhost:5432/$DB?sslmode=disable"

if command -v lsof >/dev/null 2>&1 && lsof -ti "tcp:$PORT" -sTCP:LISTEN >/dev/null 2>&1; then
	echo "Port $PORT is busy. Stop what is using it, or pick another: PREVIEW_PORT=8789 make preview" >&2
	exit 1
fi
if ! psql -d postgres -Atqc 'select 1' >/dev/null 2>&1; then
	echo "Postgres is not running on this machine. Start it, then run this again." >&2
	exit 1
fi

BIN=$(mktemp -d "${TMPDIR:-/tmp}/pinalert-preview.XXXXXX")
trap 'rm -rf "$BIN"' EXIT
trap 'exit 130' INT TERM HUP

echo "Building..."
go build -o "$BIN/server" ./cmd/server
go build -o "$BIN/migrate" ./cmd/migrate
go build -o "$BIN/seedprofiles" ./cmd/seedprofiles

echo "Making the database $DB again..."
dropdb --if-exists --force "$DB" 2>/dev/null || dropdb --if-exists "$DB"
createdb "$DB"
if ! env -i PATH="$PATH" HOME="$HOME" DATABASE_URL="$DBURL" "$BIN/migrate" >"$BIN/migrate.log" 2>&1; then
	cat "$BIN/migrate.log" >&2
	exit 1
fi
env -i PATH="$PATH" HOME="$HOME" "$BIN/seedprofiles" -db "$DBURL"

echo
echo "Open http://127.0.0.1:$PORT and sign in as swathi.v@example.com with the shared password above."
echo "The reports are around Benz Circle, Vijayawada. If the browser asks for your location, choose"
echo "Don't Allow, so the map opens there. A new account can use any made up address; its sign in"
echo "code prints here. Ctrl+C stops the preview."
echo
env -i PATH="$PATH" HOME="$HOME" ENV=development PORT="$PORT" \
	BASE_URL="http://127.0.0.1:$PORT" DATABASE_URL="$DBURL" "$BIN/server"
