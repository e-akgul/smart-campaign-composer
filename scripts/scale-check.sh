#!/bin/sh
# R37b: with SEED_USERS=100000 the audience count takes <= 2 s and queuing
# (send + expansion) <= 30 s. Runs a separate compose project (scc-scale)
# with its own volume and port, so the development stack is untouched, and
# removes it at the end. Needs docker and curl. Usage: make scale-check.
set -u

root=$(cd "$(dirname "$0")/.." && pwd)
project=scc-scale
port=${SCALE_WEB_PORT:-8097}
base="http://127.0.0.1:${port}"
users=${SCALE_USERS:-100000}
work=$(mktemp -d)
compose() { WEB_PORT=$port SEED_USERS=$users docker compose -f "$root/compose.yaml" -p "$project" "$@"; }
cleanup() {
	compose down -v --remove-orphans >/dev/null 2>&1
	rm -rf "$work"
}
trap cleanup EXIT
fail=0

newkey() { od -An -N12 -tx1 /dev/urandom | tr -d ' \n'; }
post() { # post <method> <path> <json> <if-match>: prints "status seconds"
	printf '%s' "$3" >"$work/body"
	curl -sS --max-time 120 -o "$work/out" -D "$work/headers" -w '%{http_code} %{time_total}' -X "$1" \
		-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" ${4:+-H "If-Match: \"$4\""} \
		--data-binary "@$work/body" "$base$2"
}
# sql <query> [name=value...]: values are bound as psql variables (:'name').
sql() {
	query=$1
	shift
	for kv in "$@"; do
		set -- "$@" -v "$kv"
		shift
	done
	printf '%s\n' "$query" | compose exec -T postgres psql -U scc_migrator -d scc -Atq "$@"
}

echo "starting $project with $users users (the seed takes a while)"
start=$(date +%s)
if ! compose up -d --wait --wait-timeout 900 >"$work/up.log" 2>&1; then
	tail -20 "$work/up.log"
	echo "FAIL the stack did not start"
	exit 1
fi
echo "ok   stack up in $(($(date +%s) - start)) s; users: $(sql 'SELECT count(*) FROM users')"

set -- $(post POST /api/campaigns '{"brief": "Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun."}' '')
id=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
set -- $(post PUT "/api/campaigns/$id/segment" '{"conditions":[{"field":"language","op":"in","values":["tr","en"]}]}' 1)
count_s=${2:-99}
reach=$(sql "SELECT (:'b'::jsonb #>> '{segment,counts,sms,reachable}')::int + (:'b'::jsonb #>> '{segment,counts,email,reachable}')::int" b="$(cat "$work/out")")
if [ "${1:-0}" = 200 ] && awk "BEGIN { exit !($count_s <= 2) }"; then
	echo "ok   count of the whole base: $count_s s (limit 2 s), $reach reachable messages"
else
	echo "FAIL count: status ${1:-?}, $count_s s"
	fail=1
fi

post PUT "/api/campaigns/$id/content" '{"sms_text": "{{first_name}}, yeni sezon başladı!", "email_subject": "Yeni sezon", "email_body": "Merhaba {{first_name}},\n\nYeni sezon başladı."}' 2 >/dev/null
curl -sS --max-time 20 -o "$work/detail" "$base/api/campaigns/$id"
acks=$(sql "SELECT coalesce(jsonb_agg(w->'id'), '[]'::jsonb) FROM jsonb_array_elements(coalesce(:'b'::jsonb #> '{readiness,warnings}', '[]'::jsonb)) w" b="$(cat "$work/detail")")
post POST "/api/campaigns/$id/approve" "{\"acks\": $acks, \"note\": \"Ölçek ölçümü.\"}" 3 >/dev/null
set -- $(post POST "/api/campaigns/$id/send" '{}' 3)
send_s=${2:-99}
i=0
while [ "$i" -lt 120 ]; do
	q=$(sql "SELECT round(extract(epoch FROM expanded_at - send_started_at)::numeric, 2) FROM campaigns WHERE id = :'id' AND expanded_at IS NOT NULL" id="$id")
	[ -n "$q" ] && break
	sleep 1
	i=$((i + 1))
done
msgs=$(sql "SELECT count(*) FROM messages WHERE campaign_id = :'id'" id="$id")
if [ -n "$q" ] && awk "BEGIN { exit !($q <= 30) }"; then
	echo "ok   queuing: send answered in $send_s s, $msgs messages queued $q s after the send (limit 30 s)"
else
	echo "FAIL queuing: ${q:-not done} s for $msgs messages"
	fail=1
fi
echo "scale-check: users=$users count=${count_s}s send=${send_s}s queued=${q:-?}s messages=$msgs"
exit $fail
