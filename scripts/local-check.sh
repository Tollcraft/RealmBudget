#!/usr/bin/env bash
# Clean-checkout end to end check (ROADMAP 3.1).
#
# Starts a throwaway gnodev on a temporary key home, creates a temporary key,
# deploys costreport and budgetboard with scripts/deploy.sh, then runs `check`
# against the board's own Publish. Nothing touches a public network.
#
#   ./scripts/local-check.sh
#   REALMBUDGET_PORT=26792 ./scripts/local-check.sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
port=${REALMBUDGET_PORT:-26790}
tmp=$(mktemp -d "${TMPDIR:-/tmp}/realmbudget-quickstart.XXXXXX")
home=$tmp/home
pass=$tmp/pass
pid=
mkdir -p "$home"
printf 'quickstart-pass\n' >"$pass"
chmod 600 "$pass"

cleanup() {
	if [ -n "$pid" ]; then
		kill "$pid" 2>/dev/null || true
		wait "$pid" 2>/dev/null || true
	fi
	rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

for tool in go gnokey gnodev curl; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "local-check.sh: $tool is not on PATH; see the quick start" >&2
		exit 2
	}
done

if curl -fsS "http://127.0.0.1:$port/status" >/dev/null 2>&1; then
	echo "local-check.sh: port $port already serves a node; set REALMBUDGET_PORT" >&2
	exit 2
fi

export GNOHOME=$home
printf 'quickstart-pass\nquickstart-pass\n' |
	gnokey add -insecure-password-stdin -nobackup quickstart >/dev/null 2>&1

echo "starting gnodev on 127.0.0.1:$port"
gnodev local -home "$home" -no-web -node-rpc-listener 127.0.0.1:"$port" \
	"$root/testdata/live-realm" >"$tmp/gnodev.log" 2>&1 &
pid=$!

ready=0
for _ in $(seq 1 45); do
	if curl -fsS "http://127.0.0.1:$port/status" >/dev/null 2>&1; then
		ready=1
		break
	fi
	sleep 1
done
if [ "$ready" != 1 ]; then
	echo "local-check.sh: gnodev did not start; last log lines:" >&2
	tail -20 "$tmp/gnodev.log" >&2 || true
	exit 1
fi

"$root/scripts/deploy.sh" --chain-id dev --remote "http://127.0.0.1:$port" \
	--key quickstart --passphrase-file "$pass"

addr=$(gnokey list | sed -n 's/.*quickstart.*addr: \(g1[0-9a-z]*\).*/\1/p' | head -n1)
if [ -z "$addr" ]; then
	echo "local-check.sh: could not read the quickstart address" >&2
	exit 1
fi
hash=sha256:$(printf 'a%.0s' $(seq 1 64))

cat >"$tmp/live.toml" <<EOF
[realm]
path = "gno.land/r/$addr/budgetboard"
dir = "gno/r/budgetboard"

[node]
source = "gnodev"
remote = "http://127.0.0.1:$port"
chain_id = "dev"
key = "quickstart"

[[call]]
name = "Publish"
func = "Publish"
args = ["gno.land/r/demo/counter", "0.1.0", "onyx-1", "Increment:1678077:1700000:pass", "0", "0", "$hash"]
max_gas = 20000000

[lint]
fail_on = "never"

[board]
path = "gno.land/r/$addr/budgetboard"
EOF

echo
echo "checking the board's own Publish"
(cd "$root" && go run ./cmd/realmbudget check --config "$tmp/live.toml" \
	--format json --insecure-password-stdin <"$pass")
echo "local-check.sh: passed"
