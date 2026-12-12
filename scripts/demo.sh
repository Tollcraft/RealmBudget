#!/usr/bin/env bash
# End-to-end run behind the demo video (ROADMAP 3.3).
#
# Stages:
#   1. toolchain versions
#   2. build, vet and the test suite
#   3. a lint finding on the bad sample, and the exit code that stops CI
#   4. the local chain loop: throwaway gnodev, deploy, measure, budget gate
#
# The live publish is not here: it needs a funded key and a public network, and
# it is the part of the video that runs against the deployed board. Everything
# below runs on your machine with no X.
#
#   ./scripts/demo.sh
#   REALMBUDGET_PORT=26792 ./scripts/demo.sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

step() {
	printf '\n==> %s\n' "$1"
}

step "1/4 toolchain"
./scripts/check-env.sh

step "2/4 build, vet and tests"
go build ./...
go vet ./...
go test ./...

step "3/4 lint catches the bad sample"
set +e
go run ./cmd/realmbudget lint --config examples/realmbudget.toml examples/sample-realm-bad
lint_code=$?
set -e
if [ "$lint_code" -eq 1 ]; then
	printf 'lint exited 1, as it should: findings at or above fail_on stop CI.\n'
else
	printf 'lint exited %s, want 1: the bad sample should fail the gate.\n' "$lint_code" >&2
	exit 1
fi

step "4/4 local chain: deploy, measure, budget gate"
./scripts/local-check.sh

printf '\nDemo finished. The next step is the same check with node.source = "testnet" and the deployed board as realm.path.\n'
