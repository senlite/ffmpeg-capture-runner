#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Runs every repository guard. Used by .github/workflows/guards.yml.
set -eu
cd "$(dirname "$0")/.."
export CGO_ENABLED=0
go run ./scripts/checkguards
