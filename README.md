# go-architecture-demos

Runnable demos for the **Go Architecture** series on [daveamit.com](https://daveamit.com):

1. [How to structure Go projects (practical conventions, not rules)](https://daveamit.com/posts/2026-02-13-go-folder-structure/) → [`01-folder-structure/`](01-folder-structure/)
2. [Designing a Modular Monolith in Go](https://daveamit.com/posts/2026-02-13-modular-monolith/) → [`02-modular-monolith/`](02-modular-monolith/)

The code here reproduces what the posts say the Go toolchain does and doesn't enforce.

## What is and isn't here

`01-folder-structure/myapp` is the **minimal tree that reproduces the two
loader errors** (`internal/` across modules, and a nested `internal/` inside
one module). It is not the full reference layout from the video. There is no
`internal/transport`, `migrations/` or `Dockerfile`, and `cmd/myapp/main.go`
is a one-line `Println`, not the `run()` pattern. The `run()` pattern is in
`02-modular-monolith/modmono/cmd/service/main.go`.

## Part 1 and the video chapters

| Folder / file | Video chapter |
|---|---|
| `myapp/`, `othermod-blocked/`, `myapp/violations/nested-internal.go.txt` | Scene 3: `internal/` — The Only One With Teeth (Two Receipts) |
| `othermod-allowed/` (imports `pkg/retry`, builds) | Scene 4: `pkg/` — Honest About the Fake One, and Scene 5: The Asymmetry — Only One Arrow Is Real |
| `myapp/violations/import-main.go.txt` (`package main` is not importable) | Scene 6: `cmd/` — The Thin `main` |
| `myapp/test/`, `myapp/pkg/retry/example_test.go` | Scene 9: What's Next ("more demos on tests") |
| `02-modular-monolith/` | Part 2 (next video), Designing a Modular Monolith |

## Run it

Needs Go (written on Go 1.26.4, also verified on Go 1.27.4). Each script
prints the toolchain output and exits non-zero if an expected line is missing.

```bash
./01-folder-structure/demo.sh   # part 1
./02-modular-monolith/demo.sh   # part 2
```

What part 1 asserts:

- another module importing `myapp/internal/user` fails with `use of internal package ... not allowed`
- `other/` inside `myapp` importing `sub/internal/deep` fails with the same error
- another module importing `myapp/pkg/retry` builds with exit 0 (`pkg/` is not enforced)
- importing a `package main` fails with `is a program, not an importable package`
- `go test ./...` runs a top-level `test/` directory, and with `//go:build integration` it drops out of `go list` and the default test run
- an `Example` function without `// Output:` is never run, even though it panics, and the package passes

What part 2 asserts:

- a handler that panics is recovered and logged by the bus, and a later order (44) is still invoiced
- `billing` importing `orders` directly passes `go build` and `go vet`
- the boundary test fails on that import, and passes once it is removed
- importing `orders/internal/store` from `billing` is blocked by the `go` command

## Part 2 notes

`modmono` is one Go module (one `go.mod`) with a package per domain
(`orders`, `billing`), a composition root in `internal/app`, and a small typed,
synchronous event bus.

- **Bus panics.** `bus.Publish` recovers a panicking handler and logs it with
  `log.Printf`. Nothing is retried, queued or reported anywhere else. In the demo,
  order 43's invoice handler panics, no invoice is printed for it, and the later
  order 44 is still invoiced (the demo asserts both). Whether order 43 was stored is
  not asserted.
- **Boundary test.** `internal/app/boundaries_test.go` does two checks, for
  `billing` and `orders` only:
  - it parses the imports of every `.go` file under `internal/billing` and
    `internal/orders` (including `_test.go` files and files behind build tags;
    `testdata` and `_`/`.` directories are skipped, as the `go` command does)
    and fails if one imports the other. The match is on whole path segments, so
    `internal/ordersx` is not flagged.
  - it runs `go list -deps -test` on each and fails if the other appears anywhere
    in the dependency graph, so a leak through a shared package is caught too.

  The checker has its own tests that run against temporary fixture trees. It is not
  a general architecture linter.
- **Toolchain wall.** The nested `internal/` blocks `billing` from `orders/internal/store`.
  It does not stop `billing` importing `orders`; the boundary test does that.

## Layout notes

`violations/*.go.txt` files are the forbidden imports. The scripts copy them into
place, show the toolchain's reaction, and remove them again (also on Ctrl-C).
`01-folder-structure/othermod-blocked/` fails to build on purpose, so
`go build ./...` and `go vet ./...` from the repo root will not work; run them
inside `myapp` or `modmono`. CI does that and runs both demo scripts.

## License

MIT, see [LICENSE](LICENSE).
