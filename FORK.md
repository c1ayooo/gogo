# 4zrcin fork of gogo

4zrcin uses this fork of [chainreactors/gogo](https://github.com/chainreactors/gogo)
for the scan node's gogo engine. The module path stays
`github.com/chainreactors/gogo/v2`; the module root is `v2/`, so every path in
this file is relative to the repository root and every Go command runs from
`v2/`.

The engine (`cyber-harness`) and the shell (`4zrcin`) both consume the
maintained branch through a `replace`:

```
github.com/chainreactors/gogo/v2 => github.com/c1ayooo/gogo/v2 <pseudo-version>
```

## Remotes and branches

| Remote | Branch | Role |
|---|---|---|
| `upstream` | `master` | Upstream source: https://github.com/chainreactors/gogo |
| `origin` | `master` | Mirror branch: https://github.com/c1ayooo/gogo |
| `origin` | `4z/additions` | Maintained 4zrcin fork |

`origin/master` is byte-identical to `upstream/master` at fork creation
(`a278b33d87447bb17e95b6b4e8a1fb7a9a450375`). It is a mirror and must never be
modified; all fork work lands on `4z/additions`.

The maintained branch is cut from the commit 4zrcin pins:
`a278b33d87447bb17e95b6b4e8a1fb7a9a450375`
(`v2.15.1-0.20260728051744-a278b33d8744`), which was `master`'s tip at fork
creation.

## Sync upstream

Fetch the mirror and upstream separately, then rebase the maintained branch
onto the upstream commit 4zrcin wants to pin:

```sh
git remote add upstream https://github.com/chainreactors/gogo   # once
git fetch origin
git fetch upstream
git rev-list --left-right --count upstream/master...origin/4z/additions
git worktree add -b chore/gogo-sync ../gogo-sync origin/4z/additions
git -C ../gogo-sync rebase upstream/master
```

Run the tests below on the rebased branch. Publish the result as a fast-forward
of `origin/4z/additions`; never force-push `origin/master`. After publishing,
bump the pseudo-version in both `go.mod` files (cyber-harness and 4zrcin),
run `go mod tidy` there, and rebuild both repositories.

## Local patches

### Registered upstream files by exact path

None. The maintained branch adds no hooks to upstream files; it carries only
fork-owned new files.

| Upstream file | Patch | Budget | Reason | Test | Rollback |
| --- | --- | --- | --- | --- | --- |
| — | — | — | — | — | — |

### Local patches

None.

### Fork-owned files

- `v2/pkg/additions.go` — placeholder (package clause plus a comment). The
  typed runtime interfaces (add / remove / replace / reload for each resource
  kind) land here in later tickets. They are fork-owned files, not edits to
  upstream files.

## Tests

```sh
# from v2/ — the command the consumers' build uses (no re2 tags)
go test ./...

# upstream's own CI tags; they link the system re2 library
go test -tags "re2_cgo re2_static" -count=1 ./...
```

State of the base commit, recorded at fork creation (2026-12-01):

- `go test ./...` fails at setup before running any test. Upstream's
  `v2/go.mod` replaces `github.com/wasilibs/go-re2` with
  `github.com/chainreactors/go-re2 v1.11.1-0.20260716082604-8121b6cd261e`;
  that pseudo-version is invalid (its timestamp does not match the commit's
  real time, 20260716152604) and `go.sum` has no entry for it. This is an
  upstream defect at the pinned commit.
- Consumers are unaffected: both 4zrcin `go.mod` files carry their own
  replacement, `github.com/wasilibs/go-re2 => github.com/c1ayooo/native
  v1.11.1-native.1`, which overrides the module's replacement.
- With that replacement applied in a scratch copy, `go test ./...` passes
  (`core`, `pkg`; `cmd`, `cmd/example/scan` and `engine` have no test files).
- Upstream's tagged command cannot run here without the system re2 library
  (`cannot find -lre2_cre2`); the consumers build without those tags.

The maintained branch must not add failures: compare its result with the base
commit above.

## Build

```sh
cd v2 && go build ./...
```

The engine and the shell build the module through their `replace`; no C
library is required there.

## Rule

- Fork = upstream plus pure additions. Logic lives in fork-owned new files.
- An upstream file may carry a registered hook only: at most 20 added lines
  per file, with the edit listed by exact path under "Registered upstream
  files by exact path" (tests, docs and manifests are registered without a
  budget; `go.mod`/`go.sum` lines are accounted line by line).
- Never modify the mirror branch (`origin/master`); all work lands on
  `4z/additions`.
- Keep the exported surface additive: new files may export new types and
  functions; upstream declarations are not changed or removed.
- Before pushing, run the full test command above and compare with the base
  commit's recorded result. Anything new is a regression.
