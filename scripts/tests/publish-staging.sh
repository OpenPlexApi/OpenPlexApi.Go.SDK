#!/usr/bin/env bash
set -euo pipefail
workspace=$(mktemp -d)
trap 'rm -rf "$workspace"' EXIT
mkdir -p "$workspace/checkout" "$workspace/runner/candidate-extract/candidate/src"
cp README.md "$workspace/runner/candidate-extract/candidate/README.md"
cp README.md "$workspace/runner/candidate-extract/candidate/src/README.md"
git -C "$workspace/checkout" init -q
git -C "$workspace/checkout" config user.name test
git -C "$workspace/checkout" config user.email test@example.test
printf 'workflow\n' > "$workspace/checkout/workflow.yml"
git -C "$workspace/checkout" add workflow.yml
git -C "$workspace/checkout" commit -qm initial
printf 'module example.test/sdk\n' > "$workspace/runner/candidate-extract/candidate/src/go.mod"
printf 'package sdk\n' > "$workspace/runner/candidate-extract/candidate/src/client.go"
printf 'candidate archive\n' > "$workspace/runner/candidate.tar.gz"
# Mirrors the clean-checkout staging operations; artifacts live outside the checkout.
cd "$workspace/checkout"
git rm -rf --ignore-unmatch :/
cp -a "$workspace/runner/candidate-extract/candidate/src/." .
cmp -- README.md "$workspace/runner/candidate-extract/candidate/src/README.md"
git add -A
test "$(git ls-files | sort)" = $'README.md\nclient.go\ngo.mod'
git diff --cached --name-only --diff-filter=A | grep -Fxq client.go
echo 'Only approved Go module source is staged.'
