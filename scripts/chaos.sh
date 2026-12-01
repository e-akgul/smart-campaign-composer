#!/bin/sh
# Breaks the running stack on purpose and checks that no message is lost or
# sent twice (R35, R15, R37c; D26). Every step builds its campaigns by hand
# (rule and content, no LLM), sends through nginx the way the browser does,
# breaks something with docker compose, waits for the end and runs the
# send-check. Needs docker and curl.
#
# Usage: make chaos [STEP="rate kill-worker provider-down db-down all-fail"]
#   rate           faults off, two workers, two campaigns at once: no 1 s
#                  window above 100 requests per channel, average >= 80/s
#   kill-worker    kill -9 the worker at about 30 %, start it again
#   provider-down  stop the mock provider for 30 s in the middle of a send
#                  (faults off: the outage is the only failure)
#   db-down        stop Postgres for 20 s in the middle of a send
#   all-fail       the provider fails every request: no endless retries
# The mock provider and the worker count are put back to the compose
# defaults at the end, also after a failure.
set -u

port="${WEB_PORT:-8088}"
base="http://127.0.0.1:${port}"
root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
compose="docker compose -f $root/compose.yaml"
fail=0

# faults <5xx> <429> <timeout>: the mock provider's fault percentages for
# every compose command that follows. Exported, so a later `up` of the worker
# does not recreate its dependency with the defaults; `faults` with no
# arguments goes back to the defaults.
faults() {
	if [ $# -eq 0 ]; then
		unset MOCK_PROVIDER_5XX_PERCENT MOCK_PROVIDER_429_PERCENT MOCK_PROVIDER_TIMEOUT_PERCENT
	else
		export MOCK_PROVIDER_5XX_PERCENT=$1 MOCK_PROVIDER_429_PERCENT=$2 MOCK_PROVIDER_TIMEOUT_PERCENT=$3
	fi
	$compose up -d --wait mock-provider >/dev/null 2>&1
}

restore() {
	faults
	$compose up -d --wait --scale worker=1 worker >/dev/null 2>&1
	rm -rf "$work"
}
trap restore EXIT

ok() { echo "ok   $1"; }
bad() {
	echo "FAIL $1"
	fail=1
}
expect() {
	name=$1
	shift
	if "$@" >/dev/null 2>&1; then ok "$name"; else bad "$name"; fi
}
newkey() { od -An -N12 -tx1 /dev/urandom | tr -d ' \n'; }

call() { # call <method> <path> <body-file or -> [curl args...]: prints the status
	method=$1 path=$2 body=$3
	shift 3
	if [ "$body" = "-" ]; then
		curl -sS --max-time 20 -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" "$@" "$base$path"
	else
		curl -sS --max-time 20 -o "$work/out" -D "$work/headers" -w '%{http_code}' -X "$method" \
			-H 'Content-Type: application/json' -H "Idempotency-Key: $(newkey)" --data-binary "@$body" "$@" "$base$path"
	fi
}

psql_at() { $compose exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"; }

sql() { # sql <query> [name=value...]: values are bound as psql variables
	query=$1
	shift
	for kv in "$@"; do
		set -- "$@" -v "$kv"
		shift
	done
	printf '%s\n' "$query" | psql_at "$@"
}

printf '{"brief": "Herkese yeni sezon duyurusu gönder, kısa ve samimi olsun."}' >"$work/brief.json"
printf '{"sms_text": "{{first_name}}, yeni sezon başladı!", "email_subject": "Yeni sezon", "email_body": "Merhaba {{first_name}},\\n\\nYeni sezon başladı."}' >"$work/content.json"
printf '{}' >"$work/empty.json"

# campaign <rule-json>: creates, segments, writes and approves a campaign;
# prints its id (empty on failure).
campaign() {
	printf '%s' "$1" >"$work/rule.json"
	[ "$(call POST /api/campaigns "$work/brief.json")" = 201 ] || return 0
	id=$(tr -d '\r' <"$work/headers" | sed -n 's#^[Ll]ocation: /api/campaigns/\([0-9a-f-]\{36\}\)$#\1#p')
	[ "$(call PUT "/api/campaigns/$id/segment" "$work/rule.json" -H 'If-Match: "1"')" = 200 ] || return 0
	[ "$(call PUT "/api/campaigns/$id/content" "$work/content.json" -H 'If-Match: "2"')" = 200 ] || return 0
	call GET "/api/campaigns/$id" - >/dev/null
	acks=$(sql "SELECT coalesce(jsonb_agg(w->'id'), '[]'::jsonb) FROM jsonb_array_elements(coalesce(:'body'::jsonb #> '{readiness,warnings}', '[]'::jsonb)) w" body="$(cat "$work/out")")
	if [ "$acks" = "[]" ]; then
		printf '{}' >"$work/approve.json"
	else
		printf '{"acks": %s, "note": "Kaos denemesi: bilerek geniş kitle."}' "$acks" >"$work/approve.json"
	fi
	[ "$(call POST "/api/campaigns/$id/approve" "$work/approve.json" -H 'If-Match: "3"')" = 200 ] || return 0
	echo "$id"
}

send() { [ "$(call POST "/api/campaigns/$1/send" "$work/empty.json" -H 'If-Match: "3"')" = 202 ]; }

everyone='{"conditions":[{"field":"language","op":"in","values":["tr","en"]}]}'
turkish='{"conditions":[{"field":"language","op":"in","values":["tr"]}]}'
sample='{"conditions":[{"field":"city","op":"in","values":["istanbul"]},{"field":"cart_add_count","op":"gte","value":1,"window_days":30},{"field":"purchase_count","op":"eq","value":0,"window_days":30}]}'

status() { sql "SELECT status FROM campaigns WHERE id = :'id'" id="$1"; }

wait_done() { # wait_done <id> <seconds>: prints the last status
	i=0
	while [ "$i" -lt "$2" ]; do
		s=$(status "$1" 2>/dev/null)
		case $s in completed*) break ;; esac
		sleep 1
		i=$((i + 1))
	done
	status "$1" 2>/dev/null
}

# wait_share <id> <percent>: waits until that share of the messages is final.
wait_share() {
	i=0
	while [ "$i" -lt 120 ]; do
		n=$(sql "SELECT count(*) FILTER (WHERE status IN ('sent','failed','skipped')) * 100 >= :'p'::int * greatest(count(*), 1)
			AND count(*) > 0 FROM messages WHERE campaign_id = :'id'" id="$1" p="$2" 2>/dev/null)
		[ "$n" = t ] && return 0
		sleep 0.5
		i=$((i + 1))
	done
	return 1
}

check() { # check <name> <id> [crash|outage]: the send-check of a finished campaign
	crash="" outage=""
	case ${3:-} in crash) crash=1 ;; outage) outage=1 ;; esac
	if CRASH=$crash OUTAGE=$outage sh "$root/scripts/send-check.sh" "$2" >"$work/check" 2>&1; then
		ok "$1: send-check passes"
	else
		bad "$1: send-check"
	fi
	sed -n '1,6p' "$work/check"
}

step_rate() {
	echo "== rate: faults off, two workers, two campaigns at once (R15a-c, R37c)"
	faults 0 0 0
	$compose up -d --wait --scale worker=2 worker >/dev/null 2>&1
	a=$(campaign "$everyone")
	b=$(campaign "$turkish")
	expect "two campaigns ready" sh -c "[ -n '$a' ] && [ -n '$b' ]"
	send "$a" && send "$b"
	sa=$(wait_done "$a" 240)
	sb=$(wait_done "$b" 240)
	expect "both complete ($sa, $sb)" sh -c "[ '$sa' = completed ] && [ '$sb' = completed ]"
	# The busiest 1 s window per channel, measured twice: at the sender
	# (attempt start, database clock) and at the provider (arrival).
	set -- $(sql "WITH a AS (SELECT channel, started_at t FROM send_attempts WHERE campaign_id IN (:'a', :'b')),
		w AS (SELECT channel, count(*) OVER (PARTITION BY channel ORDER BY t RANGE BETWEEN interval '1 second' PRECEDING AND CURRENT ROW) n FROM a)
		SELECT coalesce(max(n) FILTER (WHERE channel = 'sms'), 0) || ' ' || coalesce(max(n) FILTER (WHERE channel = 'email'), 0) FROM w" a="$a" b="$b")
	expect "sender: at most 100 requests in any 1 s per channel (sms ${1:-?}, email ${2:-?})" sh -c "[ '${1:-999}' -le 100 ] && [ '${2:-999}' -le 100 ]"
	# The average per channel over both campaigns: messages / (last - first).
	set -- $(sql "SELECT channel, count(*), round(count(*) / extract(epoch FROM max(sent_at) - min(first_attempt_at))::numeric, 1)
		FROM messages WHERE campaign_id IN (:'a', :'b') AND status = 'sent' GROUP BY channel ORDER BY channel" a="$a" b="$b" | tr '\n' ' ')
	# email n avg sms n avg
	expect "average >= 80/s on channels of 2,000+ (email ${2:-?} at ${3:-?}/s, sms ${5:-?} at ${6:-?}/s)" sh -c \
		"awk 'BEGIN { exit !((${2:-0} < 2000 || ${3:-0} >= 80) && (${5:-0} < 2000 || ${6:-0} >= 80) && (${2:-0} >= 2000 || ${5:-0} >= 2000)) }'"
	n=$(sql "SELECT count(*) FROM mock_provider.request_log WHERE outcome LIKE 'fault%' AND key IN
		(SELECT id::text FROM messages WHERE campaign_id IN (:'a', :'b'))" a="$a" b="$b")
	expect "faults were off for the measurement ($n injected)" sh -c "[ '$n' = 0 ]"
	check "rate (first campaign)" "$a"
	check "rate (second campaign)" "$b"
	faults
	$compose up -d --wait --scale worker=1 worker >/dev/null 2>&1
}

step_kill_worker() {
	echo "== kill-worker: kill -9 at about 30 %, start again (R35b, R35c, R16c)"
	id=$(campaign "$everyone")
	send "$id" || bad "kill-worker: send"
	wait_share "$id" 30 || bad "kill-worker: 30 % not reached"
	$compose kill -s SIGKILL worker >/dev/null 2>&1
	left=$(sql "SELECT count(*) FROM messages WHERE campaign_id = :'id' AND status = 'in_flight'" id="$id")
	echo "     killed with $left messages in flight"
	sleep 5
	$compose up -d --wait worker >/dev/null 2>&1
	s=$(wait_done "$id" 240)
	expect "kill-worker: the campaign completes ($s)" sh -c "[ '$s' = completed ]"
	n=$(sql "SELECT count(*) FROM messages WHERE campaign_id = :'id' AND crash_count > 0" id="$id")
	echo "     $n messages taken again after their lease expired"
	check "kill-worker" "$id" crash
}

step_provider_down() {
	echo "== provider-down: the mock provider stops for 30 s, faults off (R35d, S26)"
	# The outage is the only failure here. With the default faults on, a
	# message that lost two attempts to the outage failed at the sixth when
	# four injected faults came in a row (about 4 % of runs): D4 at work, not
	# the outage. all-fail covers running out of attempts.
	faults 0 0 0
	id=$(campaign "$everyone")
	send "$id" || bad "provider-down: send"
	wait_share "$id" 20 || bad "provider-down: 20 % not reached"
	$compose stop mock-provider >/dev/null 2>&1
	sleep 30
	$compose start mock-provider >/dev/null 2>&1
	s=$(wait_done "$id" 300)
	expect "provider-down: the campaign completes ($s)" sh -c "[ '$s' = completed ]"
	n=$(sql "SELECT coalesce(max(c), 0) FROM (SELECT count(*) AS c FROM send_attempts WHERE campaign_id = :'id' AND http_status IS NULL AND outcome = 'retryable' GROUP BY message_id) x" id="$id")
	echo "     at most $n attempts of one message fell into the outage; the sixth comes at least 49.6 s after the first (D4)"
	check "provider-down" "$id" outage
	faults
}

step_db_down() {
	echo "== db-down: Postgres stops for 20 s (R35e, S31)"
	id=$(campaign "$everyone")
	send "$id" || bad "db-down: send"
	wait_share "$id" 20 || bad "db-down: 20 % not reached"
	$compose stop postgres >/dev/null 2>&1
	code=$(call GET /api/campaigns -)
	expect "db-down: the api answers 503 meanwhile (got $code)" sh -c "[ '$code' = 503 ]"
	sleep 20
	$compose start postgres >/dev/null 2>&1
	i=0
	until [ "$(call GET /api/campaigns -)" = 200 ] || [ "$i" -ge 60 ]; do
		sleep 1
		i=$((i + 1))
	done
	expect "db-down: the api recovers by itself (${i} s)" sh -c "[ '$i' -lt 60 ]"
	s=$(wait_done "$id" 300)
	expect "db-down: the campaign completes ($s)" sh -c "[ '$s' = completed ]"
	check "db-down" "$id" outage
}

step_all_fail() {
	echo "== all-fail: the provider fails every request (R35f)"
	faults 100 0 0
	id=$(campaign "$sample")
	send "$id" || bad "all-fail: send"
	s=$(wait_done "$id" 240)
	expect "all-fail: the campaign ends with failures ($s)" sh -c "[ '$s' = completed_with_failures ]"
	n=$(sql "SELECT count(*) FROM messages WHERE campaign_id = :'id' AND NOT (status = 'failed' AND reason = 'exhausted' AND attempts = 6)" id="$id")
	expect "all-fail: every message failed(exhausted) at the sixth attempt ($n others)" sh -c "[ '$n' = 0 ]"
	faults
}

steps=${*:-rate kill-worker provider-down db-down all-fail}
for s in $steps; do
	case $s in
	rate) step_rate ;;
	kill-worker) step_kill_worker ;;
	provider-down) step_provider_down ;;
	db-down) step_db_down ;;
	all-fail) step_all_fail ;;
	*)
		echo "unknown step: $s" >&2
		exit 2
		;;
	esac
done
[ "$fail" = 0 ] && echo "chaos: all steps passed" || echo "chaos: FAILED"
exit $fail
