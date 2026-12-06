#!/usr/bin/env bash
# Measures the budgetboard's own Publish at several function counts, so
# MaxFunctions is set from gas evidence instead of a guess (ROADMAP 2.7).
#
# Starts a throwaway gnodev, deploys both packages, then runs `check` against
# Publish at 1, 8 and 16 functions, the sizes the current cap allows. Nothing
# touches a public network.
#
# The tail of the curve that set the cap was measured on 2026-12-06 before the
# cap was lowered, when 32, 48 and 64 functions were still accepted: 27,994,158,
# 40,344,645 and 52,696,422 gas, against 15,644,829 for 16. Those numbers are in
# docs/assumptions.md A25. With MaxFunctions at 16 a larger entry is refused
# before it does any work, so it no longer measures. See ROADMAP 2.10: the
# refusal comes back as a string, so `check` currently counts it as a pass.
#
#   ./scripts/measure-cap.sh
#   REALMBUDGET_PORT=26792 ./scripts/measure-cap.sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
port=${REALMBUDGET_PORT:-26915}
tmp=$(mktemp -d "${TMPDIR:-/tmp}/realmbudget-cap.XXXXXX")
home=$tmp/home
pass=$tmp/pass
pid=
mkdir -p "$home"
printf 'cap-pass\n' >"$pass"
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
		echo "measure-cap.sh: $tool is not on PATH; see the quick start" >&2
		exit 2
	}
done

if curl -fsS "http://127.0.0.1:$port/status" >/dev/null 2>&1; then
	echo "measure-cap.sh: port $port already serves a node; set REALMBUDGET_PORT" >&2
	exit 2
fi

export GNOHOME=$home
printf 'cap-pass\ncap-pass\n' |
	gnokey add -insecure-password-stdin -nobackup capkey >/dev/null 2>&1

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
if [ "$ready" != 1 ] || ! kill -0 "$pid" 2>/dev/null; then
	echo "measure-cap.sh: gnodev did not start; last log lines:" >&2
	tail -20 "$tmp/gnodev.log" >&2 || true
	exit 1
fi

"$root/scripts/deploy.sh" --chain-id dev --remote "http://127.0.0.1:$port" \
	--key capkey --passphrase-file "$pass"

addr=$(gnokey list | sed -n 's/.*capkey.*addr: \(g1[0-9a-z]*\).*/\1/p' | head -n1)
hash=sha256:$(printf 'b%.0s' $(seq 1 64))

# funcs builds n valid "Name:gas:max:status" records, semicolon separated, the
# same wire form costreport.ParseFuncs and publish.Build use (D6).
funcs() {
	n=$1
	out=
	for i in $(seq 1 "$n"); do
		record="Fn$i:100000:150000:pass"
		if [ -n "$out" ]; then
			out=$out";"$record
		else
			out=$record
		fi
	done
	printf '%s' "$out"
}

config() {
	name=$1
	n=$2
	cat >"$tmp/$name.toml" <<EOF
[realm]
path = "gno.land/r/$addr/budgetboard"
dir = "gno/r/budgetboard"

[node]
source = "gnodev"
remote = "http://127.0.0.1:$port"
chain_id = "dev"
key = "capkey"

[[call]]
name = "$name"
func = "Publish"
args = ["gno.land/r/demo/counter", "0.1.0", "gnodev", "$(funcs "$n")", "0", "0", "$hash"]
max_gas = 20000000

[lint]
fail_on = "never"
EOF
	printf '%s' "$tmp/$name.toml"
}

echo
for n in 1 8 16; do
	cfg=$(config "Publish$n" "$n")
	set +e
	(cd "$root" && go run ./cmd/realmbudget check --config "$cfg" \
		--format json --insecure-password-stdin <"$pass") >"$tmp/out$n.json" 2>"$tmp/err$n"
	code=$?
	set -e
	echo "--- $n functions, check exit=$code"
	grep -o '"error":"[^"]*"\|"gas":[0-9]*,"max_gas":[0-9]*,"status":"[a-z]*"' \
		"$tmp/out$n.json" || cat "$tmp/out$n.json" "$tmp/err$n"
done

echo "measure-cap.sh: done"
