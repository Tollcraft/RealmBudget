#!/usr/bin/env bash
# Measure one third-party realm from its source on a throwaway gnodev.
#
#   ./scripts/third-party-bench.sh tavernledger
#   ./scripts/third-party-bench.sh tavernquests
#   ./scripts/third-party-bench.sh realmproof
#
# The realms in examples/third-party/ are not deployed on onyx-1 or mainnet
# today, so the measurement comes from their source. The script:
#
#   1. clones the realm into /tmp/realmbudget-third-party (once),
#   2. starts gnodev on a temporary key home with a temporary key,
#   3. runs `realmbudget measure` with the matching config,
#   4. writes the report and a publish config for onyx-1.
#
# It never touches a public network. To publish afterwards, put your key name
# in the generated publish.toml and run the command the script prints.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
work=${REALMBUDGET_BENCH_DIR:-/tmp/realmbudget-third-party}

name=${1:-}
case "$name" in
tavernledger)
	repo=https://github.com/xadro23/tavernledger-gno
	clone=$work/tavernledger
	srcdir=$clone
	port=26781
	config=$root/examples/third-party/tavernledger.toml
	;;
tavernquests)
	repo=https://github.com/miftaqun/tavern-quest-board
	clone=$work/tavern-quest-board
	srcdir=$clone/tavernquests
	port=26783
	config=$root/examples/third-party/tavernquests.toml
	;;
realmproof)
	repo=https://github.com/helijunior4545-glitch/RealmProof
	clone=$work/RealmProof
	srcdir=$clone/realms/verification
	port=26782
	config=$root/examples/third-party/realmproof.toml
	;;
*)
	echo "usage: $0 tavernledger|tavernquests|realmproof" >&2
	exit 2
	;;
esac

for tool in git go gnodev gnokey curl; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "third-party-bench.sh: $tool is not on PATH; see the quick start in README.md" >&2
		exit 2
	}
done

if curl -fsS "http://127.0.0.1:$port/status" >/dev/null 2>&1; then
	echo "third-party-bench.sh: port $port already serves a node; stop it first" >&2
	exit 2
fi

mkdir -p "$work"
if [ ! -d "$clone/.git" ]; then
	echo "cloning $repo into $clone"
	git clone --depth 1 "$repo" "$clone"
fi

tmp=$(mktemp -d "${TMPDIR:-/tmp}/realmbudget-bench.XXXXXX")
home=$tmp/home
pass=$tmp/pass
log=$tmp/gnodev.log
pid=
mkdir -p "$home"
printf 'bench-pass\n' >"$pass"
chmod 600 "$pass"

cleanup() {
	if [ -n "$pid" ]; then
		kill "$pid" 2>/dev/null || true
		wait "$pid" 2>/dev/null || true
	fi
	rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

export GNOHOME=$home
printf 'bench-pass\nbench-pass\n' |
	gnokey add -insecure-password-stdin -nobackup benchkey >/dev/null 2>&1

echo "starting gnodev on 127.0.0.1:$port"
gnodev local -home "$home" -no-web -node-rpc-listener 127.0.0.1:"$port" \
	"$srcdir" >"$log" 2>&1 &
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
	echo "third-party-bench.sh: gnodev did not start; last log lines:" >&2
	tail -20 "$log" >&2 || true
	exit 1
fi

# The example config points at the default clone path under
# /tmp/realmbudget-third-party. When the clone lives elsewhere, for example in
# a showcase temp dir, write a copy with realm.dir set to the real source.
config_copy=$tmp/$name.toml
sed "s|^dir = .*|dir = \"$srcdir\"|" "$config" >"$config_copy"
config=$config_copy

report=$work/$name-report.json
echo
echo "measuring $name"
set +e
(cd "$root" && go run ./cmd/realmbudget measure --config "$config" \
	--format text --output "$report" --insecure-password-stdin <"$pass")
code=$?
set -e
if [ "$code" -ne 0 ]; then
	echo "third-party-bench.sh: measure exited $code" >&2
	exit "$code"
fi

board=$(sed -n 's/^path = "\(gno\.land\/r\/.*\)"$/\1/p' "$config" | tail -n1)
publish=$work/$name-publish.toml
cat >"$publish" <<EOF
# Publish the $name measurement to onyx-1.
# Put your key name in node.key, then run the command the bench script printed.

[realm]
path = "$(sed -n 's/^path = "\(gno\.land\/r\/.*\)"$/\1/p' "$config" | head -n1)"
dir = "$srcdir"

[node]
source = "testnet"
remote = "https://rpc.onyx.testnets.gno.land:443"
chain_id = "onyx-1"
key = "mykey"

[board]
path = "$board"
EOF

echo
echo "report:  $report"
echo "publish: $publish"
echo
echo "To publish, set node.key in that file to your funded onyx-1 key and run:"
echo "  go run ./cmd/realmbudget publish --config $publish --report $report --insecure-password-stdin"
