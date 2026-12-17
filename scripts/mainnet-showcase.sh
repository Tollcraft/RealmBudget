#!/usr/bin/env bash
# Measure and publish showcase entries to the mainnet budgetboard.
#
# One passphrase prompt (for the gnokey key `mykey`), then seven rows:
#
#   1. the board's own realm, with Publish and three Render paths (4 functions)
#   2. gnoland/blog      Render, measured on mainnet
#   3. gnops/valopers    Render, measured on mainnet
#   4. gov/dao           Render, measured on mainnet
#   5. sys/params        Render, measured on mainnet
#   6. tavernledger      Register, measured from source on a throwaway gnodev
#   7. dev/verification  RegisterEvidence, measured from source on gnodev
#
# Each publish is one transaction of about 0.32 GNOT (0.22 storage deposit plus
# the 0.10 fee). A row replaces the same realm and publisher row, so a second
# run refreshes the same seven rows. A failed measurement is reported and
# skipped; the other entries still go through.
#
# Report files stay in a temporary directory. Run it from anywhere:
#
#   ./scripts/mainnet-showcase.sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

for tool in go gnokey gnodev git curl; do
	command -v "$tool" >/dev/null 2>&1 || {
		echo "mainnet-showcase.sh: $tool is not on PATH; see the quick start in README.md" >&2
		exit 2
	}
done

work=$(mktemp -d "${TMPDIR:-/tmp}/realmbudget-showcase.XXXXXX")
bin=$work/realmbudget
echo "building realmbudget"
go build -o "$bin" ./cmd/realmbudget

pass=
printf 'Enter passphrase for mykey (once, for all mainnet commands): ' >&2
IFS= read -rs pass || {
	echo >&2
	echo "mainnet-showcase.sh: could not read the passphrase" >&2
	exit 2
}
printf '\n' >&2

# gnokey reads one passphrase line per call. Feed enough lines for every call
# in a config. The passphrase stays in a shell variable and a pipe; it is
# never written to disk.
feed() {
	i=0
	while [ "$i" -lt 64 ]; do
		printf '%s\n' "$pass"
		i=$((i + 1))
	done
}

published=0
failed=0

measure_publish() {
	name=$1
	config=$2
	pubconfig=$3
	report=$work/$name.json
	echo
	echo "== $name"
	if feed | "$bin" measure --config "$config" --format text --output "$report" \
		--insecure-password-stdin; then
		:
	else
		echo "mainnet-showcase.sh: measure failed for $name, row skipped" >&2
		failed=$((failed + 1))
		return 0
	fi
	if feed | "$bin" publish --config "$pubconfig" --report "$report" \
		--insecure-password-stdin; then
		published=$((published + 1))
	else
		echo "mainnet-showcase.sh: publish failed for $name" >&2
		failed=$((failed + 1))
	fi
}

publish_report() {
	name=$1
	config=$2
	report=$3
	echo
	echo "== $name (gnodev measurement)"
	if [ ! -f "$report" ]; then
		echo "mainnet-showcase.sh: no report at $report, row skipped" >&2
		failed=$((failed + 1))
		return 0
	fi
	if feed | "$bin" publish --config "$config" --report "$report" \
		--insecure-password-stdin; then
		published=$((published + 1))
	else
		echo "mainnet-showcase.sh: publish failed for $name" >&2
		failed=$((failed + 1))
	fi
}

measure_publish budgetboard mainnet.toml mainnet.toml
measure_publish blog examples/mainnet/blog.toml examples/mainnet/blog.toml
measure_publish valopers examples/mainnet/valopers.toml examples/mainnet/valopers.toml
measure_publish gov-dao examples/mainnet/gov-dao.toml examples/mainnet/gov-dao.toml
measure_publish sys-params examples/mainnet/sys-params.toml examples/mainnet/sys-params.toml

third=$work/third-party
for name in tavernledger realmproof; do
	echo
	echo "== $name (bench on a throwaway gnodev)"
	set +e
	REALMBUDGET_BENCH_DIR=$third "$root/scripts/third-party-bench.sh" "$name"
	code=$?
	set -e
	if [ "$code" -ne 0 ]; then
		echo "mainnet-showcase.sh: third-party-bench.sh $name exited $code, row skipped" >&2
		failed=$((failed + 1))
		continue
	fi
	publish_report "$name" "examples/mainnet/publish-$name.toml" "$third/$name-report.json"
done

pass=
echo
echo "done: $published published, $failed skipped or failed"
echo "reports: $work"
echo "board:   https://gno.land/r/g12z38247rp6acgmyfzd20lqxn0ja8w0ggzztxa2/budgetboard"
[ "$failed" -eq 0 ]
