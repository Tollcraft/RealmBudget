#!/usr/bin/env bash
# Deploys costreport and budgetboard to a chain, starting from an empty
# namespace (ROADMAP 2.5a).
#
# The live paths use the deployer's address namespace:
#   gno.land/p/<deployer>/costreport
#   gno.land/r/<deployer>/budgetboard
# The repository keeps gno.land/p/realmbudget/... so `gno test` resolves the
# import locally through gnowork.toml. This script copies both directories to
# a temporary staging tree and rewrites the module paths and imports there.
# Test files are left out of the staged copies.
#
# Re-running is safe: a path that is already live is reported and skipped,
# and the other package still deploys. Public packages are immutable on
# chain, so a changed package needs a new path; this script never pretends
# to update one.
#
# Examples:
#   scripts/deploy.sh --chain-id onyx-1 \
#     --remote https://rpc.onyx.testnets.gno.land:443 --key mykey
#   scripts/deploy.sh --dry-run --deployer g1...
set -eu

chain_id=onyx-1
remote=https://rpc.onyx.testnets.gno.land:443
key=mykey
gas_fee=100000ugnot
gas_wanted=20000000
max_deposit=
deployer=
web=
passphrase_file=
dry_run=0

usage() {
	cat <<'EOF'
usage: scripts/deploy.sh [flags]

Deploys gno/p/costreport and gno/r/budgetboard to a chain. Flags default to
the current testnet (onyx-1) and the key mykey.

  --chain-id <id>           chain ID to sign for (default onyx-1)
  --remote <url>            RPC endpoint (default https://rpc.onyx.testnets.gno.land:443)
  --key <name>              gnokey key that signs and owns the namespace (default mykey)
  --gas-fee <coin>          fee paid per deploy transaction (default 100000ugnot)
  --gas-wanted <n>          gas limit per deploy transaction (default 20000000)
  --max-deposit <coin>      cap the storage deposit (off by default)
  --deployer <g1...>        deployer address when the key is not in this keybase
  --web <url>               gnoweb base URL for the printed board link
  --passphrase-file <path>  read the passphrase from this file as gnokey
                            stdin, for a script or CI run (off by default;
                            this script never opens the file, and each
                            deploy gets a fresh read). Without it the
                            script prompts once per deploy and pipes the
                            answer to gnokey, so the prompt is visible
                            and nothing is written to disk
  --dry-run                 print the commands, change nothing
  -h, --help                print this help
EOF
}

die() {
	echo "deploy.sh: $*" >&2
	exit 2
}

while [ $# -gt 0 ]; do
	case "$1" in
	--chain-id)
		chain_id=${2:?--chain-id needs a value}
		shift
		;;
	--chain-id=*) chain_id=${1#*=} ;;
	--remote)
		remote=${2:?--remote needs a value}
		shift
		;;
	--remote=*) remote=${1#*=} ;;
	--key)
		key=${2:?--key needs a value}
		shift
		;;
	--key=*) key=${1#*=} ;;
	--gas-fee)
		gas_fee=${2:?--gas-fee needs a value}
		shift
		;;
	--gas-fee=*) gas_fee=${1#*=} ;;
	--gas-wanted)
		gas_wanted=${2:?--gas-wanted needs a value}
		shift
		;;
	--gas-wanted=*) gas_wanted=${1#*=} ;;
	--max-deposit)
		max_deposit=${2:?--max-deposit needs a value}
		shift
		;;
	--max-deposit=*) max_deposit=${1#*=} ;;
	--deployer)
		deployer=${2:?--deployer needs a value}
		shift
		;;
	--deployer=*) deployer=${1#*=} ;;
	--web)
		web=${2:?--web needs a value}
		shift
		;;
	--web=*) web=${1#*=} ;;
	--passphrase-file)
		passphrase_file=${2:?--passphrase-file needs a value}
		shift
		;;
	--passphrase-file=*) passphrase_file=${1#*=} ;;
	--dry-run) dry_run=1 ;;
	-h | --help)
		usage
		exit 0
		;;
	*)
		echo "deploy.sh: unknown argument $1" >&2
		usage >&2
		exit 2
		;;
	esac
	shift
done

root=$(cd "$(dirname "$0")/.." && pwd)
package_dir=$root/gno/p/costreport
realm_dir=$root/gno/r/budgetboard
[ -d "$package_dir" ] || die "missing $package_dir"
[ -d "$realm_dir" ] || die "missing $realm_dir"

if [ "$dry_run" = 0 ] || [ -n "$deployer" ]; then
	command -v gnokey >/dev/null 2>&1 ||
		die "gnokey is not on PATH; see AGENTS.md"
fi

# Resolve the deployer address from the signer. The namespace must belong to
# the signing key; --deployer only replaces the lookup for dry runs or for a
# key that lives in another keybase.
if [ -z "$deployer" ]; then
	listed=$(gnokey list 2>&1) || die "gnokey list failed: $listed"
	line=$(printf '%s\n' "$listed" | awk -v name="$key" 'index($0, " " name " (") > 0' | head -n1)
	[ -n "$line" ] || die "key $key is not in this keybase (GNOHOME=${GNOHOME:-default}); pass --deployer if you deploy with a key held elsewhere"
	deployer=$(printf '%s\n' "$line" | sed -E 's/.*addr: (g1[0-9a-z]+).*/\1/')
fi
printf '%s' "$deployer" | grep -Eq '^g1[0-9a-z]{38}$' ||
	die "deployer $deployer is not a g1... address"

pkg_path=gno.land/p/$deployer/costreport
realm_path=gno.land/r/$deployer/budgetboard

stage=$(mktemp -d "${TMPDIR:-/tmp}/realmbudget-deploy.XXXXXX")
trap 'rm -rf "$stage"' EXIT

# copy_prod copies a deploy directory and drops the test files.
copy_prod() {
	mkdir -p "$2"
	cp -R "$1/." "$2/"
	find "$2" -type f \( -name '*_test.gno' -o -name '*_filetest.gno' \) -delete
}

# rewrite_paths points the staged copies at the deployer namespace.
rewrite_paths() {
	find "$1" -type f \( -name '*.gno' -o -name 'gnomod.toml' \) -print0 |
		while IFS= read -r -d '' file; do
			sed -i.bak \
				-e "s#gno\.land/p/realmbudget/#gno.land/p/$deployer/#g" \
				-e "s#gno\.land/r/realmbudget/#gno.land/r/$deployer/#g" "$file"
			rm -f "$file.bak"
		done
}

copy_prod "$package_dir" "$stage/costreport"
copy_prod "$realm_dir" "$stage/budgetboard"
rewrite_paths "$stage"
if grep -Rq 'gno\.land/[pr]/realmbudget/' "$stage"; then
	die "staged tree still has a local module path"
fi

# deploy sends one addpkg. An existing public path cannot be updated, so a
# re-run skips it instead of failing.
deploy() {
	kind=$1
	dir=$2
	path=$3
	args=(maketx addpkg -pkgpath "$path" -pkgdir "$dir"
		-gas-fee "$gas_fee" -gas-wanted "$gas_wanted"
		-chainid "$chain_id" -remote "$remote"
		-insecure-password-stdin)
	[ -z "$max_deposit" ] || args+=(-max-deposit "$max_deposit")

	if [ "$dry_run" = 1 ]; then
		printf '%q ' gnokey "${args[@]}" "$key"
		printf '\n'
		return 0
	fi

	# gnokey reads one passphrase from stdin with -insecure-password-stdin.
	# The script prompts, because gnokey's own prompt goes to stderr and the
	# captured output below would hide it, leaving the deploy waiting without
	# a visible prompt. The passphrase stays in a shell variable and a pipe;
	# it is never written to disk.
	pass=
	if [ -z "$passphrase_file" ]; then
		printf 'Enter passphrase for %s (%s deploy): ' "$key" "$kind" >&2
		IFS= read -rs pass ||
			die "could not read the passphrase; pass --passphrase-file for a non-interactive run"
		printf '\n' >&2
	fi

	set +e
	if [ -n "$passphrase_file" ]; then
		output=$(gnokey "${args[@]}" "$key" <"$passphrase_file" 2>&1)
	else
		output=$(printf '%s\n' "$pass" | gnokey "${args[@]}" "$key" 2>&1)
	fi
	status=$?
	pass=
	set -e
	if [ "$status" -eq 0 ]; then
		printf '%s\n' "$output"
		echo "deploy.sh: deployed $kind $path"
		return 0
	fi
	if printf '%s' "$output" | grep -q 'already exists'; then
		echo "deploy.sh: $kind $path is already live, skipped"
		return 0
	fi
	printf '%s\n' "$output" >&2
	die "$kind deploy failed with exit $status"
}

deploy package "$stage/costreport" "$pkg_path"
deploy realm "$stage/budgetboard" "$realm_path"

if [ "$dry_run" = 1 ]; then
	echo "deploy.sh: dry run, nothing sent"
	echo "package: $pkg_path"
	echo "realm:   $realm_path"
	exit 0
fi

# The render query can race the indexer: a node can still answer package
# not found for a moment after the addpkg lands, while gnoweb already serves
# the board (A22). Retry for up to 45 seconds before failing.
tries=0
while :; do
	rendered=$(gnokey query vm/qrender -data "$realm_path:" -remote "$remote" 2>&1) || rendered=
	if printf '%s' "$rendered" | grep -q 'RealmBudget board'; then
		break
	fi
	tries=$((tries + 1))
	if [ "$tries" -ge 15 ]; then
		# Mainnet parks new code under the inert policy until the gpao oracle
		# enables it, about 920 blocks later (A29). A parked realm is a good
		# deploy, not a failure, so ask the chain for its state before failing.
		meta=$(gnokey query vm/qpkgmeta_json -data "$realm_path" -remote "$remote" 2>&1) || meta=
		if printf '%s' "$meta" | grep -Eq '"status": *"inert"'; then
			echo "deploy.sh: $realm_path is parked and waits for the approvals oracle (about 920 blocks on mainnet)"
			echo "deploy.sh: the deploy succeeded; the realm answers a render query once the oracle enables it"
			break
		fi
		die "the board does not answer a render query after 45s: $rendered"
	fi
	sleep 3
done

if [ -z "$web" ]; then
	case "$remote" in
	*://*)
		scheme=${remote%%://*}
		host=${remote#*://}
		;;
	*)
		scheme=https
		host=$remote
		;;
	esac
	host=${host%%/*}
	host=${host#rpc.}
	web=$scheme://$host
fi

echo
echo "package: $pkg_path"
echo "realm:   $realm_path"
echo "board:   $web/${realm_path#gno.land/}"
