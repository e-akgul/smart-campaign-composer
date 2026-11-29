#!/bin/sh
# Runs the sample brief through the running stack the way the browser does:
# over nginx on 127.0.0.1:${WEB_PORT}. Numbers are compared with the
# hand-written reference query (backend/internal/testkit/sample_brief.sql),
# run with psql inside the postgres container, so the host parses no JSON.
# Needs only docker and curl. Usage: make api-smoke (honours WEB_PORT and
# COMPOSE_PROJECT_NAME). Each phase 4 milestone extends the flow it checks.
set -u

port="${WEB_PORT:-8088}"
base="http://127.0.0.1:${port}"
root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail=0

ok() { echo "ok   $1"; }
bad() {
	echo "FAIL $1"
	if [ -s "$work/out" ]; then sed -n '1,3p' "$work/out" | cut -c1-300; fi
	fail=1
}
expect() { # expect <name> <condition...>
	name=$1
	shift
	if "$@" >/dev/null 2>&1; then ok "$name"; else bad "$name"; fi
}

newkey() { od -An -N12 -tx1 /dev/urandom | tr -d ' \n'; }

# call <method> <path> <body-file or -> [curl args...]: prints the status;
# the body lands in $work/out, the headers in $work/headers.
call() {
	method=$1 path=$2 body=$3
	shift 3
	if [ "$body" = "-" ]; then
		curl -sS --max-time 20 -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" "$@" "$base$path"
	else
		curl -sS --max-time 20 -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" \
			-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" --data-binary "@$body" "$@" "$base$path"
	fi
}

psql_at() { docker compose exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"; }

cat >"$work/create.json" <<'EOF'
{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."}
EOF
cat >"$work/rule.json" <<'EOF'
{"conditions": [
  {"field": "city", "op": "in", "values": ["İstanbul"]},
  {"field": "cart_add_count", "op": "gte", "value": 1, "window_days": 30},
  {"field": "purchase_count", "op": "eq", "value": 0, "window_days": 30}
]}
EOF
printf '{"channels":["sms","email"]}' >"$work/patch.json"

# 1. The SPA's view of the server (R28g).
code=$(call GET /api/meta -)
expect "meta answers and names the LLM provider" sh -c "[ '$code' = 200 ] && grep -Eq '\"provider\":\"(mock|claude)\"' '$work/out'"

# 2. The request gate, through nginx (D10, R36b).
code=$(call GET /api/meta - -H 'Host: evil.example')
expect "a foreign Host is refused (DNS rebinding)" sh -c "[ '$code' = 403 ] && grep -q HOST_NOT_ALLOWED '$work/out'"
code=$(call POST /api/campaigns "$work/create.json" -H 'Origin: http://evil.example')
expect "a foreign Origin is refused (CSRF)" sh -c "[ '$code' = 403 ] && grep -q ORIGIN_NOT_ALLOWED '$work/out'"
code=$(curl -sS --max-time 20 -o "$work/out" -w '%{http_code}' -X POST -H 'Content-Type: text/plain' \
	-H "Idempotency-Key: $(newkey)" --data-binary "@$work/create.json" "$base/api/campaigns")
expect "a non-JSON body is refused" sh -c "[ '$code' = 415 ]"
code=$(curl -sS --max-time 20 -o "$work/out" -w '%{http_code}' -X POST -H 'Content-Type: application/json' \
	--data-binary "@$work/create.json" "$base/api/campaigns")
expect "a request without Idempotency-Key is refused" sh -c "[ '$code' = 400 ] && grep -q IDEMPOTENCY_KEY_REQUIRED '$work/out'"

# 3. Create the campaign; the id comes from the Location header.
code=$(call POST /api/campaigns "$work/create.json")
id=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
expect "the sample brief creates a draft" sh -c "[ '$code' = 201 ] && [ -n '$id' ]"
if [ -z "$id" ]; then
	echo "sample brief: stopped, no campaign"
	exit 1
fi

# 4. Read and edit it with the version seen (D13, S7).
code=$(call GET "/api/campaigns/$id" -)
expect "the campaign reads back with ETag 1" sh -c "[ '$code' = 200 ] && tr -d '\r' <'$work/headers' | grep -qix 'etag: \"1\"'"
code=$(call PATCH "/api/campaigns/$id" "$work/patch.json" -H 'If-Match: "1"')
expect "an edit with the current version succeeds" sh -c "[ '$code' = 200 ] && tr -d '\r' <'$work/headers' | grep -qix 'etag: \"2\"'"
code=$(call PATCH "/api/campaigns/$id" "$work/patch.json" -H 'If-Match: "1"')
expect "an edit with a stale version is refused" sh -c "[ '$code' = 409 ] && grep -q VERSION_CONFLICT '$work/out'"

# 5. The audience, compared with the reference query (R4b).
code=$(call PUT "/api/campaigns/$id/segment" "$work/rule.json" -H 'If-Match: "2"')
expect "the sample rule is accepted" sh -c "[ '$code' = 200 ]"
got=$(psql_at -c "SELECT counts->'sms'->>'reachable', counts->'email'->>'reachable' FROM segment_versions WHERE campaign_id = '$id' ORDER BY seq DESC LIMIT 1")
want=$(psql_at <"$root/backend/internal/testkit/sample_brief.sql")
expect "the counts equal the reference query ($want)" sh -c "[ -n '$want' ] && [ '$got' = '$want' ]"

# 6. Live status, through nginx: the first snapshot arrives at once (R21b).
curl -sN --max-time 3 "$base/api/campaigns/$id/events" >"$work/events" 2>/dev/null
expect "the event stream sends a snapshot" grep -q '^event: snapshot' "$work/events"
code=$(call GET "/api/campaigns/$id/stats" -)
expect "stats answer for the campaign" sh -c "[ '$code' = 200 ] && grep -q '\"status\":\"draft\"' '$work/out'"

set -- $want
echo "sample brief: audience sms=${1:-?} email=${2:-?}, campaign $id"
exit $fail
