#!/usr/bin/env bash
# The local check. It runs every check of the repository and prints one
# verdict on its last line. Run it in the repository root:
#
#   bash scripts/precommit.sh

set -uo pipefail
cd "$(dirname "$0")/.."

failed=()

step() {
  local name=$1
  shift
  echo "== $name"
  if ! "$@"; then
    failed+=("$name")
  fi
}

gofmt_clean() {
  local files
  files=$(gofmt -l cmd internal highlight tutorials)
  if [ -n "$files" ]; then
    echo "gofmt would change:"
    echo "$files"
    return 1
  fi
}

step gofmt gofmt_clean
step "go vet" go vet ./cmd/... ./internal/...
step "go test" go test ./cmd/... ./internal/...
# highlight/ and tutorials/ are modules of their own, so that transit and the
# drivers stay out of the root go.mod (D11, D6).
step "go vet highlight" go -C highlight vet ./...
step "go test highlight" go -C highlight test ./...
step "go vet tutorials" go -C tutorials vet ./...
step "go test tutorials" go -C tutorials test ./...
step "node test" node --test "src/lib/*.test.mjs"
step prettier pnpm exec prettier --check .
step "astro check" pnpm exec astro check
step build pnpm --silent run build
step "check dist" node scripts/check-dist.mjs

echo
if [ ${#failed[@]} -eq 0 ]; then
  echo "PASS"
else
  echo "FAIL: ${failed[*]}"
  exit 1
fi
