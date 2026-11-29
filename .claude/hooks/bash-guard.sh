#!/bin/sh
# bash-guard: Claude Code PreToolUse hook (matcher: Bash).
#
# Keeps the API key out of transcripts and the git pre-commit scan in place
# (D18). Blocks Bash commands that
#   1. name a real environment file (.env, .env.local, ...; .env.example is
#      the template and may be read), or a dot glob that can expand to one
#      (`cat .*`);
#   2. search recursively from the project root, or above it, without
#      leaving .env out (`grep -r KEY .`, `rg -uu KEY`). The permission deny
#      rules do not cover these: they read files without naming them;
#   3. print values that come from .env: `docker compose config` (unless
#      --no-interpolate), `docker inspect` of the environment, `env`,
#      `printenv` and `export -p` without names, /proc/*/environ, and
#      $ANTHROPIC_API_KEY;
#   4. skip or switch off the pre-commit scan: `git commit --no-verify` or
#      `-n`, `git -c core.hooksPath=...`, `git config core.hooksPath ...`, and
#      removing, moving or overwriting files in .githooks/.
# Commands are split like the shell does (quotes, ; && || |, $(...),
# backticks, sh -c and eval strings) before the checks.
#
# A text check cannot see a script that builds the file name itself. The
# permission deny rules in .claude/settings.json and, for OS-level coverage,
# the sandbox are the other layers (CLAUDE.md, D18).
#
# Exit 0 lets the command run; exit 2 blocks it and shows stderr to Claude.
# Tested by TestBashGuard (backend/internal/policy).
set -u

# Desktop apps may start hooks with a minimal PATH.
PATH="/usr/local/bin:/opt/homebrew/bin:/usr/bin:/bin:${PATH:-}"
export PATH
. "$(dirname "$0")/lib.sh"

block() {
	echo "bash-guard: blocked: $1" >&2
	exit 2
}

input=$(cat)
if ! cmd=$(hook_command "$input"); then
	# Fail closed for anything that may matter; let the rest through.
	case $input in
	*.env* | *verify* | *hooksPath* | *hookspath* | *environ* | *inspect* | *config* | *grep* | *rg\ *)
		block "cannot read the hook input as JSON (needs jq, perl with JSON::PP or python3)."
		;;
	esac
	exit 0
fi

# 1a. A real environment file, named anywhere in the text (also inside a
# quoted script such as python -c "open('.env')"). Not counted: the template
# .env.example, patterns that leave .env out (--exclude=.env, -g '!.env'),
# and a backslash before the dot (a regex, as in grep '\.env' file).
names_env=$(printf '%s \n' "$cmd" |
	sed -E -e 's/\.env\.example([^A-Za-z0-9._-])/ENV_EXAMPLE\1/g' \
		-e "s/--exclude(=|[[:space:]]+)[\"']?\\.env[\"']?([^A-Za-z0-9._-])/EXCLUDE_ENV\\2/g" \
		-e 's/!\.env([^A-Za-z0-9._-])/NOT_ENV\1/g' |
	grep -E '(^|[^A-Za-z0-9_.\-])\.env([._-][A-Za-z0-9._-]*)?([^A-Za-z0-9._-]|$)' || true)
if [ -n "$names_env" ]; then
	block "the command names a .env file, whose values (API keys) must not reach the transcript. Read .env.example for the variable names."
fi

# 3a. The key itself, through the environment.
if printf '%s\n' "$cmd" | grep -Eq '\$\{?ANTHROPIC_API_KEY'; then
	block "the command expands \$ANTHROPIC_API_KEY; its value must not reach the transcript."
fi

# The rest needs the command split into words. Command substitutions are
# appended as extra lines so they are checked as commands of their own.
subst=$(printf '%s\n' "$cmd" | grep -oE '\$\([^()]*\)|`[^`]*`' | sed -E 's/^\$\(//; s/\)$//; s/^`//; s/`$//' || true)
reason=$(printf '%s\n%s\n' "$cmd" "$subst" | awk -v sq="'" -v root="${CLAUDE_PROJECT_DIR:-}" -v home="${HOME:-}" '
function glob2re(g,    r, k, c) {
	r = ""
	for (k = 1; k <= length(g); k++) {
		c = substr(g, k, 1)
		if (c == "*") r = r ".*"
		else if (c == "?") r = r "."
		else if (c ~ /[.+^$(){}|\\]/) r = r "\\" c
		else r = r c
	}
	return "^" r "$"
}
function hitsenv(g) { return (".env" ~ glob2re(g)) }
# coversroot: a search path that contains the project root and so its .env.
function coversroot(p,    q) {
	q = p
	if (q ~ /^~/) q = home substr(q, 2)
	while (length(q) > 1 && q ~ /\/$/) q = substr(q, 1, length(q) - 1)
	if (q == "." || q == "./" || q == "" || q == "/" || q == "~") return 1
	if (q ~ /(^|\/)\.\.(\/|$)/) return 1
	if (q ~ /^\$\{?(PWD|HOME|CLAUDE_PROJECT_DIR|OLDPWD)\}?(\/.*)?$/) return 1
	if (root != "" && (q == root || index(root "/", q "/") == 1)) return 1
	return 0
}
function emit(r) { if (reason == "") reason = r }
function pend(s) { if (depth < 3) pending[++npending] = s }
# word ends the current word; tq[n] records whether any part was quoted (a
# quoted glob does not expand).
function word() {
	if (inword) { t[++n] = cur; tq[n] = wq; cur = ""; inword = 0; wq = 0 }
}
function split_and_check(s,    k, c, q, nx) {
	n = 0; cur = ""; inword = 0; wq = 0; q = ""
	for (k = 1; k <= length(s); k++) {
		c = substr(s, k, 1)
		if (q == sq) { if (c == sq) q = ""; else cur = cur c; continue }
		if (q == "\"") {
			if (c == "\"") q = ""
			else if (c == "\\" && k < length(s)) { k++; cur = cur substr(s, k, 1) }
			else cur = cur c
			continue
		}
		if (c == "\\" && k < length(s)) { k++; cur = cur substr(s, k, 1); inword = 1; wq = 1; continue }
		if (c == sq || c == "\"") { q = c; inword = 1; wq = 1; continue }
		if (c == " " || c == "\t") { word(); continue }
		if (c == ";" || c == "&" || c == "|" || c == "(" || c == ")" || c == "\n" || c == "`") { word(); check(); n = 0; continue }
		if (c == "$" && substr(s, k + 1, 1) == "(") { word(); check(); n = 0; k++; continue }
		if (c == "<" || c == ">") {
			if (inword && !wq && cur ~ /^[0-9]+$/) { cur = ""; inword = 0 } # fd number of 2>file
			word()
			nx = substr(s, k + 1, 1)
			if (nx == ">" || nx == "&" || nx == "|") { t[++n] = c nx; k++ } else t[++n] = c
			continue
		}
		cur = cur c; inword = 1
	}
	word(); check(); n = 0
}
function check(    i, k, prog, a, j) {
	if (n == 0) return
	# Dot globs that can expand to .env, in any word.
	for (k = 1; k <= n; k++) {
		a = t[k]; sub(/.*\//, "", a)
		if (!tq[k] && a ~ /^\./ && a ~ /[*?[]/ && hitsenv(a)) emit("the glob " t[k] " can expand to .env; name the files you need instead")
		if (t[k] ~ /^\/proc\/.*\/environ$/) emit("reading /proc/*/environ prints the environment, API keys included")
		if ((t[k] == ">" || t[k] == ">>" || t[k] == ">|") && k < n && t[k + 1] ~ /(^|\/)\.githooks(\/|$)/) emit("this overwrites the git pre-commit hook in .githooks/")
	}
	# Skip assignments and wrappers to find the program.
	i = 1
	while (i <= n) {
		if (t[i] ~ /^[A-Za-z_][A-Za-z0-9_]*=/) { i++; continue }
		if (t[i] ~ /^(sudo|command|builtin|exec|nohup|time|nice|stdbuf|noglob)$/) { i++; while (i <= n && t[i] ~ /^-/) i++; continue }
		if (t[i] == "timeout") { i++; while (i <= n && t[i] ~ /^-/) i++; i++; continue }
		if (t[i] == "xargs") { i++; while (i <= n && t[i] ~ /^-/) { if (t[i] ~ /^-[InLPsdE]$/) i++; i++ } continue }
		if (t[i] == "env") {
			i++
			while (i <= n && (t[i] ~ /^-/ || t[i] ~ /^[A-Za-z_][A-Za-z0-9_]*=/)) { if (t[i] == "-u" || t[i] == "-C" || t[i] == "-S") i++; i++ }
			if (i > n) { emit("env without a command prints the environment, API keys included"); return }
			continue
		}
		break
	}
	if (i > n) return
	prog = t[i]; sub(/.*\//, "", prog)
	if (prog ~ /^(sh|bash|zsh|dash|ksh)$/) {
		for (k = i + 1; k < n; k++) if (t[k] ~ /^-[a-z]*c[a-z]*$/) { pend(t[k + 1]); break }
		return
	}
	if (prog == "eval") { a = ""; for (k = i + 1; k <= n; k++) a = a " " t[k]; pend(a); return }
	if (prog ~ /^(grep|egrep|fgrep|rgrep)$/) { grep_check(i); return }
	if (prog == "rg") { rg_check(i); return }
	if (prog ~ /^(docker|docker-compose|podman|kubectl|ssh)$/) { remote_env_check(i); if (prog != "kubectl" && prog != "ssh") docker_check(i, prog); return }
	if (prog == "printenv") { printenv_check(i); return }
	if (prog == "export" && (i == n || t[i + 1] == "-p")) { emit("export -p prints the environment, API keys included"); return }
	if (prog == "git") { git_check(i); return }
	if (prog ~ /^(rm|unlink|truncate|shred|mv)$/) { for (k = i + 1; k <= n; k++) if (t[k] ~ /(^|\/)\.githooks(\/|$)/) emit("this removes or moves the git pre-commit hook in .githooks/"); return }
	if (prog == "chmod") { for (k = i + 1; k <= n; k++) if (t[k] ~ /(^|\/)\.githooks(\/|$)/) { for (j = i + 1; j < k; j++) if (t[j] ~ /\+x/) return; emit("this changes the permissions of the git pre-commit hook in .githooks/") } return }
	if (prog ~ /^(cp|ln|install)$/ && t[n] ~ /(^|\/)\.githooks(\/|$)/) { emit("this overwrites the git pre-commit hook in .githooks/"); return }
	if (prog == "tee") { for (k = i + 1; k <= n; k++) if (t[k] ~ /(^|\/)\.githooks(\/|$)/) emit("this overwrites the git pre-commit hook in .githooks/"); return }
}
function grep_check(i,    j, a, k, c, recursive, safe, havepat, npos, first) {
	recursive = (prog == "rgrep"); safe = 0; havepat = 0; npos = 0; split("", pos)
	for (j = i + 1; j <= n; j++) {
		a = t[j]
		if (a ~ /^[<>]/) { j++; continue }
		if (a == "--") { for (j++; j <= n; j++) pos[++npos] = t[j]; break }
		if (a ~ /^--/) {
			if (a == "--recursive" || a == "--dereference-recursive") recursive = 1
			else if (a ~ /^--include=/) { if (!hitsenv(substr(a, 11))) safe = 1 }
			else if (a == "--include") { j++; if (!hitsenv(t[j])) safe = 1 }
			else if (a ~ /^--exclude=/) { if (hitsenv(substr(a, 11))) safe = 1 }
			else if (a == "--exclude") { j++; if (hitsenv(t[j])) safe = 1 }
			else if (a ~ /^--(regexp|file)=/) havepat = 1
			else if (a == "--regexp" || a == "--file") { j++; havepat = 1 }
			else if (a ~ /^--(context|after-context|before-context|max-count|label|binary-files|devices|directories|exclude-dir|exclude-from|color|colour)$/) j++
			continue
		}
		if (a ~ /^-./) {
			for (k = 2; k <= length(a); k++) {
				c = substr(a, k, 1)
				if (c == "r" || c == "R") recursive = 1
				else if (c == "e" || c == "f") { havepat = 1; if (k == length(a)) j++; break }
				else if (c ~ /[ABCmdD]/) { if (k == length(a)) j++; break }
			}
			continue
		}
		pos[++npos] = a
	}
	if (!recursive || safe) return
	first = havepat ? 1 : 2
	if (npos < first) { emit("a recursive grep without a path searches the current directory, .env included; name the directories or add --include=\"*.go\""); return }
	for (k = first; k <= npos; k++) if (coversroot(pos[k])) { emit("grep -r on " pos[k] " also reads .env; name the directories or add --include or --exclude=.env"); return }
}
function rg_check(i,    j, a, k, u, hidden, noignore, excluded, havepat, npos, first, v) {
	u = 0; hidden = 0; noignore = 0; excluded = 0; havepat = 0; npos = 0; split("", pos)
	for (j = i + 1; j <= n; j++) {
		a = t[j]
		if (a ~ /^[<>]/) { j++; continue }
		if (a == "--") { for (j++; j <= n; j++) pos[++npos] = t[j]; break }
		if (a == "--hidden" || a == "-.") { hidden = 1; continue }
		if (a ~ /^--no-ignore/) { noignore = 1; continue }
		if (a == "--unrestricted") { u++; continue }
		if (a ~ /^-u+$/) { u += length(a) - 1; continue }
		if (a == "-g" || a == "--glob" || a == "--iglob" || a ~ /^--(glob|iglob)=/) {
			if (a ~ /=/) v = substr(a, index(a, "=") + 1); else { j++; v = t[j] }
			if (v ~ /^!/ && hitsenv(substr(v, 2))) excluded = 1
			continue
		}
		if (a == "-e" || a == "--regexp" || a == "-f" || a == "--file") { j++; havepat = 1; continue }
		if (a ~ /^-[tTmABCjM]$/ || a ~ /^--(type|type-not|max-count|context|after-context|before-context|threads|max-columns|max-depth|sort|sortr)$/) { j++; continue }
		if (a ~ /^-/) continue
		pos[++npos] = a
	}
	if (u >= 1) noignore = 1
	if (u >= 2) hidden = 1
	if (!(hidden && noignore) || excluded) return
	first = havepat ? 1 : 2
	if (npos < first) { emit("rg with hidden and ignored files searches the current directory, .env included"); return }
	for (k = first; k <= npos; k++) if (coversroot(pos[k])) { emit("rg with hidden and ignored files on " pos[k] " also reads .env; add -g \"!.env\""); return }
}
function printenv_check(i,    k) {
	if (i == n) { emit("printenv without a name prints the environment, API keys included"); return }
	for (k = i + 1; k <= n; k++) if (toupper(t[k]) ~ /(KEY|TOKEN|SECRET|PASSWORD|PASSWD)/) { emit("printenv " t[k] " prints a secret"); return }
}
# remote_env_check: env or printenv run inside a container or on a remote host.
function remote_env_check(i,    k) {
	for (k = i + 1; k <= n; k++) {
		if (t[k] ~ /^(sh|bash|zsh|dash|ksh)$/ && k + 2 <= n && t[k + 1] ~ /^-[a-z]*c[a-z]*$/) pend(t[k + 2])
		if (t[k] == "env" && k == n) { emit("env inside a container prints its environment, API keys included"); return }
		if (t[k] == "printenv" && (k == n || toupper(t[k + 1]) ~ /(KEY|TOKEN|SECRET|PASSWORD|PASSWD)/)) { emit("printenv inside a container prints its environment, API keys included"); return }
	}
}
function docker_check(i, prog,    j, sub1, k, fmt, compose) {
	j = i + 1; compose = (prog == "docker-compose")
	if (!compose) {
		while (j <= n && t[j] ~ /^-/) { if (t[j] ~ /^(-H|--host|--context|-c|--config|-l|--log-level)$/) j++; j++ }
		if (t[j] == "compose") { compose = 1; j++ }
	}
	if (compose) {
		while (j <= n && t[j] ~ /^-/) { if (t[j] ~ /^(-f|--file|-p|--project-name|--profile|--env-file|--project-directory|--ansi|--progress|--parallel)$/) j++; j++ }
		if (t[j] == "config" || t[j] == "convert") {
			for (k = j + 1; k <= n; k++) if (t[k] ~ /^(--no-interpolate|--services|--volumes|--profiles|--images|--networks|-q|--quiet)$/ || t[k] ~ /^--hash/) return
			emit("docker compose config prints the values from .env (API keys); add --no-interpolate")
		}
		return
	}
	sub1 = t[j]
	if (sub1 == "container" && t[j + 1] == "inspect") { sub1 = "inspect"; j++ }
	if (sub1 != "inspect") return
	fmt = ""
	for (k = j + 1; k <= n; k++) {
		if ((t[k] == "-f" || t[k] == "--format") && k < n) fmt = t[k + 1]
		else if (t[k] ~ /^--format=/) fmt = substr(t[k], 10)
		else if (t[k] ~ /^-f./) fmt = substr(t[k], 3)
	}
	if (fmt == "") { emit("docker inspect prints the container environment (API keys from .env); use -f with the fields you need"); return }
	if (fmt ~ /Env|\{\{ *(json +)?\. *\}\}|\.Config *\}\}/) emit("this docker inspect format prints the container environment")
}
function hookspath_override(kv,    eq, key, val) {
	eq = index(kv, "=")
	key = tolower(eq ? substr(kv, 1, eq - 1) : kv)
	val = eq ? substr(kv, eq + 1) : ""
	return key == "core.hookspath" && val != ".githooks"
}
function git_check(i,    j, a, sub1) {
	j = i + 1
	while (j <= n && t[j] ~ /^-/) {
		a = t[j]
		if (a == "-c") { if (hookspath_override(t[j + 1])) { emit("git -c core.hooksPath=... switches off the gitleaks pre-commit scan"); return } j += 2; continue }
		if (a ~ /^--config-env/ && tolower(a " " t[j + 1]) ~ /core\.hookspath/) { emit("git --config-env core.hooksPath switches off the gitleaks pre-commit scan"); return }
		if (a ~ /^(-C|--git-dir|--work-tree|--namespace|--exec-path|--config-env)$/) { j += 2; continue }
		j++
	}
	sub1 = t[j]
	if (sub1 == "commit") commit_check(j)
	else if (sub1 == "config") config_check(j)
	else if (sub1 == "rm" || sub1 == "mv" || sub1 == "update-index") { for (a = j + 1; a <= n; a++) if (t[a] ~ /(^|\/)\.githooks(\/|$)/) emit("this removes or disables the git pre-commit hook in .githooks/") }
}
function commit_check(j,    k, a, m, c) {
	for (k = j + 1; k <= n; k++) {
		a = t[k]
		if (a == "--") return
		if (a ~ /^--no-veri(f|fy)?$/) { emit("git commit --no-verify skips the gitleaks pre-commit scan"); return }
		if (a ~ /^--(message|file|author|date|template|reuse-message|reedit-message|fixup|squash|cleanup|trailer|pathspec-from-file)$/) { k++; continue }
		if (a ~ /^-[^-]/) {
			for (m = 2; m <= length(a); m++) {
				c = substr(a, m, 1)
				if (c == "n") { emit("git commit -n is --no-verify: it skips the gitleaks pre-commit scan"); return }
				if (c ~ /[mFCct]/) { if (m == length(a)) k++; break }
				if (c ~ /[Su]/) break
			}
		}
	}
}
function config_check(j,    k, a, unset, npos, first) {
	unset = 0; npos = 0; split("", pos)
	for (k = j + 1; k <= n; k++) {
		a = t[k]
		if (a ~ /^--unset(-all)?$/) { unset = 1; continue }
		if (a ~ /^-/) { if (a ~ /^(-f|--file|--blob|--type|--default|--comment|--value)$/) k++; continue }
		pos[++npos] = a
	}
	first = 1
	if (pos[1] ~ /^(set|unset|get|list|edit)$/) { if (pos[1] == "get" || pos[1] == "list") return; if (pos[1] == "unset") unset = 1; first = 2 }
	if (tolower(pos[first]) != "core.hookspath") return
	if (unset) { emit("this unsets core.hooksPath and switches off the gitleaks pre-commit scan"); return }
	if (npos > first && pos[first + 1] != ".githooks") emit("core.hooksPath must stay .githooks (the gitleaks pre-commit scan)")
}
{ text = text $0 "\n" }
END {
	reason = ""; depth = 0; npending = 0
	split_and_check(text)
	for (p = 1; p <= npending && reason == ""; p++) { depth++; split_and_check(pending[p]) }
	print reason
}')
if [ -n "$reason" ]; then
	block "$reason."
fi
exit 0
