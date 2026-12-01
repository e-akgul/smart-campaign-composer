#!/bin/sh
# Phase verification: run by the /verify skill and by `make verify`.
# Steps, in this order; the first failure stops the run:
#   lint       make lint
#   test       make test
#   stack      make up (docker compose up -d --build --wait), the health of
#              every service, and the host smoke checks (scripts/smoke.sh)
#   api-smoke  the sample brief through the API (scripts/api-smoke.sh). Until
#              that script exists, the step is reported as NONE.
#   e2e        the sample brief in a browser, Playwright (scripts/e2e.sh;
#              NONE without it)
# Results: PASS, FAIL, SKIPPED (not run after a failure), NONE (no test yet).
# The summary is printed at the end and written to .cache/verify/summary.txt.
# Each step's full output is in .cache/verify/<step>.log; for a failed step,
# the end of its log is printed and written to .cache/verify/error.txt.
# Exits 1 when a step fails. The stack keeps running; `make down` stops it.
# Tested by TestVerifyScript (backend/internal/policy).
set -u

root=$(cd "$(dirname "$0")/.." && pwd) || exit 1
cd "$root" || exit 1
out=.cache/verify
mkdir -p "$out" || exit 1
rm -f "$out"/*.log "$out"/*.txt

failed=""
summary=""

# no_color strips terminal colour codes from tool output.
no_color() {
	if command -v perl >/dev/null 2>&1; then perl -pe 's/\e\[[0-9;]*[A-Za-z]//g'; else cat; fi
}

record() { # step result time detail
	summary="$summary$(printf '%-10s %-8s %-6s %s' "$1" "$2" "$3" "$4")
"
}

# Each step function prints into the step log and may set $detail for the
# summary; setting $none marks the step as not available yet.

step_lint() { make lint; }

step_test() { make test; }

step_stack() {
	make up
	up=$?
	docker compose ps -a --format '{{.Service}}|{{.State}}|{{.Health}}|{{.ExitCode}}' >"$out/services.txt"
	cat "$out/services.txt"
	healthy=0
	total=0
	bad=""
	while IFS='|' read -r svc state health code; do
		[ -n "$svc" ] || continue
		if [ "$svc" = migrate-seed ]; then
			if [ "$state" != exited ] || [ "$code" != 0 ]; then
				bad="$bad migrate-seed:$state/exit-$code"
			fi
			continue
		fi
		total=$((total + 1))
		if [ "$state" = running ] && [ "$health" = healthy ]; then
			healthy=$((healthy + 1))
		else
			bad="$bad $svc:$state/${health:-no-health}"
		fi
	done <"$out/services.txt"

	sh scripts/smoke.sh >"$out/smoke.txt" 2>&1
	smoke=$?
	cat "$out/smoke.txt"
	ok=$(grep -c '^ok ' "$out/smoke.txt")
	checks=$(grep -cE '^(ok|FAIL) ' "$out/smoke.txt")

	if [ "$up" -ne 0 ] || [ -n "$bad" ] || [ "$smoke" -ne 0 ] || [ "$total" -eq 0 ]; then
		detail="$healthy/$total healthy;${bad:+ not ready:$bad;} smoke $ok/$checks"
		for s in $bad; do
			docker compose logs --no-color --tail 30 "${s%%:*}"
		done
		return 1
	fi
	detail="$healthy/$total healthy, migrate-seed exit 0, smoke $ok/$checks"
}

step_api_smoke() {
	if [ ! -f scripts/api-smoke.sh ]; then
		none=1
		detail="no scripts/api-smoke.sh yet (sample brief flow: R42c, R43a)"
		return 0
	fi
	sh scripts/api-smoke.sh
}

step_e2e() {
	if [ ! -f scripts/e2e.sh ]; then
		none=1
		detail="no scripts/e2e.sh yet (browser test: R57)"
		return 0
	fi
	sh scripts/e2e.sh
}

for step in lint test stack api-smoke e2e; do
	if [ -n "$failed" ]; then
		record "$step" SKIPPED - "not run: $failed failed"
		continue
	fi
	printf '== %s ... ' "$step"
	detail=""
	none=""
	start=$(date +%s)
	"step_$(printf '%s' "$step" | tr - _)" >"$out/$step.log" 2>&1
	rc=$?
	took="$(($(date +%s) - start))s"
	if [ "$rc" -ne 0 ]; then
		result=FAIL
		failed=$step
		detail="${detail:+$detail; }log: $out/$step.log"
	elif [ -n "$none" ]; then
		result=NONE
		took=-
	else
		result=PASS
	fi
	echo "$result ($took)"
	record "$step" "$result" "$took" "${detail:--}"
done

{
	printf '%-10s %-8s %-6s %s\n' step result time detail
	printf '%s' "$summary"
} >"$out/summary.txt"
echo
echo "== summary"
cat "$out/summary.txt"

if [ -n "$failed" ]; then
	tail -n 40 "$out/$failed.log" | no_color >"$out/error.txt"
	echo
	echo "== error: last 40 lines of $out/$failed.log"
	cat "$out/error.txt"
	exit 1
fi
exit 0
