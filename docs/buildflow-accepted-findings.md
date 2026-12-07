# Accepted BuildFlow findings

_Recorded 2026-12-07 · BuildFlow 6287ca2 · re-verify each entry against the current binary before "fixing" it._

These findings are reported by the full `buildflow` battery and are **deliberately not fixed**. Each
one is either impossible to satisfy, wrong for this repo's layout, or a stylistic suggestion whose
"fix" costs more than the smell. The gate is error-severity based, so none of these block a green
run; they are listed here so a future session does not re-derive the judgment.

| Tool | Finding | Why it stays |
| ---- | ------- | ------------ |
| `erraudit` [plugin] | `BuildAnalyzers`, `Run` "return bare error interface" | The golangci-lint module-plugin contract **requires** `register.LinterPlugin.BuildAnalyzers` and `analysis.Analyzer.Run` to return the bare `error` interface. Branding them is impossible, not merely undesired. |
| `erraudit` [root] | `cmd/gendocs` generators + `validateMetadata`/`writeFile` return bare `error` | A build-time `package main`: every error is wrapped with context and printed once, then the process exits. No consumer switches on an error code. The library itself brands every error that reaches a caller (`ProjectRootError`, `FilterConfigError`, `FileReadError`, `ScanError`, `SQLCConfigError`) — `collectGoFiles` was changed to return `*ScanError` directly so `ScanProject` no longer nests two. |
| `erraudit` [root] | "`errors.Is` is correct for sentinel value matches" (`errors_is_test.go`) | The tool's own verdict: this is a confirmation, not a defect. |
| `go-auto-upgrade` | manual `Map`/`GroupBy` loops "should use `samber/lo`" | `lo` is a new third-party dependency for a handful of literate loops; it would change `go.sum` and both `vendorHash` values for brevity only. Revisit only if `lo` is adopted elsewhere in the repo. |
| `go-structure-linter` | wants `assets/`, `examples/`, `internal/` | Public library: `example_test.go` is the idiomatic Go example form and there is no non-public package to hide. Not applicable. |
| `nix-checker` | "`vendorHash` is inlined" (info) | Inlined on purpose in `flake.nix` and `nix/mdgo.nix`; a `vendorHash.nix` indirection adds a file and a hop for no gain. |
| `nix-checker` | "`vendorHash` in `mdgo.nix` may be stale, go.sum is newer" (warning) | Heuristic mtime comparison: `nix/mdgo.nix` hashes the **md-go-validator** input's `go.mod`/`go.sum`, not ours. BuildFlow's own `go-mod-tidy` repair rewrites our `go.sum` and then trips the comparison. Both derivations are rebuilt green after every such rewrite — that is the check, not the timestamp. |
| `nix-checker` | "stale first-party pin: go-finding" (warning) | `go-finding-src` is a transitive input of `md-go-validator`, pinned to that repo's `v1.14.0` tag. Moving it needs an upstream bump there, not a change here. |
| `branching-flow` | "swap hazard: `filePath`/`content` share type `string`" | `Is*Generated(filePath, content string)` is public API; branding the parameters is a breaking change with no bug behind it. |
| `branching-flow` | "slice index may panic" in `formatMarkdownTable` | Every loop slices with `min(len(row), numCols)`/`len(widths)` first, so the index is provably in bounds; the analyzer matches a pattern, not the guard. |
| `art-dupl` | duplicate blocks in `cmd/gendocs/main_test.go`, `sqlc_*_test.go` | Table-driven test rows and fixture builders — intentional similarity, not a harmful clone (same class as the `unmarshalSQLCConfig`/`parseV1AsV2` false positive already documented in AGENTS.md). |
| preflight | "`filter.go`: method `Filter` re-implements the canonical helper from constants" | `Filter` is the library's primary public method (it shares only a name with a `Filter*` cancellation-callback helper elsewhere in the fleet). Renaming a public API method to silence a name-collision heuristic is not a trade this repo makes. |
