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

| Upstream file | Patch | Budget | Reason | Test | Rollback |
| --- | --- | --- | --- | --- | --- |
| `v2/pkg/load_common.go` | `LoadPortConfig` merges the instance port presets over the bytes it parsed; `LoadWorkFlow` appends the instance workflows before the defaults; `LoadExtractor` merges the instance extract presets over the bytes it parsed and rebuilds the name/tag index from the merged list | 4 added lines | the port table, the workflows and the extract presets are per-call data built from the resource bytes, so a hot entry could not be expressed; the merge/append/index logic lives in the fork-owned files | `go test github.com/chainreactors/gogo/v2/pkg` (cyber-harness lane) plus the engine's `tools/scan/engine` proof tests | delete the four lines |
| `v2/core/run_with_args.go` | a `--port-config` file overrides the table for the call only: the library-level `utils.PrePort` is captured before `Prepare` and put back when the call ends; the `--extract` selection (`pkg.Extractors`) starts and ends each call empty, so a literal regexp or preset name does not outlive its call | 9 added lines (7 code + import + comment) | upstream `LoadPortConfig(file)` writes the process global `utils.PrePort` and never restores it, so one call's file leaked into every later call; `Runner.Init` only adds to `pkg.Extractors`, so one call's `--extract` value kept extracting in later calls | `go test github.com/chainreactors/gogo/v2/core` (cyber-harness lane), `TestPortConfigFileIsPerCall`; engine `tools/scan/engine` `TestExtractSelectionDoesNotOutliveTheCall` | delete the two capture/reset blocks and the import |

### Local patches

- **Port presets and workflows have instance layers (2026-12-01, 4zrcin ticket
  37-10).** With no instance layer installed, `LoadPortConfig` and
  `LoadWorkFlow` behave as before. With one, the built-in presets are
  snapshotted and the instance entries replace same-name built-ins (ports and
  tags) or are appended; workflows are only appended, so a same-name instance
  workflow widens the list as upstream does for two built-ins of one name.
  `--port-config <file>` replaces the table for that call only.

- **Extract presets are auto-loaded and have an instance layer (2026-12-01,
  4zrcin ticket 37-11b).** Upstream loads the presets only when a run passes
  `-P extract`; the sdk path never does, so `--extract <preset name>` compiled
  the name as a regexp. The engine set now calls the pure-addition
  `LoadExtractors` (4zgears `gogo/additions.go`) once after the engine is
  built; `-P extract` still reloads on demand. With no instance layer,
  `LoadExtractor` behaves as before. With one, the built-ins are snapshotted
  and the instance entries replace same-name built-ins or are appended, and
  the name/tag lookup index is rebuilt from the merged list. `--extract`
  values stay a per-call selection (`pkg.Extractors`), emptied at the start
  and end of every call.

### Fork-owned files

- `v2/pkg/additions.go` — placeholder (package clause plus a comment). The
  typed runtime interfaces (add / remove / replace / reload for each resource
  kind) land here in later tickets. They are fork-owned files, not edits to
  upstream files.
- `v2/pkg/additions_ports.go` — the port-preset instance layer:
  `SetInstancePortPresets` / `AddInstancePortPreset` /
  `RemoveInstancePortPreset` / `InstancePortPresets`, and
  `mergeInstancePortPresets`, which the loader calls with the parsed built-ins.
  The name is the preset name (`top1`, `web`, ...), matched case-insensitively.
- `v2/pkg/additions_workflow.go` — the workflow instance layer:
  `SetInstanceWorkflows` / `AddInstanceWorkflow` / `RemoveInstanceWorkflows` /
  `InstanceWorkflows`, and `appendInstanceWorkflows`, which the loader calls
  before the defaults are filled in. The identity is the lower-cased name; a
  same name widens the list.
- `v2/pkg/additions_extract.go` — the extract-preset instance layer:
  `SetInstanceExtracts` / `AddInstanceExtract` / `RemoveInstanceExtract` /
  `InstanceExtracts`, and `mergeInstanceExtracts` / `rebuildExtractIndexes`,
  which `LoadExtractor` calls with the parsed built-ins. The identity is the
  trimmed `name` (as in `extract.yaml`); a same-name instance entry replaces
  the built-in, a new name is appended, and removal puts the built-in back.
  Tags are indexed exactly as written. A pattern that does not compile is
  refused as an error instead of panicking.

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
