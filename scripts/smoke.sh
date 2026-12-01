#!/bin/sh
# Checks the running stack from the host. Needs only docker and curl.
# Usage: make smoke   (honours WEB_PORT and COMPOSE_PROJECT_NAME)
set -u

port="${WEB_PORT:-8088}"
base="http://127.0.0.1:${port}"
fail=0

check() {
	name=$1
	shift
	if "$@" >/dev/null 2>&1; then
		echo "ok   $name"
	else
		echo "FAIL $name"
		fail=1
	fi
}

check "web /healthz answers 200" sh -c "curl -fsS --max-time 5 '$base/healthz' | grep -qx ok"
check "the SPA is served in Turkish" sh -c "curl -fsS --max-time 5 '$base/' | grep -q '<html lang=\"tr\">'"
check "an unknown /api route is a JSON 404 from the api" sh -c "curl -s --max-time 5 '$base/api/__smoke__' | grep -q '\"code\":\"NOT_FOUND\"'"
check "internal /readyz is not proxied" sh -c "! curl -s --max-time 5 '$base/readyz' | grep -q '\"checks\"'"
for svc in postgres mock-llm mock-provider api worker web; do
	check "$svc is healthy" sh -c "docker compose ps --format '{{.Health}}' $svc | grep -qx healthy"
done
check "migrate-seed exited with code 0" sh -c "docker compose ps -a --format '{{.ExitCode}}' migrate-seed | grep -qx 0"

# `docker compose port` prints ":0" for an unpublished port, so read the
# container's actual host port bindings instead.
no_host_port() {
	id=$(docker compose ps -q postgres) && [ -n "$id" ] &&
		[ "$(docker inspect -f '{{json .HostConfig.PortBindings}}' "$id")" = "{}" ]
}
check "postgres publishes no host port" no_host_port

# R36g: no process of the stack runs as root (postgres drops to its own user
# in its entrypoint; our images run as a fixed non-root user).
no_root() {
	out=$(docker compose top postgres mock-llm mock-provider api worker web) && [ -n "$out" ] &&
		! printf '%s\n' "$out" | awk 'NR > 1 && ($3 == "root" || $3 == "0") { found = 1 } END { exit !found }'
}
check "no process runs as root" no_root

exit $fail
