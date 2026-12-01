#!/bin/sh
# Compares a finished send with the mock provider's own records (D24):
#   - the dashboard's "sent" (GET /stats through nginx) equals the messages
#     the provider accepted: nothing lost, nothing twice;
#   - no address and no idempotency key was accepted twice;
#   - the provider never answered its own "too fast" 429 (rate_limited);
#     its injected 429s (fault_429) are shown apart, they are expected;
#   - every provider request is an attempt the worker recorded, and no 1 s
#     window held more than 100 requests per channel.
# The provider numbers come from backend/internal/testkit/send_check.sql, the
# file the Go tests run, through psql in the postgres container; the host
# parses no JSON. Usage: make send-check CAMPAIGN=<id> [CRASH=1 | OUTAGE=1]
# (honours WEB_PORT). After a crashed worker (CRASH=1) or an outage of the
# provider or the database (OUTAGE=1) the provider's request count cannot
# equal the recorded attempts; the difference is printed with its reason,
# while sent = accepted and the duplicate checks stay strict (D26).
# Exits 1 when a check fails, 2 on a bad argument.
set -u

id=${1:-}
case $id in
	????????-????-????-????-????????????) ;;
	*)
		echo "usage: make send-check CAMPAIGN=<campaign id>" >&2
		exit 2
		;;
esac
case $id in
	*[!0-9a-f-]*)
		echo "not a campaign id: $id" >&2
		exit 2
		;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
base="http://127.0.0.1:${WEB_PORT:-8088}"
limit=100

psql_at() {
	docker compose -f "$root/compose.yaml" exec -T postgres psql -U scc_migrator -d scc -AtqF ' ' -v ON_ERROR_STOP=1 "$@"
}

if ! stats=$(curl -fsS --max-time 10 "$base/api/campaigns/$id/stats"); then
	echo "FAIL cannot read the dashboard numbers of $id" >&2
	exit 1
fi
# The dashboard's sent per channel, parsed by jsonb in the container.
if ! dash=$(printf '%s\n' "SELECT coalesce(:'stats'::jsonb #>> '{channels,sms,sent}', '0') || ' ' ||
	coalesce(:'stats'::jsonb #>> '{channels,email,sent}', '0')" | psql_at -v stats="$stats"); then
	echo "FAIL cannot read the dashboard numbers" >&2
	exit 1
fi
if ! rows=$({
	printf '%s\n' "SELECT set_config('scc.check_campaign', :'id', false) \\g /dev/null"
	cat "$root/backend/internal/testkit/send_check.sql"
	printf ';\n'
} | psql_at -v id="$id"); then
	echo "FAIL the provider query failed" >&2
	exit 1
fi
if [ -z "$rows" ]; then
	echo "FAIL campaign $id has no messages" >&2
	exit 1
fi

set -- $dash
dash_sms=${1:-0} dash_email=${2:-0}

# sent_1s: our requests in any 1 s window, by the moment they left the
# worker; peak_1s: the same window as the provider logged their arrival.
printf '%-6s %-24s %8s %10s %9s %9s %13s %9s %9s %8s %13s %8s %8s\n' \
	channel status messages dashboard accepted dup_addr double_accept requests attempts own_429 injected_429 sent_1s peak_1s
fail=0
while read -r ch st total sent accepted dup dbl requests attempts own injected peak sent_peak; do
	[ -n "$ch" ] || continue
	shown=$dash_sms
	[ "$ch" = email ] && shown=$dash_email
	printf '%-6s %-24s %8s %10s %9s %9s %13s %9s %9s %8s %13s %8s %8s\n' \
		"$ch" "$st" "$total" "$shown" "$accepted" "$dup" "$dbl" "$requests" "$attempts" "$own" "$injected" "$sent_peak" "$peak"
	problems=""
	case $st in completed*) ;; *) problems="$problems; still $st" ;; esac
	[ "$shown" = "$sent" ] || problems="$problems; the dashboard shows $shown, the database $sent"
	[ "$sent" = "$accepted" ] || problems="$problems; sent $sent but the provider accepted $accepted"
	[ "$dup" = 0 ] || problems="$problems; $dup addresses accepted twice"
	[ "$dbl" = 0 ] || problems="$problems; $dbl keys accepted twice"
	[ "$own" = 0 ] || problems="$problems; $own own 429s (too fast)"
	if [ -n "${OUTAGE:-}" ]; then
		# The provider's own log is incomplete around an outage: a request
		# can reach it as it stops (no log line), or it cannot write its log
		# while the database it shares with us is down (test setup only; a
		# real provider is independent). The worker may also lose results.
		if [ "$requests" -gt "$attempts" ]; then
			echo "info $ch: $((requests - attempts)) requests reached the provider without a recorded result (outage)"
		elif [ "$attempts" -gt "$requests" ]; then
			echo "info $ch: $((attempts - requests)) recorded attempts are missing from the provider's own log (it stopped or could not write during the outage)"
		fi
	elif [ -n "${CRASH:-}" ]; then
		# After a crash a request may have reached the provider with its
		# result never written; the retry under the same key was answered
		# from the first acceptance (D26).
		[ "$requests" -ge "$attempts" ] || problems="$problems; $requests provider requests but $attempts recorded attempts reached it"
		[ "$requests" = "$attempts" ] || echo "info $ch: $((requests - attempts)) requests reached the provider without a recorded result (crash)"
	else
		[ "$requests" = "$attempts" ] || problems="$problems; $requests provider requests but $attempts recorded attempts reached it"
	fi
	[ "$sent_peak" -le "$limit" ] || problems="$problems; we sent $sent_peak requests in one second"
	[ "$peak" -le "$limit" ] || problems="$problems; $peak requests arrived in one second (we sent at most $sent_peak)"
	if [ -n "$problems" ]; then
		echo "FAIL $ch${problems}"
		fail=1
	else
		echo "ok   $ch: dashboard sent $shown = provider accepted $accepted; no duplicates; own 429s 0 (injected 429s $injected); peak sent $sent_peak/s, arrived $peak/s"
	fi
done <<EOF
$rows
EOF
exit $fail
