# sobek fork and upstream tracking

MOB3 builds against `github.com/grafana/sobek` by default. The fork at https://github.com/mob3net/sobek is the integration vehicle for the async-generator implementation and the module fixes that are not upstream yet; the `sobek-fork-with-async-generators` topic branch pins it through a module replacement. This page records which change is tracked by which upstream issue or pull request, and how to keep the fork current and rebuild MOB3 against it.

Forks in use: [mob3net/sobek](https://github.com/mob3net/sobek) holds the patch stack and the generated integration branch; [alcalbg/sobek](https://github.com/alcalbg/sobek) holds the branches submitted upstream; [alcalbg/goja](https://github.com/alcalbg/goja) holds the async-generator PoC.

## Upstream status

| Patch | Fork / branch | Change | Upstream | Issue | Pull request | Status |
| --- | --- | --- | --- | --- | --- | --- |
| `patch/sobek-async-gen` | [`alcalbg/goja:async-generators`](https://github.com/alcalbg/goja/tree/async-generators) · [`mob3net/sobek:patch/sobek-async-gen`](https://github.com/mob3net/sobek/tree/patch/sobek-async-gen) | Async generator functions: objects, request queue, `yield*`, intrinsics, `AsyncFromSyncIterator`, Test262 enablement | `dop251/goja` | [#920](https://github.com/dop251/goja/issues/920) | **not submitted** | Issue open; sobek inherits the change when it merges |
| `patch/sobek-178-tla` | [`alcalbg/sobek:fix/top-level-for-await`](https://github.com/alcalbg/sobek/tree/fix/top-level-for-await) · [`mob3net/sobek:patch/sobek-178-tla`](https://github.com/mob3net/sobek/tree/patch/sobek-178-tla) | Parser: a top-level `for await` marks the module as having top-level await | `grafana/sobek` | [#177](https://github.com/grafana/sobek/issues/177) | [#178](https://github.com/grafana/sobek/pull/178) | Submitted, open; the PR fixes #177 |
| `patch/sobek-compiler-tla` | [`alcalbg/sobek:fix/compiler-tla`](https://github.com/alcalbg/sobek/tree/fix/compiler-tla) · [`mob3net/sobek:patch/sobek-compiler-tla`](https://github.com/mob3net/sobek/tree/patch/sobek-compiler-tla) | Compiler safety net: scan a compiled module body for `await`/for-await opcodes and mark it async | `grafana/sobek` | [#180](https://github.com/grafana/sobek/issues/180) | **not submitted** | Issue open; PoC branch has a focused test, no PR yet |
| `patch/sobek-module-runner` | [`mob3net/sobek:patch/sobek-module-runner`](https://github.com/mob3net/sobek/tree/patch/sobek-module-runner) | Capture the module's `asyncRunner`, resolve a wrapped module promise, and retry a pending sync-classified module as async | `grafana/sobek` | [#175](https://github.com/grafana/sobek/issues/175) | **not submitted** | Stack patch includes the #175 fix; no PR yet |
| — | [`alcalbg/sobek:fix/promise-wrap`](https://github.com/alcalbg/sobek/tree/fix/promise-wrap) | Resolve the module promise when `PromiseResolve` wraps it (page replaced `Promise.prototype.constructor`) | `grafana/sobek` | [#175](https://github.com/grafana/sobek/issues/175) | **not submitted** | PoC branch has the reported repro test |
| `patch/sobek-module-tests` | [`mob3net/sobek:patch/sobek-module-tests`](https://github.com/mob3net/sobek/tree/patch/sobek-module-tests) | `TestModuleTopLevelForAwait`, `TestPendingSyncModuleSignalsAsyncInsteadOfPanicking`, `TestModuleTopLevelAwaitWithReplacedPromiseConstructor` | stack-only | — | — | No standalone PR by design |

`patch-stack` holds only the series and `apply.sh`, and `integration/mob3` is generated; neither is sent upstream.

## Workflows

### Fixing an upstream bug

1. Add the fix as a patch branch on `mob3net/sobek`, based on `main` with one commit.
2. Create a PoC branch on `alcalbg/sobek`, or on `alcalbg/goja` for a goja-level issue, based on `main` with only the fix and a focused regression test.
3. Open an issue on `grafana/sobek` or `dop251/goja` with the repro, the PoC branch, diff and commit links, the before/after test evidence, and an offer to send the PR from that branch. Do not open the PR until the maintainer answers.
4. Update the status table and the patch details here with the issue, PR and fork/branch links.

### Updating the fork

1. Fetch the latest `grafana/sobek` `main`.
2. Fast-forward `mob3net/sobek` `main` to upstream.
3. Check each patch: drop it if upstream merged it, otherwise rebase it, resolve conflicts on the patch branch and re-test.
4. Rebuild the final integration branch on `mob3net/sobek` (`integration/mob3`), run the tests, and tag and push it when it is going to be pinned.
5. Update the status table and patch details here, including merged, dropped and re-pinned state.

The command-level procedure for steps 2 to 4 is in “Keeping the fork current” below.

## Patch details

### Async generators

- Upstream: [dop251/goja#920](https://github.com/dop251/goja/issues/920). The issue links the full diff and a three-commit series (core objects and intrinsics, `yield*` delegation and `AsyncFromSyncIterator`, Test262 enablement).
- The pull request is **not submitted**. The issue offers one PR or three PRs in order, whichever the maintainer prefers.
- Sobek inherits the feature when the goja work lands. The sobek branch additionally carries the port and the local Test262 harness fit.

### Top-level `for await` parser fix

- Issue: [grafana/sobek#177](https://github.com/grafana/sobek/issues/177) — a module whose only suspension is a top-level `for await` is treated as synchronous and panics.
- Pull request: [grafana/sobek#178](https://github.com/grafana/sobek/pull/178) — open and states `Fixes #177`.
- Drop `patch/sobek-178-tla` when #178 merges.

### Compiler suspension safety net

- Issue: [grafana/sobek#180](https://github.com/grafana/sobek/issues/180).
- No pull request yet. The PoC is [`alcalbg/sobek:fix/compiler-tla`](https://github.com/alcalbg/sobek/tree/fix/compiler-tla), based on `main` with only the compiler change and a focused `TestModuleTopLevelForAwait`; the test panics without the change and passes with it.
- After linking a compiled module body, the patch scans for an `await` marker or async-iteration opcode and sets `module.hasTLA` if either is present. This backstops any suspension the parser does not classify: without it, a module that suspends but is classified synchronous reaches the `ExecuteModule` invariant and panics.
- It does not replace the parser fix in #178. The parser still marks the cases it understands; the scan catches a compiled body that would otherwise be treated as synchronous.
- File: `compiler.go`.

### Module runner resume

- Fixes [#175](https://github.com/grafana/sobek/issues/175) and is related to #177/#178.
- Before the patch, a re-encountered module was resumed only when `len(pcap.promise.fulfillReactions) == 1`, using index 0. If the list was empty, the module body never started and evaluation panicked with `sobek bug where an sync module was not executed synchronously: <module> (reactions=0 runner=false)`.
- The patch captures the module's runner at creation, resumes it exactly once, and returns `nil` from `ExecuteModule` for a still-pending synchronous module so `innerModuleEvaluation` can retry it as async.
- It also resolves the module promise capability when `PromiseResolve` has wrapped it, so a page that replaces `Promise.prototype.constructor` no longer leaves a top-level `await` pending. That is the wrapped-promise case in #175.
- No pull request yet. The standalone PoC is [`alcalbg/sobek:fix/promise-wrap`](https://github.com/alcalbg/sobek/tree/fix/promise-wrap); the stack carries the same fix in this patch.
- Files: `modules.go`, `modules_sourcetext.go`, `vm.go`.

### Wrapped module promise (#175)

- Issue: [grafana/sobek#175](https://github.com/grafana/sobek/issues/175) — top-level `await` hangs when a page replaces `Promise.prototype.constructor`. `promiseResolve` wraps the module's awaited promise, so the runner's fulfil reaction is on the wrapper and `ExecuteModule` has zero reactions to resume.
- The stack fix is in `patch/sobek-module-runner`; the standalone PoC is [`alcalbg/sobek:fix/promise-wrap`](https://github.com/alcalbg/sobek/tree/fix/promise-wrap) (commit `6f16256`), based on `main` with the issue's repro test.
- Fix: when `fulfillReactions` is empty, resolve the module promise capability so the wrapper adopts it and the runner resumes.
- `TestModuleTopLevelAwaitWithReplacedPromiseConstructor` reports a pending module (state 0) without the change and passes with it; `go test ./...` and `go vet ./...` pass.

### Module tests

- `TestModuleTopLevelForAwait` belongs with the parser fix in #178.
- `TestPendingSyncModuleSignalsAsyncInsteadOfPanicking` belongs with the module-runner retry, which is a stack-only safety net related to #177/#178.
- `TestModuleTopLevelAwaitWithReplacedPromiseConstructor` belongs with the module-runner promise fix.
- Do not send `patch/sobek-module-tests` as a standalone pull request; copy the matching test into the PR that fixes it.

## Keeping the fork current

Prerequisites: Go 1.27 and git.

Clone the fork and add the upstream remote:

```sh
git clone https://github.com/mob3net/sobek.git /path/to/sobek-fork
cd /path/to/sobek-fork
git remote add upstream https://github.com/grafana/sobek.git
```

Fast-forward `main` to upstream. If the merge is not fast-forward, stop and reconcile before touching the patches.

```sh
git fetch upstream
git switch main
git merge --ff-only upstream/main
git push origin main
```

Rebase every patch branch onto the new `main`. Resolve conflicts on the patch branch, never in the generated integration branch.

```sh
for b in patch/sobek-async-gen patch/sobek-178-tla \
         patch/sobek-compiler-tla patch/sobek-module-runner \
         patch/sobek-module-tests; do
    git switch "$b"
    git rebase main
done
```

Rebuild the integration branch. `apply.sh` reads `patch-stack/series` before switching branches, cherry-picks each patch onto `main`, and regenerates `integration/mob3` from scratch; never edit that branch by hand.

```sh
git switch patch-stack
./patch-stack/apply.sh
git log --oneline main..integration/mob3
```

Test the rebuilt branch:

```sh
go test -short ./...
go vet ./...
go test -run '^TestTC39$' -count=1 .
```

The full Test262 suite needs the pinned corpus. The script clones the exact revision from `.tc39_test262_checkout.sh`:

```sh
./.tc39_test262_checkout.sh
```

Publish the patch branches and the generated integration branch. Rebasing and rebuilding rewrite history, so push both with a lease. Keep existing tags unchanged.

```sh
git push --force-with-lease origin patch/sobek-async-gen patch/sobek-178-tla \
    patch/sobek-compiler-tla patch/sobek-module-runner patch/sobek-module-tests
git push --force-with-lease origin integration/mob3

git tag -a mob3-js-YYYY-MM-DD -m "MOB3 JS integration YYYY-MM-DD"
git push origin mob3-js-YYYY-MM-DD
```

### Adding a patch

Create one commit on a branch based on `main`, push the branch, add it to `patch-stack/series`, and rebuild the integration branch.

```sh
git switch main
git switch -c patch/sobek-something
# edit, test, commit
git push -u origin patch/sobek-something

git switch patch-stack
# add "patch/sobek-something" to patch-stack/series at the desired position
git commit -am "patch-stack: add patch/sobek-something"
./patch-stack/apply.sh
```

### Dropping an accepted patch

When upstream merges a patch, delete its branch locally and on the fork, remove its line from `patch-stack/series`, rebuild the integration branch, test, and tag. If the change is already on upstream `main`, the next fast-forward supplies it.

## Re-pin MOB3

After rebuilding `integration/mob3`, point the module replacement at the new commit:

```sh
go mod edit -replace=github.com/grafana/sobek=github.com/mob3net/sobek@v0.0.0-YYYYMMDDHHMMSS-<12-char-sha>
go mod tidy
go mod vendor
make
go test -mod=vendor ./...
go vet -mod=vendor ./...
```

Derive the pseudo-version from the integration commit. A raw commit hash is not a valid replacement version.

```sh
git -C /path/to/sobek-fork show -s --format=%cI <commit>
git -C /path/to/sobek-fork rev-parse --short=12 <commit>
```

Keep the tag at the commit MOB3 pins. Do not move an existing pin tag.

## Build

Build MOB3 against the pinned fork:

```sh
make
go test -mod=vendor ./...
go vet -mod=vendor ./...
```

Build and test the fork itself:

```sh
cd /path/to/sobek-fork
go test -short ./...
go vet ./...
go test -run '^TestTC39$' -count=1 .
```

## Notes

- The module fixes are sobek-only. The async-generator feature is goja-level and is not sent to sobek as a separate upstream change.
- Update the status table whenever an issue or pull request is opened, merged or closed.
- `go.mod` and `vendor/` are the source of truth for the engine version in use; the integration tag records the exact tree.
