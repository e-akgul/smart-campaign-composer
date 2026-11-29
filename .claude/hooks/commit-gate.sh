#!/bin/sh
# commit-gate: Claude Code PreToolUse hook (matcher: Bash).
#
# Blocks a `git commit` run through Claude Code when a project commit check
# fails. Every other Bash command passes through in milliseconds.
#
# Checks, in order (cheap first):
#   1. The command (inline -m message or heredoc) and any -F/--file message
#      file are ASCII-only: commit messages are English (R41).
#   2. No real .env file (.env, .env.local, ...; .env.example is fine) is
#      mentioned in the command or among the changed files (R51b).
#   3. scrub finds no secret or personal data in the changed files (R50d).
#   4. docs-check passes (R49b).
#   5. If code, build files or this hook changed: `make lint test` passes.
# Checks run against the working tree, not the index: the hook runs before a
# chained `git add ... && git commit ...` has staged anything.
#
# The gate fails closed. A commit is blocked when the hook input cannot be
# read, when a check cannot run, and when the time budget runs out: a hook
# that reaches its timeout in .claude/settings.json (1200 s) does not block
# the tool call, so every slow step shares a 1100 s budget.
#
# Exit 0 lets the command run; exit 2 blocks it and shows stderr to Claude.
# There is deliberately no bypass variable.
# Tested by TestCommitGate (backend/internal/policy).
set -u

# Desktop apps may start hooks with a minimal PATH.
PATH="/usr/local/bin:/opt/homebrew/bin:/usr/bin:/bin:${PATH:-}"
export PATH

log=""
block() {
	echo "commit-gate: commit blocked: $1" >&2
	if [ $# -gt 1 ] && [ -n "$2" ]; then
		echo "$2" >&2
	fi
	if [ -n "$log" ]; then
		echo "Full log: .cache/commit-gate/last.log" >&2
	fi
	exit 2
}

here=$(dirname "$0")
. "$here/lib.sh"

input=$(cat)
if ! cmd=$(hook_command "$input"); then
	# Without a parser the command cannot be inspected. Block only what may be
	# a commit, so every other Bash command keeps working.
	case $input in
	*commit*) block "cannot read the hook input as JSON (needs jq, perl with JSON::PP or python3)." ;;
	esac
	exit 0
fi

# Fast path: not a git commit. Recognised: `git commit`, options before the
# subcommand (`git -C dir commit`, `git --no-pager commit`) and the same inside
# quotes (`sh -c "git commit ..."`). Not recognised: aliases and scripts.
commit_re='(^|[;&|(`"'\''[:space:]])git([[:space:]]+-[^[:space:]]+([[:space:]]+[^-[:space:]][^[:space:]]*)?)*[[:space:]]+commit([^A-Za-z0-9_-]|$)'
if ! printf '%s\n' "$cmd" | grep -Eq "$commit_re"; then
	exit 0
fi

# bash-guard runs in parallel on the same command (hooks run in parallel).
# When it blocks, for example `git commit --no-verify`, the slow checks below
# would be wasted, so stop here with its reason (Claude Code shows one of the
# two messages).
if ! guard=$(printf '%s' "$input" | sh "$here/bash-guard.sh" 2>&1 >/dev/null); then
	block "$(printf '%s' "$guard" | sed 's/^bash-guard: blocked: //') (bash-guard)"
fi

root="${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel 2>/dev/null)}"
if [ -z "$root" ] || ! cd "$root"; then
	block "cannot enter the project directory."
fi
logdir="$root/.cache/commit-gate"
if ! mkdir -p "$logdir" || ! : >"$logdir/last.log"; then
	block "cannot write $logdir/last.log."
fi
log="$logdir/last.log"

nonascii='[^	 -~]' # anything but tab and printable ASCII

# 1. ASCII-only commit message.
if printf '%s' "$cmd" | LC_ALL=C grep -q "$nonascii"; then
	block "the command contains non-ASCII characters; commit messages must be English and ASCII-only (R41)."
fi
for f in $(printf '%s\n' "$cmd" | grep -oE '(^|[[:space:]])(-F|--file)(=|[[:space:]]+)[^[:space:];&|]+' |
	sed -E 's/^[[:space:]]*(-F|--file)(=|[[:space:]]+)//; s/^["'\'']//; s/["'\'']$//'); do
	[ "$f" = "-" ] && continue # heredoc or stdin: part of the command, checked above
	if [ -f "$f" ] && LC_ALL=C grep -q "$nonascii" "$f"; then
		block "message file $f contains non-ASCII characters (R41)."
	fi
done

# 2. No real .env.
env_re='(^|[[:space:]/"'\''=])\.env(\.[A-Za-z0-9_-]+)?([^A-Za-z0-9_.-]|$)'
if printf '%s\n' "$cmd" | sed 's/\.env\.example//g' | grep -Eq "$env_re"; then
	block "the command mentions a .env file; never commit real environment files (R51b)."
fi
changed=$(git status --porcelain=v1 -uall 2>/dev/null | sed 's/^...//; s/.* -> //')
if printf '%s\n' "$changed" | grep -E '(^|/)\.env(\.[A-Za-z0-9_-]+)?$' | grep -vq '\.env\.example$'; then
	block "a .env file is among the changes (R51b)."
fi

# Time budget for the slow steps (see the header).
budget_end=$(($(date +%s) + 1100))
timed() { # command... (exit 124: no time left, 142: killed by the alarm)
	left=$((budget_end - $(date +%s)))
	[ "$left" -gt 0 ] || return 124
	perl -e 'alarm shift; exec @ARGV or exit 127' "$left" "$@"
}

# 3 and 4. scrub on the changed files, then docs-check. Host Go when
# available (fast); otherwise the tools image.
run_tool() { # tool, args...
	tool=$1
	shift
	if command -v go >/dev/null 2>&1; then
		(cd backend && timed go run "./cmd/$tool" "$@")
	else
		timed docker compose -f compose.test.yaml -p scc-gate run --rm --build -T tools "/usr/local/bin/$tool" "$@"
	fi
}
if command -v go >/dev/null 2>&1; then prefix="../"; else prefix="/repo/"; fi
files=""
for p in $changed; do
	[ -f "$p" ] && files="$files $prefix$p"
done
if [ -n "$files" ]; then
	# shellcheck disable=SC2086
	run_tool scrub $files >>"$log" 2>&1
	case $? in
	0) ;;
	124 | 142) block "scrub ran out of the time budget." ;;
	*) block "scrub found secrets or personal data in the changed files (R50d), or could not run." "$(grep -E '^[^ ]+:[0-9]+: ' "$log" | head -5)" ;;
	esac
fi
run_tool docscheck "${prefix%/}" >>"$log" 2>&1
case $? in
0) ;;
124 | 142) block "docs-check ran out of the time budget." ;;
*) block "docs-check failed (R49b)." "$(grep -E 'no such target|required document' "$log" | head -5)" ;;
esac

# 5. Lint and tests when code, build files or this hook changed.
if printf '%s\n' "$changed" | grep -Eq '^(backend/|web/|scripts/|\.claude/(hooks|skills|agents)/|\.github/|\.githooks/|compose\.yaml|compose\.test\.yaml|Makefile|\.env\.example|\.gitignore)'; then
	echo "commit-gate: code changed, running make lint test (this takes a while)" >&2
	timed make lint test TEST_PROJECT=scc-test-gate >>"$log" 2>&1
	rc=$?
	if [ "$rc" -ne 0 ]; then
		# A make killed by the alarm leaves its containers behind.
		docker compose -f compose.test.yaml -p scc-test-gate down -v --remove-orphans >/dev/null 2>&1
		case $rc in
		124 | 142) block "make lint test ran out of the time budget." ;;
		*) block "make lint test failed." "$(tail -15 "$log")" ;;
		esac
	fi
fi

exit 0
