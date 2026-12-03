#!/usr/bin/env bash
# Prints the toolchain versions and fails if a required tool is missing.
# ROADMAP 0.2. The command forms below are [Unverified] until run.
set -u

status=0

check() {
	name=$1
	shift
	if ! command -v "$name" >/dev/null 2>&1; then
		printf '%-8s missing\n' "$name"
		status=1
		return
	fi
	line=$("$@" 2>&1 | head -n 1)
	printf '%-8s %s\n' "$name" "$line"
}

check go go version
check gno gno version
check gnokey gnokey version

# gnodev has no version flag, so report presence only.
if command -v gnodev >/dev/null 2>&1; then
	printf '%-8s %s\n' gnodev "present (no version flag)"
else
	printf '%-8s missing\n' gnodev
	status=1
fi

if [ "$status" -ne 0 ]; then
	echo "missing tools; see AGENTS.md for install instructions" >&2
fi

exit "$status"
