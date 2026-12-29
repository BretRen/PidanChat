# PidanLint

PidanLint checks the PidanChat Go package `pdnode.com/x/pidanchat/internal/chat`.
Its separate Go module keeps the analyzer dependencies out of the server build.

## Install and run

Run these commands at the repository root with Go 1.27.3 or later.
Make sure your Go binary directory (GOBIN, defaulting to GOPATH/bin) is on PATH.

```sh
go -C tools/pidanlint install .
pidanlint ./internal/chat
pidanlint -fix -diff ./internal/chat
```

Review the diff before applying fixes with `pidanlint -fix ./internal/chat`.
To use the vet protocol, run `go vet -vettool="$(command -v pidanlint)" ./internal/chat`.
Keep the regular `go vet ./...` step as well. Forgejo tests and runs the CLI without applying fixes.

## Gram

1. Install Rust with rustup and install the CLI above.
2. In Gram, open Extensions → Install Local and select `tools/pidanlint/gram`.
3. Open a Go source file under `internal/chat`. The extension runs `pidanlint -lsp`
   alongside the existing Go tooling. It requests full document updates and runs
   analysis on open and save. Save after editing before requesting a quick fix.
4. To verify the integration, temporarily change an existing `fail(400, ...)`
   to `fail(500, ...)`, save, check for PC001, then undo and save.

The extension uses the Go package's normal build context. For test files, use
the CLI. The extension needs both Go and pidanlint in Gram's environment.
Check Gram.log if the server fails to start. Reinstall the Go CLI after
changing rules and restart the language server.

[Gram language servers](https://gram-editor.com/docs/extensions/languages.html)
and [local extensions](https://gram-editor.com/docs/extensions/developing-extensions.html)
describe how Gram loads the Rust extension.

## Rules

| ID | Check |
| --- | --- |
| PC001 | Constant status passed to `fail` outside 400–499 |
| PC002 | Direct `err.Error()` expressions inside a `fail` message |
| PC003 | Constant permission names in `scope` and `can` missing from `grants`. Empty keys and `@owner` are reserved. |
| PC004 | Unknown literal keys in inline `createRecord` maps for known collections, and dotted keys in PocketBase `Record.Set` |
| PC005 | Replace PocketBase `types.NowDateTime().String()` with the visible package helper `now()` |

Only PC005 offers a quick fix. It groups replacements in one file to handle
a now-unused import once. The helper itself, shadowed helpers and calls with
embedded comments are skipped. PC004 uses a field list in `rules.go` that must
be updated alongside schema changes. Dynamic names and runtime values are
outside these checks. PC002 does not track strings through variables.

## Development

```sh
go -C tools/pidanlint test ./...
go -C tools/pidanlint vet ./...
rustup target add wasm32-wasip2
cargo build --manifest-path tools/pidanlint/gram/Cargo.toml --locked --release --target wasm32-wasip2
```

Add analyzer examples under `testdata/src` with `// want` expectations.
The matching `.golden` files specify the expected result of suggested fixes.
