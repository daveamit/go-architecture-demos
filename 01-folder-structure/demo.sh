#!/usr/bin/env bash
# Receipts for: How to structure Go projects (practical conventions, not rules)
# https://daveamit.com/posts/2026-02-13-go-folder-structure/
set -uo pipefail
cd "$(dirname "$0")"

step() { printf '\n\033[1m== %s ==\033[0m\n' "$1"; }
fail() { printf '\033[31mASSERTION FAILED: %s\033[0m\n' "$1" >&2; exit 1; }
# expect <label> <needle> <haystack>: fail unless haystack contains needle.
expect() { [[ "$3" == *"$2"* ]] || fail "$1: expected to find: $2"; echo "[ok] $1"; }
# expect_not <label> <needle> <haystack>: fail if haystack contains needle.
expect_not() { [[ "$3" != *"$2"* ]] || fail "$1: did not expect: $2"; echo "[ok] $1"; }

cleanup() { rm -rf myapp/other myapp/test/unguarded_test.go; }
trap cleanup EXIT

step "0. Clean tree builds and tests pass"
(cd myapp && go build ./... && go test ./...) || fail "clean tree must build and test"

step "1. Another module cannot import internal/ — the go command blocks it"
out=$(cd othermod-blocked && go build ./... 2>&1); rc=$?
echo "$out"
[[ $rc -ne 0 ]] || fail "build should have failed"
expect "internal/ blocked across modules" \
  "main.go:6:2: use of internal package example.com/myapp/internal/user not allowed" "$out"

step "2. The rule is directory-based: a nested internal/ blocks YOUR OWN module too"
mkdir -p myapp/other
cp myapp/violations/nested-internal.go.txt myapp/other/other.go
out=$(cd myapp && go build ./... 2>&1); rc=$?
rm -rf myapp/other
echo "$out"
[[ $rc -ne 0 ]] || fail "build should have failed"
expect "nested internal/ blocked in same module" \
  "other/other.go:3:8: use of internal package example.com/myapp/sub/internal/deep not allowed" "$out"

step "3. pkg/ is NOT enforced: another module imports myapp/pkg/retry and it builds"
out=$(cd othermod-allowed && go build ./... 2>&1); rc=$?
echo "(go build printed ${out:-nothing})"
echo "build exit code: $rc"
[[ $rc -eq 0 ]] || fail "importing pkg/retry from another module must build (exit $rc)"
echo "[ok] pkg/ import allowed (real exit status 0)"
out=$(cd othermod-allowed && go run . 2>&1)
echo "$out"
expect "pkg/retry actually ran from the other module" "retry.Do from another module: <nil>" "$out"

step "4. A package main cannot be imported (toolchain rule, separate from internal/)"
mkdir -p myapp/other
cp myapp/violations/import-main.go.txt myapp/other/other.go
out=$(cd myapp && go build ./... 2>&1); rc=$?
rm -rf myapp/other
echo "$out"
[[ $rc -ne 0 ]] || fail "build should have failed"
expect "package main not importable" "is a program, not an importable package" "$out"

step "5. go test ./... RUNS a top-level test/ directory (no special treatment)"
cp myapp/violations/unguarded_test.go.txt myapp/test/unguarded_test.go
out=$(cd myapp && go test -count=1 ./... 2>&1)
rm myapp/test/unguarded_test.go
echo "$out"
expect "test/ ran by default" "ok  	example.com/myapp/test" "$out"

step "6. With //go:build integration, test/ drops out of the default run"
echo "--- go list ./...  (default)"
default_list=$(cd myapp && go list ./...)
echo "$default_list"
echo "--- go list -tags integration ./..."
tagged_list=$(cd myapp && go list -tags integration ./...)
echo "$tagged_list"
expect_not "test/ absent from default package list" "example.com/myapp/test" "$default_list"
expect "test/ present with -tags integration" "example.com/myapp/test" "$tagged_list"
echo "--- go test -count=1 ./...  (default)"
out=$(cd myapp && go test -count=1 ./... 2>&1)
echo "$out"
expect_not "test/ not run by default" "example.com/myapp/test" "$out"
echo "--- and opts back in with -tags integration:"
out=$(cd myapp && go test -count=1 -tags integration ./test/ 2>&1)
echo "$out"
expect "test/ runs with -tags integration" "ok  	example.com/myapp/test" "$out"

step "7. Example functions: only the one with an // Output: comment actually RUNS"
echo "--- the two examples in the source (ExampleDo panics, has no // Output: comment):"
src=$(grep -nE 'func Example|panic\(|// Output:' myapp/pkg/retry/example_test.go)
echo "$src"
expect "ExampleDo exists and panics" 'func ExampleDo()' "$src"
expect "ExampleDo panics" 'panic("this example is broken' "$src"
echo "--- go test -list 'Example.*'  (only examples with // Output: are registered to run):"
listed=$(cd myapp && go test -list 'Example.*' ./pkg/retry/ 2>&1)
echo "$listed"
grep -qx 'ExampleDo_verified' <<<"$listed" || fail "ExampleDo_verified should be listed"
! grep -qx 'ExampleDo' <<<"$listed" || fail "ExampleDo should not be listed"
echo "[ok] only ExampleDo_verified is registered"
echo "--- go test -v  (full output):"
out=$(cd myapp && go test -count=1 -v -run '^Example' ./pkg/retry/ 2>&1); rc=$?
echo "$out"
echo "exit code: $rc"
[[ $rc -eq 0 ]] || fail "package must pass even though ExampleDo panics"
grep -qx '=== RUN   ExampleDo_verified' <<<"$out" || fail "ExampleDo_verified should have run"
! grep -qE '^=== RUN   ExampleDo$' <<<"$out" || fail "ExampleDo should never run"
echo "[ok] ExampleDo_verified ran; ExampleDo (compiled, never executed) did not, and the package still passes"
