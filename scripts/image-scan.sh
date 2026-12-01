#!/bin/sh
# R36a: scans the images of the stack for known vulnerabilities with Trivy,
# pinned by digest: the images compose builds (backend services and web) and
# the pinned postgres image. An image is saved to a tar and scanned from a
# read-only mount: the scanner gets no Docker socket. HIGH and CRITICAL
# findings that have a fix are listed; a CRITICAL one fails the scan.
# Findings without a fix are skipped (nothing to do but wait for the base
# image). Accepted exceptions are in scripts/image-scan/<service>.ignore,
# each with its reason. Needs docker and network: Trivy downloads its
# vulnerability database into a cache volume. Usage: make image-scan.
set -u

root=$(cd "$(dirname "$0")/.." && pwd)
trivy=aquasec/trivy:0.76.2@sha256:8f6bb947dbc528902e11f2f5be52f7b519f6a39d5d148f41166f2040499768fb
project=${COMPOSE_PROJECT_NAME:-scc}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail=0

if ! docker compose -f "$root/compose.yaml" build --quiet >"$work/build.log" 2>&1; then
	tail -20 "$work/build.log"
	echo "FAIL the images do not build"
	exit 1
fi
postgres=$(sed -n 's/^ *image: *\(postgres:[^ ]*\) *$/\1/p' "$root/compose.yaml" | head -n 1)
docker pull --quiet "$postgres" >/dev/null || {
	echo "FAIL cannot pull $postgres"
	exit 1
}

scan() { # scan <service> <args...>
	svc=$1
	shift
	ignore=""
	if [ -f "$root/scripts/image-scan/$svc.ignore" ]; then
		cp "$root/scripts/image-scan/$svc.ignore" "$work/ignore"
		ignore="--ignorefile /scan/ignore"
	fi
	# shellcheck disable=SC2086
	docker run --rm -v "$work:/scan:ro" -v scc-trivy-cache:/root/.cache "$trivy" image --quiet \
		--input /scan/image.tar --scanners vuln --ignore-unfixed $ignore "$@"
}

for pair in "postgres=$postgres" "api=$project-api" "worker=$project-worker" "mock-llm=$project-mock-llm" \
	"mock-provider=$project-mock-provider" "migrate-seed=$project-migrate-seed" "web=$project-web"; do
	svc=${pair%%=*}
	ref=${pair#*=}
	echo "== $svc ($ref)"
	rm -f "$work/ignore"
	if ! docker save -o "$work/image.tar" "$ref"; then
		echo "FAIL cannot save $ref"
		fail=1
		continue
	fi
	if ! scan "$svc" --severity HIGH,CRITICAL --format table; then
		echo "FAIL the scan of $svc did not run"
		fail=1
	elif ! scan "$svc" --skip-db-update --severity CRITICAL --exit-code 1 --format table >/dev/null; then
		echo "FAIL $svc has a CRITICAL vulnerability with a fix"
		fail=1
	else
		echo "ok   $svc: no CRITICAL vulnerability with a fix"
	fi
	rm -f "$work/image.tar"
done
[ "$fail" = 0 ] && echo "image-scan: passed" || echo "image-scan: FAILED"
exit $fail
