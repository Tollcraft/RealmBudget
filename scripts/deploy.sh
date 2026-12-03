#!/usr/bin/env bash
# Deploys costreport then budgetboard to the configured chain.
# Must be idempotent: one command from nothing to live packages (ROADMAP 2.5).
#
# TODO(ROADMAP 2.5): read the chain ID, remote and deployer address, substitute
# <DEPLOYER_ADDR> in gnomod.toml, run gnokey maketx addpkg for the package and
# then the realm, and print the deployed paths.
set -eu

echo "deploy.sh: not implemented yet (ROADMAP 2.5)" >&2
exit 1
