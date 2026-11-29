#!/bin/sh
# R49c: clones the committed state into a temporary directory and follows the
# documented steps there: `docker compose up` without a .env file, the smoke
# checks, a restart that must not reload the seed (R42d) and `make test`.
# Uncommitted changes are deliberately left out, so a missing go.sum, lockfile
# or doc file is caught.
# `up -d --wait` stands in for the README's foreground `docker compose up`, so
# the script can go on; the services and their start order are the same.
# Needs docker, git, make and curl. Uses its own compose project and port.
set -eu

repo=$(git rev-parse --show-toplevel)
work=$(mktemp -d)
project=scc-clean
port=${CLEAN_WEB_PORT:-8099}

cleanup() {
	if [ -d "$work/repo" ]; then
		(cd "$work/repo" && WEB_PORT=$port docker compose -p "$project" down -v --remove-orphans >/dev/null 2>&1) || true
	fi
	rm -rf "$work"
}
trap cleanup EXIT INT TERM

git clone --quiet "file://$repo" "$work/repo"
cd "$work/repo"

echo "== docker compose up (no .env)"
WEB_PORT=$port docker compose -p "$project" up -d --build --wait --wait-timeout 300 \
	postgres mock-llm mock-provider api worker web

echo "== smoke"
WEB_PORT=$port COMPOSE_PROJECT_NAME=$project sh scripts/smoke.sh

echo "== restart: the second up must not reload the seed (R42d)"
counts() {
	docker compose -p "$project" exec -T postgres psql -U scc_migrator -d scc -Atc \
		"SELECT (SELECT count(*) FROM users) || ' users, ' || (SELECT count(*) FROM user_events) || ' events'"
}
before=$(counts)
WEB_PORT=$port docker compose -p "$project" down
WEB_PORT=$port docker compose -p "$project" up -d --wait --wait-timeout 300 \
	postgres mock-llm mock-provider api worker web
after=$(counts)
echo "before: $before; after: $after"
if [ "$before" != "$after" ]; then
	echo "the second up changed the seed data"
	exit 1
fi
if ! docker compose -p "$project" logs --no-log-prefix migrate-seed | grep -q '"seed_loaded":false'; then
	echo "the second up loaded the seed again"
	exit 1
fi

echo "== make test"
make test TEST_PROJECT=scc-clean-test

echo "clean clone check passed"
