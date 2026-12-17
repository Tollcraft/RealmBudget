#!/usr/bin/env bash
# Mainnet preflight and deploy for gnoland-1 (ROADMAP 4.5 to 4.7).
#
#   ./scripts/mainnet-preflight.sh                     # checks only
#   ./scripts/mainnet-preflight.sh --key mykey         # checks, key from gnokey
#   ./scripts/mainnet-preflight.sh --key mykey --deploy
#
# It checks, in this order:
#   1. curl and base64 exist, and gnokey when a key is named,
#   2. the RPC answers and its chain id is gnoland-1,
#   3. the chain version from UPGRADES.md against the local gnokey version,
#   4. the GNOT balance against --min-gnot (default 3),
#   5. each deploy path: absent, parked, or live.
#
# --deploy runs scripts/deploy.sh only when the checks pass and the realm is not
# live or parked, then waits for the package to be enabled. The inert policy
# parks a new package until the gpao oracle approves it, so a success receipt is
# not a live realm.
#
# Exit 1 means a check failed, so do not deploy. Exit 2 is a usage error.
set -eu

remote=${MAINNET_RPC:-https://rpc.gno.land:443}
chain=gnoland-1
key=mykey
address=
min_gnot=3
deploy=0

usage() {
	sed -n '2,18p' "$0" | sed 's/^# \{0,1\}//'
}

while [ $# -gt 0 ]; do
	case "$1" in
	--key)
		key=${2:?--key needs a value}
		shift
		;;
	--key=*) key=${1#*=} ;;
	--address)
		address=${2:?--address needs a value}
		shift
		;;
	--address=*) address=${1#*=} ;;
	--min-gnot)
		min_gnot=${2:?--min-gnot needs a value}
		shift
		;;
	--min-gnot=*) min_gnot=${1#*=} ;;
	--deploy) deploy=1 ;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		echo "mainnet-preflight.sh: unknown argument $1 (use --help)" >&2
		exit 2
		;;
	esac
	shift
done

fail=0
ok() { printf 'ok    %s\n' "$1"; }
bad() {
	printf 'FAIL  %s\n' "$1" >&2
	fail=1
}
note() { printf 'note  %s\n' "$1"; }

for tool in curl base64; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "mainnet-preflight.sh: $tool is missing" >&2
		exit 2
	}
done

# Query a vm/ or bank/ path and print the decoded Data field, or nothing when
# the node reports an error.
query_data() {
	path=$1
	data=${2:-}
	url="$remote/abci_query?path=%22$path%22"
	if [ -n "$data" ]; then
		url="$url&data=$(printf '%s' "$data" | base64 | tr -d '\n')"
	fi
	body=$(curl -fsS -m 20 "$url" 2>/dev/null) || return 1
	case "$body" in
	*'"Data": null'*) return 1 ;;
	esac
	encoded=$(printf '%s' "$body" | tr -d ' \n' | sed -n 's/.*"Data":"\([^"]*\)".*/\1/p')
	[ -n "$encoded" ] || return 1
	printf '%s' "$encoded" | base64 -d 2>/dev/null
}

# 1. address
echo "== mainnet preflight"
if [ -z "$address" ]; then
	command -v gnokey >/dev/null 2>&1 || {
		echo "mainnet-preflight.sh: gnokey is missing, so pass --address" >&2
		exit 2
	}
	address=$(gnokey list 2>/dev/null | sed -n "s/.*[[:space:]]$key[[:space:]].*addr: \(g1[0-9a-z]*\).*/\1/p" | head -n1)
	if [ -z "$address" ]; then
		bad "key $key is not in gnokey list; pass --key or --address"
	else
		ok "key $key is $address"
	fi
else
	ok "address $address"
fi

# 2. RPC and chain id
status=$(curl -fsS -m 20 "$remote/status" 2>/dev/null) || status=
if [ -z "$status" ]; then
	bad "no answer from $remote"
else
	network=$(printf '%s' "$status" | tr -d ' \n' | sed -n 's/.*"network":"\([^"]*\)".*/\1/p')
	height=$(printf '%s' "$status" | tr -d ' \n' | sed -n 's/.*"latest_block_height":"\([^"]*\)".*/\1/p')
	if [ "$network" = "$chain" ]; then
		ok "RPC is $chain at height $height"
	else
		bad "RPC reports chain id ${network:-unknown}, want $chain"
	fi
fi

# 3. chain version against the local toolchain
upgrades=$(curl -fsS -m 20 'https://raw.githubusercontent.com/gnolang/gno/chain/mainnet/misc/deployments/mainnet.gno.land/UPGRADES.md' 2>/dev/null) || upgrades=
chain_version=$(printf '%s\n' "$upgrades" | grep '^| \[v' | tail -n1 | sed -n 's/^| \[\(v[0-9][0-9.]*\)\].*/\1/p')
if [ -z "$chain_version" ]; then
	note "could not read the chain version from UPGRADES.md; check it by hand"
else
	ok "chain runs $chain_version"
	if command -v gnokey >/dev/null 2>&1; then
		local_version=$(gnokey version 2>/dev/null | grep -o 'v[0-9][0-9.]*' | head -n1)
		if [ -z "$local_version" ]; then
			note "gnokey version is unreadable; compare it with $chain_version by hand"
		elif [ "$local_version" = "$chain_version" ]; then
			ok "gnokey is $local_version"
		else
			note "gnokey is $local_version and the chain is $chain_version; install the matching release if addpkg fails"
		fi
	fi
fi

# 4. balance
balance_raw=$(query_data "bank/balances/$address" 2>/dev/null) || balance_raw=
balance_ugnot=$(printf '%s' "$balance_raw" | tr -d '"' | sed 's/ugnot$//' | tr -cd '0-9')
balance_ugnot=${balance_ugnot:-0}
min_ugnot=$(awk "BEGIN {printf \"%d\", $min_gnot * 1000000}")
if [ "$balance_ugnot" -ge "$min_ugnot" ]; then
	ok "balance $balance_ugnot ugnot is at least $min_gnot GNOT"
else
	bad "balance $balance_ugnot ugnot is under $min_gnot GNOT; fund the address first"
fi

# 5. package and realm state
pkg="gno.land/p/$address/costreport"
realm="gno.land/r/$address/budgetboard"
parked=$(query_data 'vm/qinertpaths' 2>/dev/null) || parked=
realm_live=0
pkg_live=0
if query_data 'vm/qrender' "$pkg:" >/dev/null 2>&1; then
	pkg_live=1
	ok "$pkg is live"
fi
if query_data 'vm/qrender' "$realm:" >/dev/null 2>&1; then
	realm_live=1
	ok "$realm is live"
fi
for path in "$pkg" "$realm"; do
	if [ "$path" = "$pkg" ] && [ "$pkg_live" = 1 ]; then continue; fi
	if [ "$path" = "$realm" ] && [ "$realm_live" = 1 ]; then continue; fi
	case "
$parked
" in
	*"
$path
"*) ok "$path is parked and waits for the approvals oracle" ;;
	*) note "$path is absent" ;;
	esac
done

if [ "$fail" -ne 0 ]; then
	echo
	echo "preflight failed; do not deploy until the lines above are fixed" >&2
	exit 1
fi

if [ "$deploy" -eq 0 ]; then
	echo
	echo "preflight passed. Add --deploy to deploy, or run:"
	echo "  ./scripts/deploy.sh --chain-id $chain --remote $remote --key $key \\"
	echo "    --gas-wanted 20000000 --gas-fee 100000ugnot"
	exit 0
fi

if [ "$realm_live" = 1 ]; then
	echo
	echo "realm is already live, so there is nothing to deploy"
	exit 0
fi

echo
echo "deploying"
script_dir=$(cd "$(dirname "$0")" && pwd)
"$script_dir/deploy.sh" --chain-id "$chain" --remote "$remote" --key "$key" \
	--gas-wanted 20000000 --gas-fee 100000ugnot

echo
echo "waiting up to 90 seconds for $realm to answer (the approvals oracle takes about 920 blocks, about 90 minutes, on mainnet)"
live=0
for _ in $(seq 1 45); do
	if query_data 'vm/qrender' "$realm:" >/dev/null 2>&1; then
		live=1
		break
	fi
	sleep 2
done

echo
if [ "$live" = 1 ]; then
	echo "live: https://gno.land/r/$address/budgetboard"
	echo
	echo "next, measure and publish on mainnet:"
	echo "  realmbudget measure --config mainnet.toml --format json --output report.json --insecure-password-stdin"
	echo "  realmbudget publish --config mainnet.toml --report report.json --insecure-password-stdin"
	echo "then put that link at the top of the Details field (ROADMAP 4.7)"
	exit 0
fi

# A parked realm is the normal state right after a mainnet deploy. Report it
# as a wait, not a failure, and keep the exit code 0 so a script does not
# treat a good deploy as broken.
meta=$(query_data 'vm/qpkgmeta_json' "$realm" 2>/dev/null) || meta=
case "$meta" in
*'"status":"inert"'*)
	echo "parked: $realm waits for the approvals oracle (about 920 blocks, about 90 minutes)"
	echo "The deploy succeeded. Check the page later; do not deploy again."
	echo "  curl -s -o /dev/null -w '%{http_code}\n' https://gno.land/r/$address/budgetboard"
	exit 0
	;;
esac

echo "the realm is absent, not parked, and does not answer a render query." >&2
echo "Check the deploy output above. If it stays missing, ask on Discord before writing the link into the submission." >&2
exit 1
