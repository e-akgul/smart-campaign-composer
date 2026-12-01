#!/bin/sh
# R28f: one command for someone with an Anthropic API key. Runs the sample
# brief's two LLM steps (audience rule, then the streamed content) through
# the running stack and the real Claude API, and prints what each call did
# (model, outcome, attempts, latency, tokens). Nothing is sent to anyone.
#
# Usage: put the key in .env (see .env.example), make up, make smoke-live.
# Without a key the stack uses the mock and this command stops with exit 2;
# SMOKE_LIVE_DRY_RUN=1 runs the same steps against the mock (to test this
# script). The key never appears in the output.
set -u

port="${WEB_PORT:-8088}"
base="http://127.0.0.1:${port}"
root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

newkey() { od -An -N12 -tx1 /dev/urandom | tr -d ' \n'; }
psql_at() { docker compose -f "$root/compose.yaml" exec -T postgres psql -U scc_migrator -d scc -AtqF ' | ' -v ON_ERROR_STOP=1 "$@"; }

if ! curl -sS --max-time 10 -o "$work/meta" "$base/api/meta"; then
	echo "FAIL the stack does not answer on $base (make up first)"
	exit 1
fi
provider=$(grep -o '"provider":"[a-z]*"' "$work/meta" | head -n 1 | cut -d'"' -f4)
model=$(grep -o '"model":"[^"]*"' "$work/meta" | head -n 1 | cut -d'"' -f4)
if [ "$provider" != claude ]; then
	if [ -z "${SMOKE_LIVE_DRY_RUN:-}" ]; then
		echo "smoke-live needs an Anthropic API key: the stack uses the $provider LLM."
		echo "Put the key in .env (see .env.example), run make up, then make smoke-live again."
		exit 2
	fi
	echo "dry run against the $provider LLM (SMOKE_LIVE_DRY_RUN)"
fi
echo "provider: $provider, model: $model"

printf '%s' '{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'"'"'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}' >"$work/create.json"
printf '{}' >"$work/empty.json"
post() { # post <path> <if-match or ""> <max-time> <body-file>: prints the status
	curl -sS --max-time "${3:-20}" -o "$work/out" -D "$work/headers" -w '%{http_code}' -X POST \
		-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" ${2:+-H "If-Match: \"$2\""} \
		--data-binary "@$4" "$base$1"
}

fail=0
code=$(post /api/campaigns "" 20 "$work/create.json")
id=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
if [ "$code" != 201 ] || [ -z "$id" ]; then
	echo "FAIL create the campaign: $code"
	exit 1
fi
echo "campaign $id (open it at $base/kampanyalar/$id)"

# 1. The audience rule: up to 100 s with retries and repairs (D20).
code=$(post "/api/campaigns/$id/segment" 1 110 "$work/empty.json")
if [ "$code" = 200 ]; then
	echo "ok   audience rule: $(grep -o '"reachable":[0-9]*' "$work/out" | head -n 2 | cut -d: -f2 | tr '\n' ' ')reachable (sms, e-mail)"
else
	echo "FAIL audience rule: $code $(grep -o '"code":"[A-Z_]*"' "$work/out" | head -n 1)"
	fail=1
fi

# 2. The content, streamed (up to 90 s per call, D23).
if [ "$fail" = 0 ]; then
	curl -sS -N --max-time 200 -o "$work/stream" -X POST -H 'Content-Type: application/json' \
		-H "Idempotency-Key: $(newkey)" -H 'If-Match: "2"' --data-binary "@$work/empty.json" \
		"$base/api/campaigns/$id/content"
	deltas=$(grep -c '^event: field_delta' "$work/stream")
	if tail -n 3 "$work/stream" | grep -q '^event: result'; then
		echo "ok   content: streamed in $deltas pieces, validated and saved"
	else
		echo "FAIL content: $(grep -A1 '^event: error' "$work/stream" | grep -o '"code":"[A-Z_]*"' | head -n 1)"
		fail=1
	fi
fi

# What every call did, from llm_calls (R32). The raw output stays there.
echo "calls:"
printf '%s\n' "SELECT step, attempt, kind, outcome, coalesce(served_model, model), fallback_used,
	latency_ms || ' ms', coalesce(first_event_ms || ' ms', '-'), coalesce(input_tokens, 0) || '/' || coalesce(output_tokens, 0) || ' tokens',
	coalesce(error_code, '')
	FROM llm_calls WHERE campaign_id = :'id' ORDER BY created_at" | psql_at -v id="$id" | sed 's/^/     /'

if [ "$fail" != 0 ]; then
	echo "smoke-live: FAILED. LLM_REQUEST_REJECTED means the API refused a request field;"
	echo "if LLM_REFUSAL_FALLBACK=on, set it back to off (the default) and try again."
	exit 1
fi
echo "smoke-live: passed"
