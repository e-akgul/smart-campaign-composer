# Shared helpers for the Claude Code hooks in this directory. POSIX sh;
# sourced by bash-guard.sh and commit-gate.sh, not run on its own.

# hook_command prints the Bash command of the PreToolUse input given as $1
# (JSON, see the hooks reference: tool_input.command). macOS ships jq and
# perl; Debian images ship perl with JSON::PP. Returns 1 when no parser can
# read the input, so the caller can fail closed.
hook_command() {
	if command -v jq >/dev/null 2>&1 &&
		printf '%s' "$1" | jq -er '.tool_input.command // ""' 2>/dev/null; then
		return 0
	fi
	if command -v perl >/dev/null 2>&1 &&
		printf '%s' "$1" | perl -CO -MJSON::PP -0777 -ne 'my $d = decode_json($_); print $d->{tool_input}{command} // ""' 2>/dev/null; then
		return 0
	fi
	if command -v python3 >/dev/null 2>&1 &&
		printf '%s' "$1" | python3 -c 'import json, sys; sys.stdout.buffer.write(str(json.load(sys.stdin).get("tool_input", {}).get("command", "")).encode())' 2>/dev/null; then
		return 0
	fi
	return 1
}
