# C5b19 Gate 1 feasibility study

December 14, 2026. **PASSED** for bounded reproductions and design-model
checks. **BLOCKED** for either custody premise or live use. This is a
separate research directory. Do not place it inside the frozen 20-file tree.

Question: can protected prepublication alone close the deployment and
single-waiter conditions in the [scope decision](https://github.com/Shrimpworks/capsule-corp/blob/c02d5afb20027576e72773f0979e1eed95f0323f/docs/C5B19_GATE12_OPTIONS.md)?
The [original tree](https://github.com/Shrimpworks/capsule-experiments/tree/5efead56ab41a960ba9f2983d0b908fb7a89ea68/experiments/typed-guest-transport-c5b19-benign-teardown)
is unchanged. These tests grant no authority and issue no receipt.

## Reproduction

Use the sibling experiment at that revision, Python 3.14.6, Go 1.25.13,
Apple clang 21, SDK 26.5 and macOS 26.6.2 25G83 arm64. Use only the
matching privately retained ordinary build and the corresponding OS
dependency metadata. The third command is static and can take a minute.
From this study directory, with ORDINARY_BUILD set to that absolute path:

```sh
python3 -I handoff.py
python3 -I model.py
report=$(mktemp)
python3 -I inventory.py "$ORDINARY_BUILD" > "$report"
cmp inventory.txt "$report"
```

Use a fresh private temporary directory. No original experiment program,
storage worker, child, installed component or live guest runs. The first
command compiles only extracted predicates with synthetic data. The second
uses in-memory facts. The last inspects pinned files and reachable platform
metadata using dyld_info. A mismatch requires investigation.

## Observations

- handoff.py checks the original source digests and tests release_sources
  with a fake close function. It closes 8 and 10–13 in that fixture. The
  original control and worker handles 4 and 5 remain. Check the caller
  separately at inputs/harness.c:609–676. The predicate test cannot
  establish what an arbitrary caller closed elsewhere.
- The extracted exactSnapshot accepts the ten placeholders and panics
  on adding a regular empty owner entry. This exercises inventory only.
  Worker.publish calls Lock on kind 1 in source/store/store.go, mapped in
  source/bridge/bridge.go to c519_owner in inputs/protocol.c:263–270.
  The native worker creates owner in the attempt directory. No removal
  appears before retirement. The expected mismatch is a source inference
  supported by the isolated reproduction. No native attempt was observed.
- model.py rejects nine precondition changes and sixteen handoff changes,
  plus missing consumption, reuse and restart with consumption preserved.
  It models refusal after uncertainty, without simulating stop or reap.
  Inputs such as peer exclusion, durable consumption and writer shutdown
  are sampled facts. Publication equality is also checked at both ends.
  The sequential one-grant ledger assumes atomic reservation and a spent
  bit that survives restart. It cannot detect intervening changes unless
  an independent observer reports them. Concurrency and durability
  are assumptions. There is no durable grant implementation, concurrent
  writer test or rollback protection here. A successful model result is
  only consistency with the proposed rules.
- The limit cases mirror the condition in Go syscall/rlimit.go after a
  valid query. They predict an attempted write independently of its effect
  or Darwin clamp. Equality of approved finite limits is a proposed
  conservative sufficient condition to avoid that branch. It does not
  establish actual capacity, later stability or getdtablesize.
- inventory.txt retains the per-parent counts, strong-path initializer
  listings and selected imports. All four roots together reproduce the
  previous 607-name sorted UUID/dependency digest. Each parent alone
  reaches 164 names without weak edges, including itself. Including weak
  edges reaches 604 each, four unresolved. Only selected exact import
  spellings are inspected. Initializer counts are dyld_info output rows.
  This does not cover every callback, indirect binding, later load or
  actual invocation. The graph digest covers dependency metadata only.

## Decision boundary

Preserve the current runtime pending evidence of a concrete competing
path. Protected publication alone leaves the lock entry, retained handles,
peer exclusion, stale access, one-use state and signal behavior unresolved.
Neither a passing model nor lack of a direct second waiter admits a run.

## Gate 1 prospective corrections

Run `python3 -I handoff.py` to reproduce the two discrepancies, then
`python3 -I corrected_handoff.py` on the same profile. The latter applies
two changes to extracted functions in memory. No frozen source is edited.
It compiles only a fake-close C driver and an isolated Go directory test.

- All 128 success/failure masks for seven close calls run against both
  synthetic reap outcomes. Require one visit per descriptor, an unconditional
  reap and no clean result after any error. The stub tests the ordering
  requirement, not the actual Supervisor or watchdog.
- The corrected predicate accepts the original ten placeholders plus a
  bound empty regular owner file. Reject a missing or replaced entry,
  mismatched device, symlink, extra link, wrong mode, nonempty file,
  leftover candidate, hidden extra or mixed image. Restoration passes.
  The read-only anchor supplies the expected identity in this test. The
  real binding, complete file validation and continuous protection remain
  separate obligations. A restored name cannot establish uninterrupted
  custody. The owner entry alone proves neither locking nor shutdown.

**PASSED** for these design checks. **BLOCKED** for implementation
admission and live use. The original handoff remains deliberately
reproducible at the pinned revision.

## Gate 1 review round two inputs

Run `python3 -I custody_study.py` on the same profile. This design worksheet
uses in-memory symbols. It never signs, grants access, installs software,
creates a service, resolves a bookmark or starts an experiment.

For one authorized tuple and serial, two concurrent requests are serialized
at an ideal external checkpoint. Sixteen schedules vary winner, interruption
after consumption, loss and delivery order. The model rejects duplicate
delivery, substitution, local uncertainty and replay into a fresh process
after local disk rollback. Equality with the issued tuple stands for ideal
authentication, not a live lookup. Fresh instance labels stand for
independent authenticated challenges. Cloning volatile state permits
response replay and restoring the external ledger permits reissuance.
Both counterexamples were reproduced. Neither case is covered by a local
spent file. The model assumes an honest independent single writer.

A separate rights table checks 32 combinations of shared static rights,
active scope at spawn, leaked bookmark, retained writer and writable
verifier transfer. Only the all-clear case excludes every listed capability.
The table states the required boundary. It supplies no platform evidence.
The [prior handoff cases](corrected_handoff.py) remain predicate tests of
the previous layout. Requalify all descriptor and file sets for a successor.

**PASSED** for these abstract checks only. Implementation, proof of
platform behavior, grant issuance and live attempts remain **BLOCKED**.
