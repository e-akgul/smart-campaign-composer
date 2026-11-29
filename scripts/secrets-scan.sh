#!/bin/sh
# Secret scan with gitleaks (R51b, D18): the whole git history, and every file
# that could be committed now (tracked, or untracked and not ignored),
# ai-sessions/ included. Ignored files such as .env are never read. Findings
# are redacted. Needs only Docker. Used by `make secrets-scan` and the CI.
set -eu

image=ghcr.io/gitleaks/gitleaks:v8.30.1@sha256:c00b6bd0aeb3071cbcb79009cb16a60dd9e0a7c60e2be9ab65d25e6bc8abbb7f

root=$(git rev-parse --show-toplevel)
cd "$root"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT INT TERM

echo "== gitleaks: git history ($(git rev-list --count --all) commits)"
docker run --rm --network none -v "$root:/repo:ro" "$image" \
	git /repo --redact --no-banner --no-color --verbose

echo "== gitleaks: files that could be committed (tracked and untracked, not ignored)"
git ls-files -z -c -o --exclude-standard |
	xargs -0 sh -c 'for f do [ -f "$f" ] && printf "%s\0" "$f"; done; exit 0' sh |
	tar -c -f - --null -T - | tar -x -f - -C "$work"
echo "$(find "$work" -type f | wc -l | tr -d ' ') files"
docker run --rm --network none -v "$work:/scan:ro" "$image" \
	dir /scan --redact --no-banner --no-color --verbose
