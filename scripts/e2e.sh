#!/bin/sh
# Browser test (R57, D27): Playwright drives the running stack through the
# sample brief, from the new campaign page to a completed send, then the
# send-check compares that send with the mock provider's records (D24). In
# the middle of the send the api is restarted at the test's request.
#
# Usage: make e2e; make screenshots (SCREENSHOTS=1: the same flow also writes
# the README screenshots into docs/img/, desktop and phone width).
# Needs docker, curl and the stack up (make up) with the mock LLM: the exact
# numbers and the screenshots are the mock's (with a key the real model would
# answer, at a cost). The test container shares the web container's network
# and opens http://127.0.0.1:8080 as a browser would; it runs as the host
# user, so results and screenshots belong to them. Results (a trace on
# failure) go to $E2E_ARTIFACTS when set (CI uploads it), else to a temporary
# directory.
set -u

root=$(cd "$(dirname "$0")/.." && pwd)
compose="docker compose -f $root/compose.yaml"
image=scc-e2e
port="${WEB_PORT:-8088}"

web=$($compose ps -q web 2>/dev/null)
if [ -z "$web" ]; then
	echo "FAIL the stack is not running: make up" >&2
	exit 1
fi
if ! curl -fsS --max-time 10 "http://127.0.0.1:$port/api/meta" | grep -q '"provider":"mock"'; then
	echo "FAIL the stack does not run the mock LLM: the browser test and its screenshots expect the mock (remove the API key, make up)" >&2
	exit 1
fi

# An absolute path: docker would take a bare name for a named volume.
out=${E2E_ARTIFACTS:-$(mktemp -d)}
mkdir -p "$out" || exit 1
out=$(cd "$out" && pwd) || exit 1
rm -f "$out/campaign-id" "$out/restart-api" "$out/api-restarted" "$out/api-restart-failed"

docker build -q -t "$image" "$root/web/e2e" >/dev/null || exit 1

set -- docker run --rm --network "container:$web" --ipc=host --user "$(id -u):$(id -g)" \
	-e HOME=/tmp -e E2E_OUT=/out -v "$out:/out"
if [ "${SCREENSHOTS:-}" = 1 ]; then
	mkdir -p "$root/docs/img" || exit 1
	set -- "$@" -e SCREENSHOTS=1 -e SHOTS_DIR=/shots -v "$root/docs/img:/shots"
fi

# The test asks for one api restart in the middle of the send (R20d) by
# writing restart-api into the results directory. This side stops the api,
# notes the campaign's status at that moment (the test checks it was still
# sending), starts the api and answers with api-restarted once it is healthy,
# or api-restart-failed.
restart_api() {
	echo "e2e: restarting the api during the send"
	$compose stop api >/dev/null 2>&1
	id=$(cat "$out/campaign-id" 2>/dev/null)
	# psql substitutes :'id' only in what it reads, not in -c.
	status=$(echo "SELECT status FROM campaigns WHERE id = :'id'" |
		$compose exec -T postgres psql -U scc_migrator -d scc -At -v id="$id" 2>/dev/null)
	if $compose up -d --wait --wait-timeout 120 api >"$out/api-restart.log" 2>&1; then
		printf '%s\n' "$status" >"$out/api-restarted"
	else
		echo "FAIL the api did not come back after the restart:" >&2
		cat "$out/api-restart.log" >&2
		$compose logs --no-color --tail 40 api >&2
		: >"$out/api-restart-failed"
	fi
}

"$@" "$image" &
test_pid=$!
restarted=""
while kill -0 "$test_pid" 2>/dev/null; do
	if [ -z "$restarted" ] && [ -f "$out/restart-api" ]; then
		restarted=1
		restart_api
	fi
	sleep 0.2
done
rc=0
wait "$test_pid" || rc=1
id=$(cat "$out/campaign-id" 2>/dev/null)
if [ "$rc" -eq 0 ]; then
	if [ -z "$id" ]; then
		echo "FAIL the test wrote no campaign id" >&2
		rc=1
	elif ! sh "$root/scripts/send-check.sh" "$id"; then
		rc=1
	fi
fi
if [ "$rc" -eq 0 ]; then
	echo "e2e: passed (campaign $id)"
else
	echo "e2e: FAILED; results in $out"
fi
exit "$rc"
