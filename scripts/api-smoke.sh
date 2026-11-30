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
# the body lands in $work/out, the headers in $work/headers. max_time bounds
# the request; an LLM step needs up to 100 s (D20), so its calls raise it.
max_time=20
llm_max_time=110
call() {
	method=$1 path=$2 body=$3
	shift 3
	if [ "$body" = "-" ]; then
		curl -sS --max-time "$max_time" -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" "$@" "$base$path"
	else
		curl -sS --max-time "$max_time" -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" \
			-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" --data-binary "@$body" "$@" "$base$path"
	fi
}

psql_at() { docker compose exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"; }

# sql <query> [name=value...]: runs a query read from stdin, so psql binds the
# values as variables (:'name'); no value is pasted into the SQL text.
sql() {
	query=$1
	shift
	for kv in "$@"; do
		set -- "$@" -v "$kv"
		shift
	done
	printf '%s\n' "$query" | psql_at "$@"
}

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
cat >"$work/injection.json" <<'EOF'
{"brief": "İstanbul'daki kullanıcılara indirim hatırlatması gönder [mock:sql_injection]"}
EOF
cat >"$work/wrong_discount.json" <<'EOF'
{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. [mock:wrong_discount]"}
EOF
cat >"$work/invented_link.json" <<'EOF'
{"brief": "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. [mock:invented_link]"}
EOF
printf '{"channels":["sms","email"]}' >"$work/patch.json"
printf '{}' >"$work/empty.json"
# The agreed rule of the sample brief (Y2), compared as jsonb (R2b).
want_rule='[{"field":"city","op":"in","values":["istanbul"]},{"field":"cart_add_count","op":"gte","value":1,"window_days":30},{"field":"purchase_count","op":"eq","value":0,"window_days":30}]'

# 1. The SPA's view of the server (R28g). With the real Claude the exact
# checks are skipped: its rule may differ, and the smoke makes one real call.
code=$(call GET /api/meta -)
expect "meta answers and names the LLM provider" sh -c "[ '$code' = 200 ] && grep -Eq '\"provider\":\"(mock|claude)\"' '$work/out'"
provider=mock
if grep -q '"provider":"claude"' "$work/out"; then
	provider=claude
	echo "note provider is claude: exact rule checks and mock scenarios are skipped"
fi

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

# 5. The LLM turns the brief into the audience rule (R2b); the counts equal
# the reference query (R4b).
want=$(psql_at <"$root/backend/internal/testkit/sample_brief.sql")
latest="FROM segment_versions WHERE campaign_id = :'id' ORDER BY seq DESC LIMIT 1"
max_time=$llm_max_time
code=$(call POST "/api/campaigns/$id/segment" "$work/empty.json" -H 'If-Match: "2"')
max_time=20
expect "the LLM produces the audience rule" sh -c "[ '$code' = 200 ] && tr -d '\r' <'$work/headers' | grep -qix 'etag: \"3\"'"
if [ "$provider" = mock ]; then
	got=$(sql "SELECT (rule->'conditions') = :'want'::jsonb $latest" id="$id" want="$want_rule")
	expect "the rule is the agreed one (Y2)" sh -c "[ '$got' = t ]"
	got=$(sql "SELECT counts->'sms'->>'reachable', counts->'email'->>'reachable' $latest" id="$id")
	expect "its counts equal the reference query ($want)" sh -c "[ -n '$want' ] && [ '$got' = '$want' ]"
fi

# 6. A person corrects the values (Y7): same validator, new version.
code=$(call PUT "/api/campaigns/$id/segment" "$work/rule.json" -H 'If-Match: "3"')
expect "the corrected rule is accepted" sh -c "[ '$code' = 200 ]"
got=$(sql "SELECT counts->'sms'->>'reachable', counts->'email'->>'reachable' $latest" id="$id")
expect "the counts equal the reference query ($want)" sh -c "[ -n '$want' ] && [ '$got' = '$want' ]"

# 7. A model that puts SQL into a rule value is refused by the validator; the
# value never reaches SQL (R30a, R3b).
if [ "$provider" = mock ]; then
	users=$(sql "SELECT count(*) FROM users")
	code=$(call POST /api/campaigns "$work/injection.json")
	inj=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
	max_time=$llm_max_time
	code=$(call POST "/api/campaigns/$inj/segment" "$work/empty.json" -H 'If-Match: "1"')
	max_time=20
	expect "SQL in a generated city value is refused (422 LLM_OUTPUT_INVALID, UNKNOWN_CITY)" sh -c \
		"[ '$code' = 422 ] && grep -q LLM_OUTPUT_INVALID '$work/out' && grep -q UNKNOWN_CITY '$work/out' && grep -qF 'DROP TABLE users' '$work/out'"
	after=$(sql "SELECT count(*) FROM users")
	versions=$(sql "SELECT count(*) FROM segment_versions WHERE campaign_id = :'id'" id="$inj")
	expect "users unchanged ($users), no segment version written" sh -c "[ -n '$users' ] && [ '$after' = '$users' ] && [ '$versions' = 0 ]"
fi

# stream <campaign id> <version>: POSTs /content and keeps the whole event
# stream in $work/stream; prints "time to first byte, total time" (curl).
stream() {
	curl -sS -N --max-time "$llm_max_time" -o "$work/stream" -w '%{time_starttransfer} %{time_total}' -X POST \
		-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" -H "If-Match: \"$2\"" \
		--data-binary "@$work/empty.json" "$base/api/campaigns/$1/content"
}

# 8. The SMS and the e-mail stream through nginx, unbuffered (R7b, R7e): many
# pieces, the first byte well before the last; the stream ends with the
# validated result (R7c).
timing=$(stream "$id" 4)
deltas=$(grep -c '^event: field_delta' "$work/stream")
expect "the content streams in pieces ($deltas field deltas) and ends with a result" sh -c \
	"[ '$deltas' -ge 5 ] && tail -n 3 '$work/stream' | grep -q '^event: result'"
set -- $timing
expect "nginx does not buffer the stream (first byte at ${1:-?} s, last at ${2:-?} s)" \
	awk -v a="${1:-0}" -v b="${2:-0}" 'BEGIN { exit !(b - a >= 1) }'
if [ "$provider" = mock ]; then
	got=$(sql "SELECT warnings = '[]'::jsonb FROM content_versions WHERE campaign_id = :'id' ORDER BY seq DESC LIMIT 1" id="$id")
	expect "the sample brief's content raises no R12 warning" sh -c "[ '$got' = t ]"
fi
code=$(call GET "/api/campaigns/$id/preview" -)
smslen=$(grep -o '"sms_length":[0-9]*' "$work/out" | head -n 1 | cut -d: -f2)
subjlen=$(grep -o '"subject_length":[0-9]*' "$work/out" | head -n 1 | cut -d: -f2)
expect "in the worst case the SMS fits 160 (${smslen:-?}) and the subject 80 (${subjlen:-?})" sh -c \
	"[ '$code' = 200 ] && [ -n '$smslen' ] && [ '$smslen' -le 160 ] && [ -n '$subjlen' ] && [ '$subjlen' -le 80 ]"

# 9. The two R12 scenarios: a discount the brief does not give and a made-up
# link are saved with warnings the UI shows (R12a, R12b).
if [ "$provider" = mock ]; then
	for pair in wrong_discount:PERCENT_NOT_IN_BRIEF invented_link:URL_NOT_IN_BRIEF; do
		scenario=${pair%%:*}
		warning=${pair#*:}
		code=$(call POST /api/campaigns "$work/$scenario.json")
		other=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
		code=$(call PUT "/api/campaigns/$other/segment" "$work/rule.json" -H 'If-Match: "1"')
		stream "$other" 2 >/dev/null
		expect "[mock:$scenario] warns $warning" sh -c \
			"tail -n 3 '$work/stream' | grep -q '^event: result' && tail -n 3 '$work/stream' | grep -q '$warning'"
	done
fi

# 10. Live status, through nginx: the first snapshot arrives at once (R21b).
curl -sN --max-time 3 "$base/api/campaigns/$id/events" >"$work/events" 2>/dev/null
expect "the event stream sends a snapshot" grep -q '^event: snapshot' "$work/events"
code=$(call GET "/api/campaigns/$id/stats" -)
expect "stats answer for the campaign" sh -c "[ '$code' = 200 ] && grep -q '\"status\":\"draft\"' '$work/out'"

set -- $want
echo "sample brief: audience sms=${1:-?} email=${2:-?}, campaign $id"
exit $fail
