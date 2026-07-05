#!/usr/bin/env bash
# Receipts for: Designing a Modular Monolith in Go
# https://daveamit.com/posts/2026-02-13-modular-monolith/
set -uo pipefail
cd "$(dirname "$0")/modmono"

step() { printf '\n\033[1m== %s ==\033[0m\n' "$1"; }
fail() { printf '\033[31mASSERTION FAILED: %s\033[0m\n' "$1" >&2; exit 1; }
# expect <label> <needle> <haystack>: fail unless haystack contains needle.
expect() { [[ "$3" == *"$2"* ]] || fail "$1: expected to find: $2"; echo "[ok] $1"; }
cleanup() { rm -f internal/billing/violation.go; }
trap cleanup EXIT

step "0. The skeleton runs: order 43 makes billing panic, the bus recovers, order 44 is still invoiced"
out=$(go run ./cmd/service 2>&1); rc=$?
echo "$out"
echo "exit: $rc"
[[ $rc -eq 0 ]] || fail "service must exit 0"
expect "order 42 invoiced" "invoice created for order 42 (120)" "$out"
expect "panic was recovered and logged" "bus: handler panic recovered: billing exploded on suspiciously large amount" "$out"
expect "later order 44 invoiced" "invoice created for order 44 (80)" "$out"
[[ "$out" != *"invoice created for order 43"* ]] || fail "order 43 must not have an invoice"
echo "[ok] no invoice for order 43 (the order was stored, billing panicked, nothing retried)"
expect "survival line only after order 44" "service still alive after handler panic: order 44 invoiced" "$out"

step "1. billing imports orders directly — does ANYTHING stop it?"
cp violations/direct-import.go.txt internal/billing/violation.go
go build ./... && echo "go build: PASS (no complaint)" || fail "go build should pass"
go vet ./... && echo "go vet:   PASS (no complaint)" || fail "go vet should pass"
echo "--- billing's dependency graph now contains:"
deps=$(go list -deps ./internal/billing | grep internal/orders)
echo "$deps"
expect "billing depends on orders" "example.com/modmono/internal/orders" "$deps"

step "2. ...but the boundary test catches it (this is the architecture, executable)"
out=$(go test -count=1 ./internal/app/ 2>&1); rc=$?
echo "$out" | grep -E "FAIL|boundary"
[[ $rc -ne 0 ]] || fail "boundary test should fail with the violation in place"
expect "boundary test names the file" "internal/billing/violation.go imports example.com/modmono/internal/orders" "$out"
rm internal/billing/violation.go
echo "--- violation removed:"
go test -count=1 ./internal/app/ || fail "boundary test should pass on the clean tree"

step "3. A nested internal/ walls off orders' private parts (here: its store) at the toolchain level"
echo "(this does NOT stop billing importing orders itself, as step 1 showed)"
cp violations/nested-internal.go.txt internal/billing/violation.go
out=$(go build ./... 2>&1); rc=$?
rm internal/billing/violation.go
echo "$out"
[[ $rc -ne 0 ]] || fail "build should have failed"
expect "nested internal/ blocked" "internal/billing/violation.go:3:8: use of internal package example.com/modmono/internal/orders/internal/store not allowed" "$out"

step "4. Clean again"
go build ./... && go vet ./... && go test -count=1 ./... && echo "all green" || fail "clean tree must be green"
