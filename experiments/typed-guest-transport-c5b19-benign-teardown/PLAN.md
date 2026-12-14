# C5b19 benign teardown experiment — Gate 3

Status: `IN_PROGRESS — TRENDING_GOOD`. This is a development-only, build-only
successor to the immutable C5b16 experiment. No child run is authorized.

Question: can one exact Supervisor-owned benign direct child be stopped and
authoritatively reaped within the C2A bounds while a separate storage worker
is delayed or uncertain, without giving storage a stop-path dependency?

The exact design and frozen source manifest are in Capsule's
[`C5B19_GATE2_IMPLEMENTATION_PACKET.md`](https://github.com/Shrimpworks/capsule-corp/blob/a6ef83a6b43cd4940547b138529ebbb91cff8da6/docs/C5B19_GATE2_IMPLEMENTATION_PACKET.md).
Gate 2 passed independent review on `e7b68c57d59abe66c68d849473e21fe74f4e31b7`
and was integrated at `a6ef83a6b43cd4940547b138529ebbb91cff8da6`.

## Original G3a slice (historical)

The implemented behavior is a pure Go, offline cancellation-frame parser
with a literal 57-byte vector and mutation/refusal tests, the exact
domain-separated process-identity digest, and the immutable 295-byte
obligation preimage with independently calculated known-answer digests and
invalid-binding refusals. It cannot create, inspect,
signal, or wait for any process and is not the eventual executable oracle.
Red/green evidence: the first `go test ./...` failed on missing parser names;
after its implementation the tests passed. The next test run failed on the
missing identity derivation, then passed after its implementation. The third
test run failed on the missing obligation encoder, then passed after the
minimal implementation. All other Gate-2 manifest
source, native control, store, full trace oracle, build scripts, and negative
fixtures remain unimplemented. `go build ./...` and `go vet ./...` are required
for this slice. No experiment result or security/timing claim follows.

## Review-1 test-sensitivity correction

Fresh-context review 1 of 3 on `cd9e20a145f584f7e4ee66684c2cb39621112621`
returned **Not ready** with two accepted P2 test gaps. Invalid cancellation
bindings now appear in both the frozen expectation and the matching raw frame,
so only binding validation can reject them. All three zero-ID and all three
duplicate-ID cases are covered. Obligation tests now change each of the ten
bindings independently while remaining valid, and compare all 295 expected
preimage bytes at the exact field offset.

Two controlled, local, no-child mutants were run against the corrected tests
and removed immediately afterward:

- Replacing the cancellation binding guard with `if false` made
  `go test ./tests -run '^TestCancellationRejectsInvalidFrozenBindings$' -count=1`
  fail in all six zero/duplicate subtests with `invalid frozen binding accepted`.
- Replacing the encoded `Plan` field with the original fixture's 32 bytes made
  `go test ./tests -run '^TestObligationEveryValidBindingChangesExactBytes$' -count=1`
  fail in its `plan` subtest with `changed plan binding produced wrong exact preimage`.

The original implementation bytes were restored; no mutant is retained. These
checks demonstrate sensitivity only for the named mutations, not exhaustive
mutant proof or C/Go conformance. The original three test-first red compiler
outputs remain author-observed task history, not retained raw logs.

Fresh-context review 2 of 3 on `1ef2dcabeeef6591e5f45ba4a0d0a5a6e6661fcb`
returned **Not ready** on one further accepted P2 test gap: a hardcoded
original cancellation tuple survived the valid tests. Each of the three
frozen IDs is now changed independently to another valid value; its matching
changed frame must pass and its stale original frame must fail. A controlled
local mutant replaced the three frozen-ID comparisons with hardcoded original
fixture values. `go test ./tests -run '^TestCancellationAcceptsEachChangedValidFrozenBinding$' -count=1`
failed in all three `attempt`, `approval`, and `registration` subtests with
`valid changed binding refused: C5B19_CANCEL_FRAME`. The original comparisons
were restored. The historical PLAN said review instance 3 was pending, while PR #38 later
claimed instance 3/3 Ready on `1e3f3bb154d0ef24412002ac47adef22ba3c46a9`.
Its reviewer report has not been recovered. This provenance discrepancy is
not confirmation of that verdict and does not restart the historical budget.

## Authority and stop rules

The eventual controlled target is one fixed inert direct child in an
owner-created disposable directory on a separately authorized owned macOS
host. No guest, interpreter, daemon, Broker, backend, user content, network,
external PID, or descendant is in scope. Gate 4 must review the implemented
source and binaries and receive separate explicit owner authorization before
any child execution. If exact custody, descriptor, clock, or source closure
fails, refuse the run and preserve safeguards.

Owner: Capsule maintainer. This experiment is replaced when its exact
Gate-5 evidence is accepted or the candidate is abandoned; it is never
imported into Capsule product code.


## G3a2 scope and dependency decision (before implementation)

Status: `IN_PROGRESS — TRENDING_GOOD`. Continue existing PR #38 with a distinct
wire/record increment: pure decoding of request397, reply98 and record395 and
exact request/reply/record correspondence. This does not implement operation
history, settlement state, trace causality, clocks, storage, native control or
any live fixture. The previous G3a three-review history above is preserved;
a fresh review of G3a2 must not be represented as its fourth retry.

BUILD-NARROWLY checklist, applicable ecosystem row: C5b19 prospective Supervisor
control/storage lane exchange (ADOPT-PLATFORM / BUILD-NARROWLY).

- Trust class: test/evidence only. The custom fixed-layout validator accepts
  bounded in-memory synthetic bytes, no paths, descriptors or process targets.
- Authority: no process, user filesystem, network, credential, service, guest,
  signal, wait or storage effects. No product package imports this experiment.
- Reuse: standard-library bytes, SHA-256 and big-endian primitives; no transport
  framework, queue, new dependency or go.sum. Native platform adoption deferred.
- Pin/provenance: existing reviewed packet and archive baseline in ORIGINS.json;
  local Go1.25.13 only, Go standard library BSD-style license. No dependency
  graph beyond that toolchain/standard library; no network downloads permitted.
- Reproduction: GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off with the existing
  absolute Go1.25.13 binary, test/race/vet/build and source diff checks.
- Refusal/mutation plan: literal known answers; every field, fixed sizes,
  binding/operation/candidate substitutions, caller ownership, invalid enums,
  failed/indeterminate zero digest, controlled guard mutants then restoration.
- Upgrade/removal owner: Capsule maintainer. Packet ABI/toolchain changes need
  their own review; remove this experiment after accepted replacement evidence.

Consolidate the existing obligation tests into frozen-listed oracle_test.go;
no test behavior is discarded. Full Gate3 remains incomplete. Gate4 implemented
byte review and explicit first-run authorization, Gate5 execution and Gate6
conclusion remain BLOCKED. Parsing and matching bytes cannot prove publication,
process custody, start permission, public completion or capacity release.


## G3a2 verification and retained evidence — 2026-10-15

Status: `PASSED` for local implementation verification; independent review is
`BLOCKED` pending the brain's fresh G3a2 review. Gate3 as a whole remains
`IN_PROGRESS — TRENDING_GOOD`; Gate4–6 and product admission remain BLOCKED.
This result covers only stateless byte structure and correspondence. In
particular, operation-ID freshness beyond the preparation ID, exact predecessor
generation, non-overlap, late settlement/control latches, full raw-trace oracle,
C/Go equality, native builds, actual storage faults and live custody are deferred.
A structurally valid terminal timing-violated record is retained failure evidence.

The 397/98/395-byte literal vectors were independently assembled from the packet
with Python struct big-endian packing and hashlib. The retained Go tests contain
those literal bytes and fixed request-body/record hashes; test helpers express
the documented offsets independently of production decoding. The suite covers
all 890 single-byte substitutions across one request, record and reply; every
shorter length and one extra byte; all ten changed valid bindings; all ten zero
bindings and all twenty same-width duplicate pairs in matching raw/frozen context;
closed kinds/booleans/dispositions; candidate and operation substitutions; fixed
clock policy; generation 0/overflow and maximum; copied caller-owned buffers;
terminal with and without confirmed runner identity; all three reply outcomes;
and the request-body hash even when an uncertain reply has zero record digest.
No test code starts subprocesses or accesses files, network, processes or clocks.

The first intended command encountered an unwritable default Go build cache;
setting an isolated /tmp cache fixed the environment without fetching tools.
Before adding any decoder behavior, the test suite failed on the missing names:

```text
# capsule.experiments/c5b19/tests [capsule.experiments/c5b19/tests.test]
tests/oracle_test.go:253:14: undefined: decodeRequest
tests/oracle_test.go:254:14: undefined: decodeRecord
tests/oracle_test.go:258:12: undefined: validateRecordForRequest
tests/oracle_test.go:259:21: undefined: validateReply
FAIL capsule.experiments/c5b19/tests [build failed]
```

All commands ran in this experiment directory, using the existing absolute
`/Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go`
with `GOCACHE=/tmp/c5b19-go-cache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`:

- `go test ./... -count=1`: exit 0, `ok capsule.experiments/c5b19/tests 0.292s`.
- `go test -race ./... -count=1`: exit 0, `ok ... 1.317s`.
- `go vet ./...`: exit 0, no diagnostics.
- `go build ./...`: exit 0, no diagnostics.
- `git diff --check`: exit 0, no diagnostics.

Three controlled local mutants were introduced one at a time, then the exact
source was restored in a finally block. Each test command exited 1:

| Mutation | Command selector (go test ./tests -run SELECTOR -count=1) | Observed refusal of mutant |
| --- | --- | --- |
| Replace structural candidate validation with false | `^TestWireRejectsStructuralCandidatesEvenWithMatchingHashes$` | Invalid kind/candidate cases failed with `invalid request accepted` |
| Bypass request-body hash equality | `^TestWireFailedReplyStillRequiresExactRequestBody$` | `uncertain reply matched a different valid request body` |
| Check record digest only for confirmed outcomes | `^TestWireCandidateKindsAndUncertainOutcomes$` | All six candidate cases failed with `uncertain reply accepted record digest` |

Restoration SHA256 for tests/oracle.go:
`0c370da8d89c792d6b0efcfce42b64772c74e42f4c4bae45f1df4c6398e5ff7b`.
Post-restoration `go test ./... -count=1` exited 0 (`ok ... 0.194s`).
These are three bounded mutation-sensitivity checks, not exhaustive proof.
Raw logs `/tmp/c5b19-wire-{red,green,race,vet,build,restored}.log` and
`/tmp/c5b19-wire-mutant-{candidate,request-hash,uncertain-digest}.log` are ephemeral;
the command/results and excerpts above are the retained repository evidence.

The current source list is PLAN.md, go.mod, inputs/ORIGINS.json,
tests/oracle.go, tests/oracle_test.go and tests/model_test.go. The original
obligation_test.go content was consolidated without dropping tests into the
frozen-listed oracle_test.go. No native/store source, run script or build/run
manifest is claimed complete by this subset. The brain owns exact commit/PR
publication and canonical Capsule roadmap reconciliation before delivery.

## G3a2 independent acceptance

Status: `PASSED` for the bounded wire/record increment at reviewed implementation
`c4d3c33ed04c1dff213e2c69064a6113892d9653`. Fresh-context review instance 1 of 3
returned **Ready** with no remaining actionable findings. The sole P3 was a stale
CI merge sentence in canonical Capsule documentation, corrected and verified in
the same pass; no archive implementation changed after review. The reviewer
independently reconstructed literal vectors, verified source/reference/log hashes,
and ran offline Go1.25.13 test/race/vet/build successfully. Mutation log contents
were inspected; mutants were not independently rerun. Remote GitHub readback was
network-limited for the reviewer; Brain owns publication verification.

The full report and preliminary ledger are retained by the canonical recovery
PR under `.planning/c5b19-foundation/`; report SHA-256
`de83bb2d6ad5d9c289c8f33fa48b9036fc2023dde5159a2e311248d0d39a2872`. PR #38 links that canonical delivery.
This verdict covers G3a2 and integration only, not the historical G3a review-3
claim. Full Gate3 remains `IN_PROGRESS — TRENDING_GOOD`; Gate4–6 and product
admission remain `BLOCKED`. This PR deliberately remains draft for the unfinished
experiment; no child fixture was run or authorized.

## G3a3 bounded write-history scope and dependency decision (before behavior)

Status: `IN_PROGRESS — TRENDING_GOOD`. G3a3 adds only one-attempt write-history
and exact simulated settlement conformance in tests/oracle.go and model_test.go.
`applyReply` means simulated accepted control application, not worker arrival or
actual fsync evidence. Full control/trace, custody, timing, lifecycle and storage
remain deferred. No start/stop/permission or capacity API belongs in this slice.

Accepted invariants: constructor-frozen bindings and owned copies; one pending
request until exact applied reply; next generation and fresh operation IDs;
preparation first/confirmed before successors, optional runner then terminal and
each kind once; exact settlement with rejection preserving all state; uncertainty
retaining settlement without promoting confirmed projection; terminal preserving
confirmed runner facts; terminal absence matching the attempted runner even when
publication failed (or nonzero absence with no runner attempt); no hidden control
state. Direct preparation-to-terminal history is supported. A zero/uninitialized
tracker refuses operations. All validation precedes mutation.

Custom-primitive checklist: applicable ecosystem row is C5b19 prospective
Supervisor control/storage lane exchange, ADOPT-PLATFORM / BUILD-NARROWLY. Only
the fixed in-memory BUILD-NARROWLY evidence projection is implemented. Trust class
is test/evidence; authority is synthetic-byte validation only. Bounds: one attempt,
three operations, one copied 397-byte pending request, 98-byte reply and 68-byte
confirmed projection; fixed arrays, no queue/map. No dependencies or source
manifest changes, Go1.25.13 standard library only (BSD-style license), immutable
provenance inherited from ORIGINS. No process/network/filesystem/credential/store
or clock effects in tests; no goroutines, guests, children, signals or waits.

Tests precede behavior and retain positive, negative and restored-mutant results.
Reproduction uses the existing exact Go1.25.13 binary offline with GOTOOLCHAIN=local,
GOPROXY=off, GOSUMDB=off and GOCACHE=/tmp/c5b19-g3a3-go-cache. Capsule maintainer
owns upgrade/removal; ABI/toolchain changes require their own review. Current
G3a2 hashes remain historical at reviewed commit c4d3c33; G3a3 provenance will
pin canonical 080e9203c6c96d1494ea3a52e8855816fec3fa38. New G3a3 independent review
has its own maximum three passes; earlier review budgets/verdicts are unchanged.
Full Gate3 remains IN_PROGRESS — TRENDING_GOOD; Gate4+ and child execution BLOCKED.


## G3a3 local evidence and handoff — 2026-10-15

Status: `PASSED` for local implementation verification; fresh G3a3 independent
review is `BLOCKED` pending dispatch. Full Gate3 remains
`IN_PROGRESS — TRENDING_GOOD`; Gate4+ and product admission remain `BLOCKED`.
This increment does not implement the full passive model or full trace oracle.

Implemented constructor/begin/applyReply/value-snapshot use only fixed arrays and
already-validated wire frames. The sole pending request is privately copied.
Rejected operations preserve all private state, confirmed bytes and pending data.
A settled failed/indeterminate write consumes its generation and operation ID but
cannot promote its candidate. Each kind is attempted at most once; terminal
closes submission regardless of outcome. Terminal preserves the exact confirmed
runner prefix and matches an attempted runner's identity even when that runner
publication failed. Direct preparation-to-terminal is valid with nonzero absence
bytes, whose real custody remains outside this model. `applyReply` is simulated
accepted control application, not mere worker reply arrival or observed fsync.

Positive tests cover 24 runner/terminal/disposition combinations (including no
runner attempt), two uncertain preparation outcomes, independent changed valid
bindings/process/operation IDs, private pending ownership and value snapshots.
Negative tests include nil/zero receivers, invalid frozen bindings, exact next
generation and freshness, kind ordering/retries/fourth writes, overlap, substituted
requests, replayed/cross-attempt/candidate-swapped replies, every reply-byte mutation,
short/trailing replies, and terminal history invention/erasure/substitution.
Every refusal helper compares the entire private history before/after. Standalone
reply validation and repeated snapshots never settle the pending request. There
are no tests with live effects, sleeps, clocks, goroutines or subprocess creation.

TDD red was observed before adding any write-history behavior:

```text
# capsule.experiments/c5b19/tests [capsule.experiments/c5b19/tests.test]
tests/model_test.go:94:39: undefined: writeHistory
tests/model_test.go:96:12: undefined: newWriteHistory
tests/model_test.go:102:37: undefined: writeHistory
FAIL capsule.experiments/c5b19/tests [build failed]
```

All following Go commands ran in this experiment directory with the exact local
`/Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go`,
`GOCACHE=/tmp/c5b19-g3a3-go-cache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`:

- `go test ./... -count=1`: exit0, `ok capsule.experiments/c5b19/tests 0.276s`.
- `go test -race ./... -count=1`: exit0, `ok ... 1.312s`.
- `go vet ./...`: exit0, no diagnostics.
- `go build ./...`: exit0, no diagnostics.
- `git diff --check`: exit0, no diagnostics.

Each mutant below was applied separately, tested with
`go test ./tests -run '^TESTNAME$' -count=1`, then restored in a finally block.
All six compiled and exited1 through the named behavioral assertion:

| Disabled guard / change | TESTNAME | Retained failure excerpt |
| --- | --- | --- |
| Pending overlap guard | TestWriteHistoryRequestBindingAndRejectionOwnership | `model_test.go:431: invalid begin accepted` |
| Exact next-generation equality | TestWriteHistoryGenerationFreshnessAndOrdering | `model_test.go:240: invalid begin accepted` |
| Used operation-ID guard | TestWriteHistoryGenerationFreshnessAndOrdering | outcomes1/2/3: `model_test.go:264: invalid begin accepted` |
| Apply candidate for every outcome | TestWriteHistoryPositiveSettlementMatrix | `uncertain outcome promoted candidate or confirmed outcome lost exact projection` |
| Attempted-runner terminal absence identity | TestWriteHistoryTerminalContinuity | failed/indeterminate runner cases: `model_test.go:290: invalid begin accepted` |
| Replace exact pending reply validation with assumed confirmed outcome | TestWriteHistoryExactSettlementAndReplays | `model_test.go:305: invalid reply accepted` |

The overlap vector is an otherwise valid terminal with the exact next generation,
fresh operation and matching attempted-runner absence identity. Fresh-ID vectors
use an otherwise valid terminal after each runner outcome. Terminal-identity vectors
remain structurally valid and preserve confirmed projection. Thus these checks
exercise the intended history guards rather than incidental parse refusal.

Exact oracle.go SHA256 restoration was verified, followed by
`go test ./... -count=1`: exit0, `ok ... 0.201s`. No mutant remains. These six
checks are bounded sensitivity evidence, not exhaustive proof. Current source
hashes (G3a2 historical hashes remain attached to its reviewed c4d3c33 commit):

- `go.mod`: `5f40cde18c2d82fe5d57f3a8822377c12e473f1026f174165dfecd126bea3eeb`
- `tests/oracle.go`: `fe36b0504a4a69623b1f64e791487e35ae78869c8e1524ff131d9790d3180dc2`
- `tests/oracle_test.go`: `c505b8fea9df4059a503b683b916343a95261b2172436eaa0308fa4a108f15fe`
- `tests/model_test.go`: `b0f3b9d063c225eb887cecaf16f4058f0ed07ae8f14c3d92c49acacabb0a931e`

Raw logs live at `/tmp/c5b19-g3a3-<name>.log` and are ephemeral. The exact commands,
results and excerpts above are retained here; log hashes at the time of handoff:

- `red`: `6ede3099c141d7f697a673e89035e76ed1ee02641a7396536a59066773a31f5d`
- `green`: `3bedce5d7ccb8c646d14ea9c399e167553a7fdd22ad61a484a3e8db8b1a7a44a`
- `race`: `ecc4354fb360b922b3c4b8e5349cdd985d19eebaaa722605c8ec9d56dffb1ba9`
- `vet`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- `build`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- `restored`: `f2c3e8848befcc2dac325f73761b1eb4a24bb873ab439030e6b2833c310ca04e`
- `mutant-overlap`: `c80d550a77c6ee00138b51b39a7ed9282c04dd3e00e264f37976d2544f84130a`
- `mutant-generation`: `cff1cf44430f9d875ceb935d4f9c237a65cffe1396e98dedaac4f4ca0c753ce2`
- `mutant-fresh-id`: `31fbf454ffe5810c788c77f7de4a9e62839b4d6558b8006e88fe9456812bd428`
- `mutant-uncertainty`: `ffbc4b02b8bc062883cd4b4a1786d4943da2df976582d5cfbdb36dfc0e2653d1`
- `mutant-terminal-identity`: `92c4d719d0260b4e7ebd131c14089b3d61a899d1c33fc9d0fda5ae5632c46adb`
- `mutant-settlement-binding`: `dad42dc5b970ad1012317f0187a7ce66e7a54e9811994629032b5ab885631d97`

Deferred: actual control application/worker-arrival trace pairing, stop/start races,
clock/timing bounds, real creation/wait custody and absence observations, filesystem
publication/uncertainty, native/C conformance, full source/build closure and child
execution. No authority methods or pretend permission stubs were added. This
history cannot turn record presence into confirmation and has no import/recovery
API. The brain owns fresh review (max3 for G3a3), commits, linked PR publication,
exact immutable canonical evidence links and subsequent gate decisions.

## G3a3 independent acceptance

Status: `PASSED` for bounded write-history implementation, local verification and
fresh review instance 1 of 3, verdict **Ready**, with no actionable findings.
The reviewer examined the explicit working diff from archive base
`2274a6c7c751ded537541438f473e81ccd293457` and the source hashes in ORIGINS.
No implementation changed after that freeze. This acceptance note and the review
metadata are the only post-review edits. The reviewer independently ran offline
Go1.25.13 test/race/vet/build and verified source/reference/log hashes. The six
mutant logs were inspected, not independently rerun; race-test success is not a
claim of concurrent API safety. This projection is sequential and inert.

The canonical continuation retains the full report and independent preliminary
ledger under `.planning/c5b19-settlement/`; report SHA256
`949c324bd0a069f2cb63b06fb429a1c46537b81211a74351ad47d5e9ce72fb2a`. The archive PR links that canonical delivery.
Historical G3a/G3a2 reviews and limitations remain unchanged. Full Gate3 remains
`IN_PROGRESS — TRENDING_GOOD`; Gate4–6 and product admission remain `BLOCKED`.
The draft remains unfinished experiment work, with no child execution authorized.

## G3a4 event-envelope and lane-framing conformance

Status: `PASSED` for bounded implementation and local checks; fresh independent
review is `IN_PROGRESS — TRENDING_GOOD` (not yet accepted). Full Gate3 remains
`IN_PROGRESS — TRENDING_GOOD`; child execution, Gate4–6 and product admission
remain `BLOCKED`. Continue from exact archive head
`6575898a32ff4a3d24ca4c757f42b1807798a372` and canonical reference
`2aefb15ee45018bb1045e711c77a0c7bc9f4c54d`. Earlier review counts and historical
source/log hashes remain unchanged; this is a distinct G3a4 delta.

The accepted pre-implementation scope is a pure 256-byte event-envelope decoder
and bounded lane-framing checker in existing `tests/oracle.go`, with tests in
existing `tests/oracle_test.go`. The exact Gate2 packet's raw-trace fields are
mechanically decoded at their fixed big-endian offsets, including signed32
syscall result and errno. All decoded arrays are value-owned. Errors return a
zero event; no caller memory is retained or changed. Valid bindings are checked
using the existing obligation validator, but the event digest covers only its
exact Bindings[240], not the full obligation preimage. Timebase must match the
caller's exact nonzero expected pair. Magic/version, lane1–3, kind1–29,
outcome0–3, application0–2 and all ten reserved zero bytes are enforced.

The finite lane checker rejects empty, partial, over-capacity and mixed-lane
input before granting envelope acceptance. Caps are32768 control,1024 worker,
64 harness. It checks exact lane-local sequence continuity with overflow refusal
and the private nondecreasing control tick watermark. Equal control ticks are
preserved; it never sorts or merges lanes or carries state between calls.
Gate2 does not fix the writer's first index to0 or1. The API therefore requires
an explicit trusted `firstSequence` parameter, never inferred from the raw
input. This establishes continuity only relative to that parameter, not complete
capture. Future writer/oracle integration must resolve its expected origin.

Envelope acceptance is **not** event semantic validity or a full-case pass.
The literal deliberately carries a harness-kind value on control plus arbitrary
non-common fields to make this boundary observable. Kind28 can also decode;
that does not make a trace fault passing evidence. Per-kind required/forbidden
fields and lane ownership, captured-frame pairing, operation/candidate matching,
received/applied pairs, complete captures, causal transitions, clocks/bounds,
real custody/absence and native/store/build/run closure remain deferred. Existing
writeHistory is untouched and disconnected. No start/stop/permission/completion/
release method or simulated lifecycle effect is added.

BUILD-NARROWLY dependency-policy record: applicable ecosystem row is C5b19
prospective Supervisor control/storage lane exchange (ADOPT-PLATFORM /
BUILD-NARROWLY). Trust class is synthetic test/evidence only; exact locally cached
Go1.25.13 and standard-library BSD-style primitives are the entire dependency
graph. No dependency, source-manifest, module, go.sum or platform API addition.
Only finite caller-owned byte slices are read, with per-lane iteration/input
caps; no process, clock, filesystem, network, credential, user data, service,
signal, wait, store, lock or goroutine effects occur in these functions/tests.
Refusal has no state mutation. Malformed/substitution/size/overflow/restoration
checks below establish the bounded policy; Capsule maintainer owns upgrade or
removal. The separately patched canonical Go toolchain does not change this
frozen archive pin or admit any runnable host profile.

### G3a4 test-first and verification evidence

Every command used this exact offline prefix from this experiment directory:

```sh
GOCACHE=/tmp/c5b19-g3a4-go-cache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go
```

Before implementation, `test ./... -count=1` failed compilation on the expected
missing symbols. Retained excerpts: `tests/oracle_test.go:596:10: undefined:
eventEnvelope`, `:609:14: undefined: decodeEventEnvelope`, and `:728:15:
undefined: validateLaneEnvelope`; final line `FAIL [build failed]`. No implementation
was present at this point. The command wrapper then encountered zsh's read-only
`status` variable while attempting to report the exit code; the actual Go red
output was already captured, and subsequent commands use `result_code`.

After implementation, `test ./... -count=1`: exit0, `ok ... 0.260s`.
`test -race ./... -count=1`: exit0, `ok ... 1.786s`.
`vet ./...`: exit0, no diagnostics. `build ./...`: exit0, no diagnostics.
`git diff --check`: exit0. No fixture or child was executed. Race-test success
is not a claim of concurrent API safety or live control behavior.

The literal256-byte known answer was assembled independently with Python
struct big-endian encoding and hashlib; it asserts every decoded field,
negative signed values and high unsigned values. The binding known answer is
`7a06ffea981ff10e3292aaf1ac5ea6e6b913648f4e02d965f27da588072009c9`.
Tests cover every shorter length, trailing byte, all reserved bytes, unknown
closed-code boundaries, all1044 known lane/kind/outcome/application combinations,
all ten individually changed valid/zero bindings, representative duplicate ID
and digest bindings with matching raw hashes, stale/full-obligation hashes,
nonzero exact timebase, zero/max-u64 values and copied ownership.
Lane tests cover exact cap/cap+1 for every lane at origins0/1/123456789, unknown
lane, empty/partial/trailing inputs, every position in a3-record stream for
sequence gap/duplicate/mixed lane/malformed frame, adjacent reorder, max-to-zero
wrap, a single MaxUint64 index, equal/regressed control ticks and independence
of worker/harness observations. These are envelope streams, not valid causal
traces, timing evidence or the deferred paired-wait simulation.

### G3a4 targeted mutation sensitivity

Each temporary source mutation below was applied alone, then ran
`test ./tests -run '^TESTNAME$' -count=1`. All compiled and exited1 through the
intended assertion. Exact original bytes were restored in a finally block after
each check. No mutant remains; selected sensitivity is not exhaustive proof.

| Mutation | TESTNAME | Failing assertion |
| --- | --- | --- |
| binding | TestEventEnvelopeRefusesMalformedCommonFields | `invalid envelope returned` |
| reserved | TestEventEnvelopeRefusesMalformedCommonFields | `invalid envelope returned` |
| sequence | TestLaneEnvelopeSequencesAndOverflow | `wrong sequence accepted` |
| capacity | TestLaneEnvelopeCapsAndFraming | `cap+1 accepted` |
| control-tick | TestLaneEnvelopeControlTickOrderAndIndependence | `control tick regression accepted` |
| signed-offset | TestEventEnvelopeKnownAnswerAndOwnership | `decoded fields =` |

Restored oracle.go SHA256: `4d7010b67089bd8d25e3c6f35101e9652c66e7147bcb5210e2103b3314f34f4b`.
Restored `test ./... -count=1`: exit0, `ok ... 0.306s`.

Current source hashes (older slice hashes remain historical):

- `go.mod`: `5f40cde18c2d82fe5d57f3a8822377c12e473f1026f174165dfecd126bea3eeb`
- `tests/oracle.go`: `4d7010b67089bd8d25e3c6f35101e9652c66e7147bcb5210e2103b3314f34f4b`
- `tests/oracle_test.go`: `d134a318eb49335c3113e35fb42928ebc427022612413b7925c5fbe514cdc234`
- `tests/model_test.go`: `b0f3b9d063c225eb887cecaf16f4058f0ed07ae8f14c3d92c49acacabb0a931e`

Raw `/tmp/c5b19-g3a4-<name>.log` files are ephemeral; commands/results/excerpts
above and these hashes are the retained evidence:

- `red`: `27bce6238496353a53786c0a68e97ba0e87c07a3fd5915fc138c8c4e816f6737`
- `green`: `d836e56b1539e13fc90fa86073176f516cbda85c56794e58e9ae5dc394594ff6`
- `race`: `61e2fa7c65cf037fa1b7a2ed92663c87ae223b6a2d8db13d4a457f3cba67c8c5`
- `vet`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- `build`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- `restored`: `130be73d22e5fbaa7861f8e425060473e1ecbab5df11822a2c832305cded9cd2`
- `mutant-binding`: `0b8d3648d168be5f7126fa8130e435c18c9fd9da3d4168be020270c363cb2ee3`
- `mutant-reserved`: `bdb95daab4d075d064532a02e43637e8a823d7ad89f66d5fd7cfc03b69dd8352`
- `mutant-sequence`: `13973a49f9b314d1322adf59eb68d946391524f6abf7fa46ca3271b23d4db837`
- `mutant-capacity`: `444b5cfa796bab55d7bbd79e23e0cfbecc30e2e2bc0f1a782acdcdc607a76ef7`
- `mutant-control-tick`: `24e60bd01fb053f5d021ae059ceede20ed8b8a922516feac71d043f659d81388`
- `mutant-signed-offset`: `b3f74138f091cd50b6be719499cd6f9242e1c7d39e8d561a87c9cd760b77cfb9`

Fresh independent review of this exact G3a4 delta is pending (max3 instances).
Brain owns source freeze, review reconciliation, commits, both PR destinations,
immutable canonical links and any later gate decision. No child execution is
authorized by this increment or its eventual acceptance.

### G3a4 acceptance

PASSED: fresh independent review instance1/3 returned **Ready**, no actionable
findings. The reviewer independently ran exact offline test/race/vet/build,
verified source/reference/log hashes and inspected all mutation logs; mutants
were not independently replayed. Full report retained in canonical
`.planning/c5b19-events/review-1.md`, SHA256 `9b4a00d4eaedfe9abfe17de33d5fcef38dc6849086f8212f13b826d794647f64`.
Reviewed oracle/test bytes are unchanged; only acceptance metadata was appended
after freeze. Publication is owned by the Brain. Full Gate3 remains
IN_PROGRESS — TRENDING_GOOD; child execution, Gate4–6 and product admission BLOCKED.

## G3a5 event field shape and lane ownership

Status: `PASSED` for bounded implementation and local verification; fresh
independent review is `IN_PROGRESS — TRENDING_GOOD` (pending). Full Gate 3
remains `IN_PROGRESS — TRENDING_GOOD`; child execution, Gates 4–6 and product
admission remain `BLOCKED`. Archive baseline is
`3e26b809a40832a3351fdc6b5e0ffc1ef0094792`; canonical reference is
`fe3d22c84b5d41e0a4edbfacb531563040e16995`. Earlier review counts, limitations
and source/log hashes stay historical and unchanged.

The accepted pre-implementation scope adds only `decodeEventFields`, an opt-in
raw-byte wrapper around the unchanged G3a4 envelope decoder. A visible 29-kind
field/lane table permits only the named non-common fields. A fixed presence
mask rejects every forbidden nonzero field. Required operation tuples contain
nonzero operation/request/candidate identifiers and generation 1 through
2^53-1. Identity-bearing events require nonzero identity and PID 1 through
2^31-1. The spawn-result PID may also be zero, with no guessed syscall success
relation. Outcome-bearing records require outcomes 1–3; application decisions
on kind 8 require 1 or 2. Transport kinds 5–8 require a nonzero record digest
exactly for confirmed outcome; store kind 27 always has zero record digest.
Store-edge sites are exactly 1–4. Nonzero wait status requires a result matching
the recorded PID; zero wait status remains allowed. Signed syscall/errno fields
are preserved without guessing result/errno success rules. Common tick/anchor
scalars can be zero; this local check does not establish observation presence.
Every error returns a zero event. Caller bytes and returned arrays are independent.

The supported matrix is the Gate2 field table interpreted within these explicit
limits: payload-free harness kind 29 only; complete represented replies for both
kind 8 decisions; no mapping for optional harness identity or arbitrary malformed-
reply diagnostics. Refusing those unmapped variants means unsupported by this
subset, not universally forbidden by the whole frozen packet. The existing
syntactic envelope API remains unchanged. No new lane walker, write-history
settlement, authority method, source file, native code or live effect is added.

A locally accepted absence shape without a prior wait remains insufficient
absence evidence. A locally accepted trace-fault shape is still failure evidence
for the future case oracle. Field acceptance does not verify raw sidecars,
request/candidate equality, received/applied or wait pairs, custody, terminal
status bits, causal transitions, clocks/bounds, real storage confirmation,
completion or release. These remain later work; no first-run gate is opened.

Dependency-policy record: the C5b19 prospective Supervisor control/storage lane
exchange row recommends ADOPT-PLATFORM / BUILD-NARROWLY. This increment uses
only BUILD-NARROWLY fixed parsing, the already-pinned Go 1.25.13 standard library
and inherited BSD-style toolchain provenance. No dependency, go.sum, module,
platform API, frozen manifest entry or product import is added. Input is exactly
256 bytes before the fixed 29-row and 14-field checks. No allocation proportional
to unchecked input size occurs. Trust class is test/evidence only, authority is
none beyond interpreting owned synthetic bytes, and refusal changes no state.
There are no child/guest, process-target, signal/wait, filesystem/store, network,
credential, real-clock, service, user-data or goroutine effects in new code/tests.
Capsule maintainer owns upgrade/removal. Offline reproduction, boundary faults,
mutation sensitivity and exact restoration are retained below.

### G3a5 test-first and verification evidence

Every Go command used the exact locally cached toolchain from this experiment:

```sh
GOCACHE=/tmp/c5b19-g3a5-go-cache GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off /Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go
```

Before implementation, `test ./... -count=1` exited 1 with missing-symbol
compiler errors, including `tests/oracle_test.go:938:11: undefined:
decodeEventFields`, followed by `FAIL [build failed]`. The new wrapper did not
exist. After implementation, the same command exited 0 (`ok ... 0.261s`).
`test -race ./... -count=1` exited 0 (`ok ... 1.795s`). `vet ./...` and
`build ./...` exited 0 with no diagnostics. `git diff --check` exited 0.
Ordinary compiler/unit-test execution did not execute an experiment child.

Fixtures independently transcribe byte offsets from the packet into test-owned
bytes, not implementation masks or production encoders. The unchanged G3a4
literal binding hash anchors common fields. All 29 kinds are tested across all
three lanes; all 31 supported kind/lane shapes preserve the envelope fields.
Every forbidden non-common field is injected independently. Positive and negative
cases cover required tuple/identity members, generation 0/max/max+1, PID 0/max/
max+1, all represented reply outcomes with both kind 8 decisions, missing/extra
record digests, all four store sites and invalid boundaries, confirmed store
outcome without a record digest, zero and nonzero wait status with matching or
wrong returns, signed spawn/errno observations, zero scalar observations,
envelope refusal composition, zero error results and ownership. Existing G3a4
broad syntax tests stay unchanged. No syscall success or causal pass is inferred.

### G3a5 targeted mutation sensitivity

Each one-at-a-time source mutation ran `test ./tests -run '^TESTNAME$' -count=1`.
All eight compiled and exited 1 through the intended assertion. A finally block
restored exact original source bytes after each test; no mutant is retained.
These are selected guard-sensitivity checks, not exhaustive proof.

| Mutation | TESTNAME | Retained failing assertion |
| --- | --- | --- |
| lane | TestEventFieldsAllKindsAndLanes | `invalid event fields returned` |
| forbidden | TestEventFieldsEveryForbiddenField | `invalid event fields returned` |
| tuple | TestEventFieldsRequiredTupleAndIdentity | `invalid event fields returned` |
| identity | TestEventFieldsRequiredTupleAndIdentity | `invalid event fields returned` |
| store-record | TestEventFieldsStoreSitesAndOutcome | `store outcome with zero record digest refused` |
| reply-coupling | TestEventFieldsReplyOutcomesAndDecisions | `invalid event fields returned` |
| store-site | TestEventFieldsStoreSitesAndOutcome | `invalid event fields returned` |
| wait-return | TestEventFieldsWaitAndSpawnLocalShapeOnly | `invalid event fields returned` |

Restored `oracle.go` SHA256: `d82c587990d8516e89b442d1d89707fed7a2114a6a906c9b76a624dfd39fd114`.
Restored `test ./... -count=1`: exit 0, `ok ... 0.236s`.

Current source hashes (older slice hashes remain historical):

- `go.mod`: `5f40cde18c2d82fe5d57f3a8822377c12e473f1026f174165dfecd126bea3eeb`
- `tests/oracle.go`: `d82c587990d8516e89b442d1d89707fed7a2114a6a906c9b76a624dfd39fd114`
- `tests/oracle_test.go`: `fb643536635b8e73fb2c2d52aeae782b7350162613b09577a01cbc50f34ad410`
- `tests/model_test.go`: `b0f3b9d063c225eb887cecaf16f4058f0ed07ae8f14c3d92c49acacabb0a931e`

Raw `/tmp/c5b19-g3a5-<name>.log` files are ephemeral. Commands, results and
excerpts above remain retained alongside these log hashes:

- `red`: `c813e98a946e71940b4f769e12c9324bfce187715ade36a9212d44b6f9143ae1`
- `green`: `a4b3ab9dfeb04a6f059fb0092c9c81d86645d4d11c1f8ab0b9c2e51364ea0309`
- `race`: `717cd6c8ae93adf9f48fa127a2e9e7a28e4bfe9daf674e945942dcffbd0667f3`
- `vet`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- `build`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- `restored`: `d4710b8cb96e035d9ccca9bf8620476fefee4534d99030c3f86b19cf9b9690e2`
- `mutant-lane`: `29ae5a6845eae5df27ee1b356a9386ceb217af2ed139f10d6ede00338236614e`
- `mutant-forbidden`: `98178f3cb4655f68fda1e47e6a05f3a1131ebdea0bb5b49ae88ff8112732b9aa`
- `mutant-tuple`: `6edd6c920b7b2f93671b404a3baefd08bc95e439b6875af8f0fa4ebdfc130471`
- `mutant-identity`: `0b5d11e9b80f68774567d0bf51273cc9f951054c68f48b641e2b05aa173b0765`
- `mutant-store-record`: `42456a617960b494d1f27f6ba9c465b2467f71b89fc1cf3c34f1b06f4410a153`
- `mutant-reply-coupling`: `3263d47b28e8d3ff7770616d2edccae276a5fbdeb4e8d50e2bb11bf8a8c93eed`
- `mutant-store-site`: `af6360cfdad899c260bd9fa56ea15446665cd85f72d2fca561df5fc3797cfa75`
- `mutant-wait-return`: `d873c5274437121fc066f0d03b7b905915abd28c6e2327038294ff95f3c153a7`

Fresh independent review of this distinct G3a5 delta is pending (maximum three
instances). Brain owns source freeze, review reconciliation, both PR destinations,
commits and exact immutable canonical links. Prior acceptance is not reused as
review of these bytes. All lifecycle execution and admission gates stay closed.

### G3a5 acceptance

PASSED: fresh independent review instance 1 of 3 returned **Ready**, no actionable
findings. The reviewer independently ran exact offline test/race/vet/build and
verified source/reference/log hashes. Mutation and canonical CI results were
inspected as retained evidence, not rerun. Full report retained canonically at
`.planning/c5b19-event-fields/review-1.md`, SHA256 `2d3d7cba6b135a4dc42d6ae7dfadc1927e257482dd5127d909f1f5a9acc1c940`.
Reviewed Go/test bytes remain unchanged; only acceptance metadata was appended
after freeze. Brain owns immutable publication. Full Gate 3 remains
IN_PROGRESS — TRENDING_GOOD; child execution, Gates 4–6 and admission remain BLOCKED.

## G3a6 captured-frame sidecar correspondence

Status: PASSED for bounded local implementation and verification; independent
review and publication remain IN_PROGRESS — TRENDING_GOOD. Full Gate 3 remains
IN_PROGRESS — TRENDING_GOOD; child execution, Gates 4–6 and admission remain BLOCKED.

Defensive scope: owned inert synthetic in-memory bytes and ordinary offline Go
compiler/unit-test processes only. No C5b19 native fixture, child, guest, signal,
wait, live clock/store/network, credentials or user data. Continue archive head
7aac77de36e33059ef0759b44ca02ab5ad080343; canonical reference is merged #403 at
e1a966e7c6f18665784984e97b6697cc472cb288. The frozen Gate2 packet, ABI/manifest,
Go1.25.13 module, normative model, previous source prefixes and historical ORIGINS
values remain unchanged. The C5b19 reuse row permits this narrow standard-library
parsing/SHA256 composition; no new primitive, dependency or authority is introduced.

### Supported correspondence contract

`capturedFramePair` is an in-memory selection of raw event, request and reply
bytes, not a new serialized format. `validateCapturedFrame` returns only an error:

- Kind3/control1 binds exact397-byte request, operation/generation, SHA256 of
  request body `[8:397]` and exact68-byte candidate `[305:373]`; reply must be empty.
- Kind5/worker2 and kind7/control1 bind exact98-byte reply plus exact397-byte
  request context. Existing `validateReply` independently validates request tuple,
  body hash and expected395-byte candidate-record hash. Event outcome and record
  digest must match the raw reply; failed/indeterminate digests remain zero.
- Existing `decodeEventFields` and `decodeRequest` enforce the lower-level shapes.
  All other event kinds refuse. Inputs are neither changed nor retained.

`validateCapturedFrames` checks at most9 supplied pairs, at most3 per category,
and at most3 distinct operation anchors across the selection. Same-category
repeated operation IDs refuse even with changed generation. Shared operation IDs
across categories require byte-identical request anchors; supplied worker5 and
control7 peers additionally require byte-identical replies. Missing pair members
refuse. The empty selection still requires valid frozen bindings and nonzero
timebase, but supplies no evidence. Pair order and lane sequence are not inferred.

A reply's request anchor is context, not proof of worker receipt or captured kind3.
No corresponding event number is invented for worker-received-request capture.
Request-only, worker-only or received-only selections are supported; dropped,
pending and incomplete paths are not silently converted into a full-roundtrip
requirement. Omitting a whole pair cannot be detected by this API. Historical
fresh-operation/kind/generation ordering stays in the separate model/history layer.

### Local tests and verification

Seven new tests use independent literal offsets and existing independently-built
request/reply vectors. They cover all three operation kinds, both terminal identity
shapes and dispositions, all three outcomes, both reply categories, matching peers,
request-only/worker-only/received-only/empty selections and nine valid pairs.
Negative coverage includes each event tuple/hash/outcome/record comparison,
whole-frame versus body hash, valid changed candidate with stale event digest,
raw header/role/kind/hash/length substitution, nil/short/long members, forbidden
reply on request, unsupported matching kind8, wrong lane/common/frozen context,
repeated category IDs, fourth category capture, fourth distinct anchor spread
across categories, missing members, ambiguous anchors and differing reply peers.
Inputs and unrelated pending history are unchanged on success and refusal;
previous field API acceptance remains explicitly independent.

All commands ran in this experiment directory with
`GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOCACHE=/tmp/c5b19-g3a6-go-cache`
and `/Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go`.

| Command | Result |
| --- | --- |
| `test ./... -count=1` before implementation | exit1, undefined capturedFramePair/validateCapturedFrame/validateCapturedFrames |
| `test ./... -count=1` after implementation/final test additions | exit0, package tests passed (0.278s) |
| `test -count=1 ./...` after mutation restoration | exit0, package tests passed (0.373s) |
| `test -race -count=1 ./...` | exit0, package tests passed (1.819s) |
| `vet ./...` | exit0, no diagnostics |
| `build ./...` | exit0, no diagnostics |

An initial red command was mistakenly run from the archive repository root and
failed module discovery; it was corrected to this module before implementation.
That setup error is not the red evidence. The retained red log demonstrates the
missing APIs. No gate or test was weakened to obtain green results.

### Targeted guard mutations and restoration

One mutation at a time ran `test ./tests -run '^TESTNAME$' -count=1`. Each compiled
and exited1 through its intended test assertion. A finally block restored exact
original source bytes after every mutation; no mutant remains. These are selected
sensitivity checks, not exhaustive proof.

| Guard removed or loosened | TESTNAME | Observed refusal assertion |
| --- | --- | --- |
| tuple | TestCapturedFrameEventCorrespondence | `invalid captured pair accepted` |
| request-hash | TestCapturedFrameEventCorrespondence | `invalid captured pair accepted` |
| candidate-hash | TestCapturedFrameEventCorrespondence | `invalid captured pair accepted` |
| outcome | TestCapturedFrameEventCorrespondence | `invalid captured pair accepted` |
| record | TestCapturedFrameEventCorrespondence | `invalid captured pair accepted` |
| category | TestCapturedFrameRejectsUnsupportedEventsAndContext | `invalid captured pair accepted` |
| lane | TestCapturedFrameRejectsUnsupportedEventsAndContext | `invalid captured pair accepted` |
| duplicate | TestCapturedFramesCapsAndDuplicates | `duplicate category operation accepted 3` |
| caps | TestCapturedFramesCapsAndDuplicates | `category cap not enforced 3` |
| anchors | TestCapturedFramesPeerEquality | `ambiguous request anchors accepted [3 5]` |
| peers | TestCapturedFramesPeerEquality | `disagreeing worker/control replies accepted` |

Current implementation hashes (older slice hashes remain historical):

- `go.mod`: `5f40cde18c2d82fe5d57f3a8822377c12e473f1026f174165dfecd126bea3eeb`
- `tests/oracle.go`: `5106897e28cfadd491f4080c1c8d2cd3901fc49bbafe9ce8900924e35adac46e`
- `tests/oracle_test.go`: `a44445ff7cf4bbef309205971eb914fead4dcd93ac45b40d499bef66cea42ea4`
- `tests/model_test.go`: `b0f3b9d063c225eb887cecaf16f4058f0ed07ae8f14c3d92c49acacabb0a931e`

Raw `/tmp/c5b19-g3a6-<name>.log` files are ephemeral; commands, results, excerpts
and hashes are retained here and in ORIGINS. Log SHA256:

- `red`: `51cd1433dc9adb2d07c359001fe36eba1a5395300349112e8191705f54667e7e`
- `green`: `8aa6efdf3a3c9270a2dd274117fdb9f3a1b5d56698c6278841a406615697b79f`
- `restored`: `33bbd8e4efefa78d2115334a95550c4a72afa3f16eb60f820e1c41627f6f3890`
- `race`: `33f3a509f3dc4da9d9da9b3e3f992d22c74c9615ad96ef14f1fa5aa0eaae6157`
- `vet`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- `build`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- `mutant-tuple`: `e9fc8dfa750eaf88d7871519fe221cf137f59375c8306ec41719e241e641b132`
- `mutant-request-hash`: `7d35989982688149b6da3572049de04faae1bd1c9d8216aa07bca49b2c34ee5a`
- `mutant-candidate-hash`: `a9a19d8b9a1c1f93f4488ac8898ac42d02d3ad825d72cf6ea042eee0fc3cb567`
- `mutant-outcome`: `68a70087b352ca6901b958a3d1a27ce4aa8a3f706c6e4cc8bb644964daf29cc1`
- `mutant-record`: `b999141d8e5df4f32549a52ded85030a25f92792ffe33e82f8f1f49704a6959d`
- `mutant-category`: `7fefef9fb36d67687efb0bc25794fd4e001ebcef0374fcb62cb2fc0cda0b7941`
- `mutant-lane`: `afd4a753c7ea049438f67301fd007642d402cd67789c821cdf6a792afd2cd7f5`
- `mutant-duplicate`: `2392adbec59a0dec2b94da1f6555d34b41e917884d8319a1d28bda1ab72bdccd`
- `mutant-caps`: `806f97312fa2b8376872d0678b0878ee5499510e07a15b88b8bd13b608ce097d`
- `mutant-anchors`: `8aeb8493b8f49415a764e0a217612d30e57e073e828b8a5a69c9dc3eb5845475`
- `mutant-peers`: `25aadfe56dca600e481a58e27e977cf5b2d774ace53d370932e1a4af837b0b38`

### Limits and next boundary

This is represented well-formed local byte correspondence. Arbitrary malformed/
rejected reply diagnostics remain unsupported; the packet does not freeze their
encoding here. No kind8 application, received/applied pair, expected projection
from actual process observations, durable snapshot, capture completeness/origin,
lane sequence, syscall semantics, causal/timing or full-case verdict is checked.
No start, settlement, storage durability, absence, completion or capacity authority
is granted. Later composition must close received/applied ordering and model
transitions before confirmation claims. Child execution remains separately gated.

Brain owns fresh independent review (at most three instances for this distinct
slice), source freeze, canonical/archive publication and immutable cross-repository
pins. Prior review verdicts do not review these new bytes.

### G3a6 independent acceptance

PASSED: fresh independent review instance1/3 returned **Ready**, no actionable
findings. Reviewer independently ran exact offline Go1.25.13 test/race/vet/build
and both repository diff checks; verified frozen hashes, prior source/provenance
and retained log hashes. Red/mutation and canonical CI logs were inspected, not
replayed. The caps mutant checks combined cap sensitivity, not each redundant
cap independently. Report retained in canonical .planning/c5b19-frame-sidecars/review-1.md,
SHA256 `999b894f06fa2c327320b951e5e28ad669e8ba31e346e0602b334dc10a09b692`; final canonical commit/PR linkage is recorded in archive PR38.

Reviewed Go/test bytes remain unchanged; only this acceptance paragraph and G3a6
review metadata were appended after freeze. Full Gate3 remains IN_PROGRESS —
TRENDING_GOOD; child execution, Gates4–6 and product admission remain BLOCKED.
No child fixture ran. Next bounded work: received/applied correspondence before
full model and timing composition.

## G3a7 received/applied correspondence increment

Status: PASSED for bounded implementation and local verification. Fresh independent
review/publication remain IN_PROGRESS — TRENDING_GOOD. Parent full Gate3 remains
IN_PROGRESS — TRENDING_GOOD; child execution, Gates4–6 and product admission stay BLOCKED.

### Question and defensive scope

Can selected complete kind7 receive records and kind8 decision records be bound to
exact captured request/reply bytes, with local ordinal/numeric consistency, without
pretending to validate control settlement? Only owned inert synthetic in-memory
bytes and ordinary offline compiler/unit tests are used. No native fixture, child,
guest, lifecycle/signal/wait, clock, live store/network, credentials or user data.
This is non-production experiment code with no product imports or new dependencies.

Canonical reference commit041b6d4e04df9667e6217f57df26f04eec7d2ddc; continued archive
head14365fb4ba5d1525285406ae90feb1abdcc46269. The frozen Gate2 packet, ADR47 and C5b19
BUILD-NARROWLY reuse row govern; Go1.25.13 and the source manifest are unchanged.

### Implemented contract and limits

The additive error-only receivedAppliedPair API contains Received capturedFramePair
and raw Applied bytes. It composes the prior exact sidecar validator, requires
received kind7 and strict applied kind8, and compares Operation, Generation,
RequestDigest, CandidateDigest, Outcome and RecordDigest. Both application codes1/2
and outcomes1/2/3 remain represented values, not correctness verdicts. Required
sequence ordering is received < applied; tick ordering is received <= applied.
Gaps, zero origins/ticks and same-tick ordering are allowed; direct comparisons
avoid overflow and invent no consecutive-event requirement.

A bounded list accepts0..3 pairs, validates bindings/nonzero timebase even empty,
refuses repeated Operation IDs including changed generation, and requires unique
control sequence values plus nondecreasing ticks in sequence order across all
represented events. Input order is irrelevant and caller bytes are never sorted
or retained. Missing members refuse; omitted whole pairs remain undetectable.

This is supplied-subsequence consistency only. It does not prove application code1
correctly settled, code2 latched fatal, actual C5b18 transitions, stop/apply ordering,
full capture completeness, clock/deadline bounds, worker receipt, durable snapshot,
expected process projection, native syscall semantics, durability or lifecycle
claims. Arbitrary malformed/truncated rejected-reply diagnostic encodings remain
unsupported rather than redefined. Prior field/sidecar/history APIs stay unchanged.
Next bounded work is explicit pending-write/control-state composition before full
causal/timing and snapshot checks; a successful code1 pair is not confirmation.

### Verification and selected mutation evidence

Binary `/Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go`,
`GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOCACHE=/tmp/c5b19-g3a7-go-cache`, cwd this
experiment directory. Meaningful `test -count=1 ./...` compiler-red exited1 with
undefined receivedAppliedPair/validators before implementation. Green after final
test fixture refinement exited0 (0.568s). Restored `test -count=1 ./...` exited0
(0.320s), `test -race -count=1 ./...` exited0 (1.858s), `vet ./...` and `build ./...`
exited0 with no diagnostics. `git diff --check` passed.

Seven added tests independently encode packet offsets and cover all operation
shapes, outcomes and decisions; exact tuple/hash/record equality; wrong kinds,
lanes/context/forbidden fields; malformed/short/extra members; ordering gaps/zeros/
uint64 boundaries; <=3 cap; operation and all cross-role sequence reuse; cross-pair
tick regression and unordered valid input; nonmutation and opt-in preservation.

Fourteen selected compiled mutants each failed their targeted assertion. Source
was restored byte-for-byte after each, with restored offline checks above. The
cap mutant relaxes the cap and enlarges its fixed metadata array to avoid using an
out-of-range panic as the signal. The cross-tick mutant removes both directional
comparisons; both list orders are exercised. Exact replacement strings are in
`/tmp/c5b19-g3a7-mutations.json`; raw logs are ephemeral, retained excerpts/hashes
below describe selected guard sensitivity, not exhaustive protocol proof.

| Mutant | Target test (`go test ./tests -run '^TEST$' -count=1`) | Result |
| --- | --- | --- |
| tuple | `TestReceivedAppliedExactCorrespondence` | exit1, intended assertion |
| request-hash | `TestReceivedAppliedExactCorrespondence` | exit1, intended assertion |
| candidate-hash | `TestReceivedAppliedExactCorrespondence` | exit1, intended assertion |
| outcome | `TestReceivedAppliedExactCorrespondence` | exit1, intended assertion |
| record | `TestReceivedAppliedExactCorrespondence` | exit1, intended assertion |
| sidecar | `TestReceivedAppliedKindsContextAndMembers` | exit1, intended assertion |
| received-kind | `TestReceivedAppliedKindsContextAndMembers` | exit1, intended assertion |
| applied-kind | `TestReceivedAppliedKindsContextAndMembers` | exit1, intended assertion |
| pair-sequence | `TestReceivedAppliedLocalOrder` | exit1, intended assertion |
| pair-tick | `TestReceivedAppliedLocalOrder` | exit1, intended assertion |
| operation-reuse | `TestReceivedAppliedSelectionCapsAndReuse` | exit1, intended assertion |
| cap | `TestReceivedAppliedSelectionCapsAndReuse` | exit1, intended assertion |
| sequence-reuse | `TestReceivedAppliedSelectionCapsAndReuse` | exit1, intended assertion |
| cross-ticks | `TestReceivedAppliedSelectionTickOrderAndInputOrder` | exit1, intended assertion |

Representative failures: `invalid received/applied pair accepted`, `four pairs
accepted`, `reused operation accepted`, `control ordinal reused`, and `cross-pair
tick regression accepted`. Initial cross-tick mutation construction was rejected
by Go vet for redundant false expressions; it was corrected before the compiled
assertion-failure run and is not counted among the fourteen. That setup log has
SHA256 `cde9086ea91861c64a469a543832059da03116d2e472dcb36eb73f1c36b5abcc`.

All prior oracle/source-test byte prefixes, go.mod/model_test.go bytes and parsed
historical ORIGINS values are preserved. No reviewed prior slice is recertified.
Fresh review is pending instance1/3 for this distinct slice, owned by the Brain.

Implementation/source SHA256:
- `go.mod`: `5f40cde18c2d82fe5d57f3a8822377c12e473f1026f174165dfecd126bea3eeb`.
- `tests/oracle.go`: `b9cf1d6c311da52062eb86aec40f2e1cce1f03767bfbb5f6686a23d4746672bb`.
- `tests/oracle_test.go`: `2ae581d0ff919974d73319fd953580f878435ae4693a65186e276a4d081fabf6`.
- `tests/model_test.go`: `b0f3b9d063c225eb887cecaf16f4058f0ed07ae8f14c3d92c49acacabb0a931e`.

Unchanged canonical reference SHA256:
- `docs/C5B19_GATE2_IMPLEMENTATION_PACKET.md`: `65c885425298ce056f8619c5d0837f97ba54dee91c025fea5621a2d75d5ef4f0`.
- `internal/execution/teardownpassive/types.go`: `249b7ef054134f47974bf769c3fb37309b867b1be42ae53c18baf23dc8bacfd0`.
- `internal/execution/teardownpassive/model.go`: `1e3a8be8527554d3953d494086c5313ceeca5806b40a7661ab488717f4a94c40`.

Log SHA256 (`/tmp/c5b19-g3a7-NAME.log`):
- `red`: `7548ce788344528f2ccc290c70ac00090c145bb6f522d7a5ba1d49de06bc820c`.
- `green`: `7b209b31e212d5292cdc71945f403acdbb11a59eb53e811ef1b2c3645aed8354`.
- `restored`: `61ac622f9401eb2ce3bc459d6d0ced2aa686e092447a2251e5e4e4966b0fabb9`.
- `race`: `e5f4e343c4a2730b5a6261772f941b55d1519ac2ce8606fe937b03724a7b34d3`.
- `vet`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`.
- `build`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`.
- `mutant-tuple`: `151909881a2b0a4b191f03a3a74662f76c26b3c089960148ed1eea36719268eb`.
- `mutant-request-hash`: `691df4370522d978d57d73eb273809ff55cd0389b0ec4c57dfaf837bbc96b237`.
- `mutant-candidate-hash`: `05ed16dec1dfdb41f36a25afc9c22c3352c4f04c85c65068a6af0005760bab9f`.
- `mutant-outcome`: `44ad1fc9eaca1794acc6db235b52df01b4a39736a16499945633200c95ed8aa4`.
- `mutant-record`: `2f16ba624ede818338a09623e47a35edfb27d31c00ba8b79a0f41121cf4bf9bc`.
- `mutant-sidecar`: `4d7eb5c4674d25ceae53e2d54aab4b45e2621c3d182ff45bb471785ecc437714`.
- `mutant-received-kind`: `4ea5874906c18ec27cc5a19fef3a7228b11236ef732737b5fa9e94bbbf232204`.
- `mutant-applied-kind`: `e6094046435f15f698346cbfe72337a24f5e9758e725132d2299762ca1203c16`.
- `mutant-pair-sequence`: `bd2c0b90f72519455a73cb377febd687f39bf810a1df7559355c5cc8a0b7b281`.
- `mutant-pair-tick`: `4c579c7434a20225478702f1371c0c51670ca459924a84750ccb453f3c81c701`.
- `mutant-operation-reuse`: `c0b670138a96308841169fdb6f80968e8319b07628c6d18c2fe9986421f782fa`.
- `mutant-cap`: `d283da4eaad3294e6b0b78472a884ac22f40c9a7186811fd0a00ed2f74910c9f`.
- `mutant-sequence-reuse`: `85d4e11ab329fbf08f8869c1ae30ae390b128b85ef71ef9a2f9581448bb7593d`.
- `mutant-cross-ticks`: `def79d9ed16e0443820acdd03b36d06dc886b8fdf65801eefd7ff1db47e7db0c`.

### G3a7 independent acceptance

PASSED: fresh independent review instance1/3 returned **Ready**, no actionable
findings. Reviewer independently ran exact offline Go1.25.13 test/race/vet/build
and both diff checks; verified frozen source, historical provenance and all supplied
log hashes. Canonical CI and mutation logs were inspected, not independently rerun.
The excluded mutant-construction failure remains excluded from sensitivity evidence.
Report retained in canonical .planning/c5b19-received-applied/review-1.md, SHA256
`cf6cdb34a85d0b0195c1313b794ed6aee50c481fe7d43b493aee30e449945898`. Final canonical commit/PR links are recorded in archive PR38.

Reviewed source/test bytes are unchanged; only acceptance metadata follows freeze.
Full Gate3 remains IN_PROGRESS — TRENDING_GOOD. Child execution, Gates4–6 and
admission remain BLOCKED. No child fixture ran. Next bounded work is pending-write/
control-state decision reconciliation before full causal/timing and snapshot composition.


## G3a8 pending-write/control-state decision reconciliation

Status: PASSED for bounded implementation and local verification; independent
review IN_PROGRESS — TRENDING_GOOD. Full Gate 3 remains IN_PROGRESS —
TRENDING_GOOD. Child execution, Gates 4–6 and product admission remain BLOCKED.
No run/admission flag changed.

This increment defensively validates only owned inert synthetic byte fixtures in
ordinary offline Go tests. Archive base `5d0e53cbccae3d4f587205df70253b776eae63e5`;
canonical reference `8e4fd22cc00cd5e961544f6a803974600dc0e751`. Scope accepted by
Brain before behavior edits; source packet/model/type hashes are in ORIGINS.g3a8.
The C5b19 reuse row remains ADOPT-PLATFORM / BUILD-NARROWLY for prospective lanes;
this increment composes already present local test-only primitives and adds no
dependency, transport, ABI, privileged responsibility or product import.

### Contract and data flow

`decisionHistory` owns a value copy of `writeHistory`, frozen timebase, bounded
decision count, rejection-derived fatal latch and private control watermark.
Constructor rejects invalid bindings or zero timebase. `begin` validates a strict
kind3 sidecar, checks chronology, delegates to a trial history copy, and commits
all state together. It retains the existing generation, unique-ID, one-pending,
three-write, candidate and terminal guards. Acceptance records history only; it
is never permission to submit, create, start, publish or otherwise execute.

`reconcile` validates an individual strict G3a7 pair and derives code1 only when
the entire 397-byte request equals the privately owned pending bytes and private
reply settlement succeeds. Confirmed/failed/indeterminate outcomes all settle
the exact pending operation; only confirmed changes the claimed projection.
Code2 for no pending or another valid anchor preserves the complete private
write history and latches fatal. A later exact reply may settle its write fact
without clearing fatal. Wrong recorded decisions or malformed evidence return
an error without changing any state, count or watermark. Validation refusal is
not a represented rejection. The individual G3a7 API permits fresh-ordinal stale
or duplicate replies to be represented as code2; the older collection API and
its separate no-reused-operation constraint remain byte-identical.

At most three accepted represented decisions, including rejections, are allowed.
Accepted kind3 and kind7/8 events share strictly increasing sequences and
nondecreasing ticks. Zero origins, gaps, equal ticks and uint64 maxima are valid;
comparison avoids arithmetic wrap. The whole-pair API supports serial action
groups only. A begin interleaved between receive and apply is an unsupported
selection, not evidence that its full trace is invalid. No origin/completeness,
worker-clock or elapsed-deadline claim follows from this watermark.

The only represented control latch is rejection-derived fatal. History-only begin
after fatal remains representable under existing write-history rules and conveys
no actual control admission. Full stop/start/fatal submission admission needs
additional state and remains deferred. Strict framing does not encode malformed
rejected-frame diagnostics. Missing events, worker/durable snapshot correspondence,
stop/apply causal decisions, real fsync, deadlines, native effects and lifecycle
claims remain unimplemented. No fixture, child/guest, signal/wait target, live
clock/store/network, credentials or user data was accessed by these tests.

### Tests and verification

Tests were appended before implementation; the first compile failed on missing
`decisionHistory`/`newDecisionHistory`, then implementation made the API available.
The initial clock-policy substitution fixture failed strict G3a7 validation
because the packet freezes that policy. It was corrected to malformed-evidence
coverage; its failure is retained below, not claimed as valid mismatch evidence.
Valid operation, generation, kind and candidate substitutions use independently
encoded matching sidecars/replies and prove code2 rather than malformed refusal.

Coverage includes three-write and preparation-to-terminal histories; independent
projection bytes for all outcomes; false accept/reject atomicity and ordinal
reuse after refusal; no-pending/wrong-pending/stale/duplicate rejection; late
settlement preserving fatal; repeated rejection cap; complete private-history
preservation; malformed members/context/decisions; nil/uninitialized instances;
begin generation/ID/one-pending/terminal bounds; cross-call sequence/tick guards;
zero/gaps/equal ticks/max boundaries; copied caller buffers/value snapshots and
input nonmutation; explicit history-only begin after fatal with no admission claim.

Exact executable:
`/Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go`
with `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
GOCACHE=/tmp/c5b19-g3a8-go-cache`, cwd this experiment. Commands:

- `go test ./...`: expected initial compiler failure; later green.
- `go test ./... -run TestDecisionHistory -count=1`: each selected mutant.
- Restored `go test ./...`: PASSED.
- `go test -race ./...`: PASSED.
- `go vet ./...`: PASSED.
- `go build ./...`: PASSED.

The initial thirteen compiling mutants failed assertions, but review1 found that
the original combined bypass failed wrong-anchor cases during setup, not at the
claimed boundary. It is excluded from mismatch-sensitivity evidence. The twelve
other mutants stand; the corrected targeted mutant below supplies the thirteenth
credited guard mutation. Each mutation changed only the new suffix, restored
exactly in finally. Exact-anchor equality and private-pending settlement overlap;
removing equality alone is not claimed to bypass private reply validation. No
construction failures occurred. Mutation failures are not runtime effects.
Results and excerpts follow; full ephemeral logs and script are in
`/tmp/c5b19-g3a8-*`. Retained hashes/excerpts survive removal of ephemeral files.

- `pending-and-private-settlement`: original compiled failure, excluded from wrong-pending sensitivity; wrong-anchor cases fail setup at oracle_test.go:1887.
- `decision`: compiled assertion failure; --- FAIL: TestDecisionHistoryWrongDecisionsAtomic (0.00s)
- `settlement`: compiled assertion failure; --- FAIL: TestDecisionHistorySettlements (0.00s)
- `rejection-history`: compiled assertion failure; --- FAIL: TestDecisionHistoryMismatchedAnchorsAndLateSettlement (0.00s)
- `fatal-latch`: compiled assertion failure; --- FAIL: TestDecisionHistoryMismatchedAnchorsAndLateSettlement (0.00s)
- `fatal-preservation`: compiled assertion failure; --- FAIL: TestDecisionHistoryMismatchedAnchorsAndLateSettlement (0.00s)
- `cap`: compiled assertion failure; --- FAIL: TestDecisionHistoryBoundedRejections (0.00s)
- `begin-sequence`: compiled assertion failure; --- FAIL: TestDecisionHistoryCrossCallChronology (0.00s)
- `begin-tick`: compiled assertion failure; --- FAIL: TestDecisionHistoryCrossCallChronology (0.00s)
- `receive-sequence`: compiled assertion failure; --- FAIL: TestDecisionHistoryMismatchedAnchorsAndLateSettlement (0.00s)
- `receive-tick`: compiled assertion failure; --- FAIL: TestDecisionHistoryCrossCallChronology (0.00s)
- `begin-watermark`: compiled assertion failure; --- FAIL: TestDecisionHistoryCrossCallChronology (0.00s)
- `applied-watermark`: compiled assertion failure; --- FAIL: TestDecisionHistoryMismatchedAnchorsAndLateSettlement (0.00s)

Log SHA256 (`/tmp/c5b19-g3a8-NAME.log`):

```text
red 2225b5fb20f7aec9161ddcf300e370c7d93bcc5d0962eb59a3e4e0f7d6107279
green 97418aace2dde2702250b7bed0509829c3283824dd374db8645d6210cb2f2337
fixture-failure 0249926769b007af6820aa37fe40a1d19811ffe2b17cc50f7b2d8ca4cf7223af
restored e77a9e4b0df4183ff9f210d84cfff7d02d4ad2b2310683371cfa326254455470
race 6aba0d8bb7f930ba3ea1992d198dc690cff121c5675e591be8da36aade22af83
vet e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
build e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
mutant-pending-and-private-settlement 9004068ee065b3a0f41db271ef93319e3f6a9112b26c35f60c9acfdc2ba33c4f
mutant-decision 5eee9a84708da0bb8221cd090bb8988649194b740dc09bc5d47de0fe28d519ed
mutant-settlement 7306dec02b2a569235c2cecc747eb44ee52ba40773767637cae1488c8c6c81a3
mutant-rejection-history 35fdf30e32aba338353619a51a04027149f7fc1a9980242a355ef7951aff7edb
mutant-fatal-latch e230f4d817fb78981d9a1f3e13302c873bcce465a84da1c8b0f35590ad4b5e1f
mutant-fatal-preservation 1c5016f4fe401c01d28a4ce540cbbf8f1c872985158a3b976574218f94b97453
mutant-cap d1454bbc525e98bf425e8b7cceb1f981f266439c6c61e1257376d779fca69404
mutant-begin-sequence 18c1dd95e2b6e355d4c19e95dc5019e3b462b5d6cc99c1d0b3337db849acc52c
mutant-begin-tick 7a64ec0e0e19247c3ab94df9891e735043a75728ff067a5dc1c9cae5a115a3cb
mutant-receive-sequence 624c1d2aa8c95373ab812d7f1dbdecc702eb29398c2b422405278b653cd5f278
mutant-receive-tick 8618846cbd02d73baba56ee88340b63a92aad31e43a9194017c9a60d8e000a17
mutant-begin-watermark 95cd641a5257076f77bb393fdf3ac6049bc9510ca7c55694b5c85323cf8b9409
mutant-applied-watermark ff15cda3d2d405f53e6f94576e75fa23af91555a2fc1b2d01b77f5fef610979d
```

Earlier oracle/test prefixes match archive base byte-for-byte; go.mod and
model_test.go are unchanged. All historical parsed ORIGINS values are preserved.
Source SHA256 and canonical references are retained in ORIGINS.g3a8. No prior
packet, source manifest, API or provenance claim was changed. The constructor
and both transitions use constant-size value copies; validation cost is bounded
by fixed frames and three decisions, with no I/O or unbounded work.

Independent fresh-context review, archive commit/PR publication and canonical
immutable linkage are Brain-owned integration steps. Author local verification
is not an independent Ready verdict. All retained bytes belong to the shared
archive branch and existing draft PR38 integration destination.


### Review1 P2 evidence correction

Review1 returned **Not ready** for the claimed wrong-pending mutation sensitivity,
with no reconciler implementation defect found. Accepted: the original mutant
replaced the entire match/settlement block with expected=1. Exact preparation
never settled, so all12 wrong-anchor cases failed during setup1887. Its original
script/log/hash and initial author/evidence artifacts remain preserved; it is
excluded from the wrong-pending claim. Fresh review2/3 is pending.

The corrected temporary mutant preserves exact preparation settlement and adds
only an else-if-pending wrong-anchor acceptance path. Restored implementation does
not contain this bypass:

```go
if trial.history.state.Pending && bytes.Equal(pair.Received.Request, trial.history.pendingRequest[:]) {
		if err := trial.history.applyReply(pair.Received.Reply); err == nil {
			expected = 1
		}
	} else if trial.history.state.Pending {
		expected = 1
	}
```

Using the exact Go1.25.13 executable/offline environment/cache above:
`go test ./... -run '^TestDecisionHistoryMismatchedAnchorsAndLateSettlement$' -count=1`
compiled and exited1. All12 subtests failed intended assertion
`oracle_test.go:1905: invalid decision history accepted`: operation1/2/3,
generation1/2/3, kind1/2/3, candidate1/2/3. No setup1887 failure occurred.
The script requires the exact12 case set, twelve target assertion occurrences,
no setup1887/build failure and nonzero exit. Source was restored byte-exact in
finally; the same targeted command then exited0. Source/test hashes remain
unchanged, so prior full test/race/vet/build results still apply; no redundant full
rerun. No child/native or live clock/store/network effects.

New evidence SHA256:

```text
mutant-targeted-wrong-pending 274b47e802ba77c1500ab91a663198e8ff89087b60a036de1f8c25be41bb7657
targeted-restored f1a20070b176b6c88a35e0d304d81a962bfe7892c2fbc0fb562292d01f9e92bb
targeted-script 9ff5defb4aade822fa7a39f2e591d3419fec2f6af27890b2777fc66ce43f7661
targeted-ledger 6046bfd42347f68e372fe739920824db34355d0f248a3a14b3df0e4b0048283a
review1 eb85cc2db8e12b84ce504bd3fe86a349c9ab25bc9863eff36157e5ebbbfe6ee0
```

Reproduction script /tmp/c5b19-g3a8-targeted-mutate.py and assertion ledger
/tmp/c5b19-g3a8-targeted-mutation.json complement this retained exact mutation,
command, result and hash record. Child execution/product admission remain BLOCKED.

### G3a8 independent acceptance

PASSED: fresh independent review2/3 returned **Ready**, no actionable findings.
Review1's P2 evidence defect is closed; the original bypass remains excluded from
wrong-pending sensitivity. The corrected mutation reaches all12 intended assertions
and exact source restoration passes. Reviewer independently ran full archive race
tests and three canonical adapter regressions under race ten times, verified
source/provenance/log hashes and both diff checks, and inspected prior full checks
and mutation execution evidence without rerunning mutation scripts.

Report retained at canonical .planning/c5b19-decision-reconciliation/review-2.md,
SHA256 `8a0fd66f9acdfcc623660f65d138dd56430cc2e4ff85747707f442db7e3728a8`.
Review1 and author correction response remain retained. Final canonical commit/PR
links are recorded in archive PR38. Reviewed implementation/test bytes remain
unchanged; only acceptance metadata follows freeze.

Full Gate3 remains IN_PROGRESS — TRENDING_GOOD. Child execution, Gates4–6 and
product admission remain BLOCKED. No child fixture ran. Next recommended bounded
scope is supplied durable-snapshot correspondence; visible bytes must not be
promoted to accepted confirmation.

## G3a9 supplied durable-snapshot correspondence

Status: PASSED for bounded implementation and local checks. Independent review
IN_PROGRESS — TRENDING_GOOD, pending instance1/3. Full Gate3 remains IN_PROGRESS —
TRENDING_GOOD; child execution, Gates4–6 and admission remain BLOCKED.

Defensive environment: owned inert synthetic record/request/reply/event bytes and
ordinary offline Go tests only. No native fixture, child/guest, lifecycle target,
live clock/store/network, credential or user-data operation. Canonical reference
f3f2e0755c0c284dd28019225bef0cf8482d3cdd; archive baseline
febb88d6421058f048f75319baae7cf9bd5a0cbb. Brain accepted the retained G3a9 scope
before edits/tests. C5b19 ADOPT-PLATFORM / BUILD-NARROWLY remains test-only; this
composition adds no dependency, serialization, manifest, ABI, privileged role or
product import. All prior source/test prefixes and parsed provenance stay intact.

### Contract and implementation

A new value-owned `snapshotHistory` wraps unchanged G3a8 `decisionHistory` and
retains three fixed request/accepted-reply/outcome slots. `begin` commits a copied
request only after G3a8 accepts the trial. `reconcile` commits G3a8 effects and
stores exact reply/outcome only for successful code1 and an existing exact request.
Code2 never creates a submission or overwrites accepted evidence. Whole-value trial
commit preserves atomic refusal and prior pending, generation, uniqueness, kind,
terminal, chronology and decision bounds. History recording grants no admission.

`inspect(present, record, optionalWorker)` validates context and never writes state.
Explicit absence accepts only zero record bytes and no worker; it returns zero
correspondence fields plus a copied current G3a8 snapshot. It does not erase prior
confirmation or pending work, prove never-published, or assert a consistent final
post-history store. Present records must strictly decode and equal an actually
retained submitted request. A valid but unsubmitted candidate remains refused,
including an anchor seen only in a rejected reply.

Optional worker evidence must be a strict kind5 capture with the exact private
request. Its reply must equal the retained accepted reply when one exists.
Confirmed accepted/worker replies additionally match SHA256 of supplied395 bytes;
failed/indeterminate replies retain the existing zero-digest convention while a
matching record may still be visible. `AcceptedOutcome` is0 without accepted code1,
otherwise its exact1/2/3 outcome. `WorkerOutcome` is0 when omitted, otherwise the
validated supplied outcome. Neither record presence nor worker-only outcome1
creates settlement. A historical accepted outcome1 with omitted worker remains a
represented control fact, not fully corroborated confirmation.

`LaterSubmitted` means a later entry exists in selected submission order only.
Earlier records remain queryable and preserve their own outcomes while the copied
G3a8 snapshot keeps its current projection. No inferred physical supersession,
rollback, final snapshot capture order or publication timing. No `Confirmed`,
fully-corroborated, admission or final-case-verdict boolean. Returned values and
stored arrays have no aliases; repeated accepted/refused queries consume no budget.

### Tests-first and verification

Exact installed Go1.25.13 binary:
`/Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go`.
Environment `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
GOCACHE=/tmp/c5b19-g3a9-go-cache`, cwd this experiment.

- `go test ./...`: compiler-red before implementation, undefined new wrapper API.
- `go test ./...`: initial green; refined fixtures and focused subtest labels then
  passed green and `go test ./... -count=1` mutation baseline.
- Each selected mutant below: exact retained `go test ./... -run <pattern> -count=1`
  compiled, exited1 and reached its named assertion the required number of times.
  No surviving mutant, panic or construction failure. Source restored in finally.
- Final restored `go test ./... -count=1`: passed.
- `go test -race -count=1 ./...`: passed,2.684s; `go vet ./...` and `go build ./...`:
  exit0, no diagnostics. No network/dependency fetch or native fixture run.
- Prefix comparisons for prior oracle/test source, exact go.mod/model_test bytes,
  historical parsed ORIGINS equality and `git diff --check`: passed.

Ten tests cover explicit absence/context, pending worker-only outcomes, accepted
all-outcome correspondence and contradictions, three-write/direct-terminal
histories, earlier and uncertain visible candidates, never-submitted/rejected
anchors, strict worker linkage and malformed fields, code2 evidence preservation,
whole-state atomicity, ownership/nonmutation/repeated queries, and inherited bounds.
Every record byte substitution plus short/extra lengths is refused. Valid
unsubmitted records and uncertain foreign worker replies are independently decoded
before the intended correspondence refusal, avoiding earlier malformed-fixture
failures. Worker-kind mutation targets valid kind7 with complete reply; accepted-
worker equality mutation targets failed versus indeterminate, both zero digest.

### Selected mutation sensitivity

Exact replacements, commands, intended assertion strings, required/observed counts
and log hashes are retained in ORIGINS.g3a9.selected_mutations. These mutations
are temporary test-only edits; the committed source contains none of the bypasses.

| Mutant | Intended assertion / count |
| --- | --- |
| `membership-and-accepted-digest` | `oracle_test.go:2398: invalid snapshot correspondence accepted` ×4 |
| `worker-kind` | `oracle_test.go:2432: invalid snapshot correspondence accepted` ×1 |
| `worker-request` | `oracle_test.go:2591: invalid snapshot correspondence accepted` ×8 |
| `worker-accepted-reply` | `oracle_test.go:2300: invalid snapshot correspondence accepted` ×1 |
| `accepted-worker-separation` | `oracle_test.go:2260: worker or record presence promoted settlement` ×1 |
| `code2-evidence` | `oracle_test.go:2484: code2 overwrote accepted evidence` ×1 |
| `later-submitted` | `oracle_test.go:2324: wrong submission-order relation` ×1 |
| `query-fatal-mutation` | `oracle_test.go:2482: snapshot query mutated private history` ×1 |
| `begin-request-bookkeeping` | `oracle_test.go:2252: C5B19_SNAPSHOT_HISTORY` ×1 |
| `accepted-outcome-bookkeeping` | `oracle_test.go:2288: accepted outcome/worker evidence conflated` ×1 |
| `reconcile-commit` | `oracle_test.go:2288: accepted outcome/worker evidence conflated` ×1 |
| `absence-unused-evidence` | `oracle_test.go:2227: invalid snapshot correspondence accepted` ×1 |

The membership mutant removes exact record/request selection **and** its overlapping
accepted-confirmed digest comparison, preserving normal history setup. It reaches
all four independently valid operation/generation/candidate/kind substitutions.
This proves the combined boundary's tested sensitivity, not isolated necessity of
either redundant comparison. Individual confirmed-digest and wrapper-capacity
removals are not claimed: existing exact byte equality/reply validation and G3a8
bounds already imply them. No hash-collision fixture or private-state corruption
was used to manufacture sensitivity. Other mutations are likewise credited only
for their observed intended assertions, not merely a failing command.

### Evidence identities and limits

Raw `/tmp/c5b19-g3a9-*` logs/script are ephemeral; retained exact definitions,
assertion locations/counts and SHA256 identities below survive their removal.
No release-grade capture or exhaustive protocol proof is claimed. Implementation
and canonical reference hashes are in ORIGINS.g3a9.

- `red`: `0f9b8c41a5bcefb804892a7291d7406daa9a6e29bc1f9bd7908d4e08126de4df`.
- `green`: `361059641df780ed77a03fe458b2178a5c92ec24558d35b82c37c10307793fdb`.
- `refined-green`: `ad0ade73f472c26cc36e511c5f084ea3810b81a9ae8f7b4e4b9f02c22957a5fa`.
- `mutation-baseline`: `b7d9be8322c95737ddf155e9ec6ae0a4e4b9279343d35a556fe4c713f6afca3f`.
- `restored`: `ba7267f1401ea0826a06a967689fbdea0b4860582279db9a07288431f384c5b0`.
- `race`: `5c71ed696fdfa86a5e62b09d3259ce525c93775f1fdc1ed76bc87bdf88003bfc`.
- `vet`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`.
- `build`: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`.
- `mutant-membership-and-accepted-digest`: `e8cf1301460f695c4453651ed15570821821e0f0682f00ffd473c9f7c0600b2b`.
- `mutant-worker-kind`: `84b0558372e5eb99d091a716d04b9213c903b01db362b01fc5e20c960cd8d187`.
- `mutant-worker-request`: `1b3348cdb1bad3edd938f037fb061520fd494d5c62453acdcaf035039d6d1953`.
- `mutant-worker-accepted-reply`: `67990c07c9d884dd2a9d8fe2cceca4f1a51ea2fb45261bf472f7f1e581f1b7c0`.
- `mutant-accepted-worker-separation`: `71aca9cb641af87a398b6402487d948b33305e6e3e4ffdb0b50aaba45765dbb0`.
- `mutant-code2-evidence`: `a3045e55e45b70f5a7b9d277f8b2ce161f243f5c7f19ac8be8836bbd3e296dec`.
- `mutant-later-submitted`: `ebd3422fd1c40400cd4c910fcdfd788e0acd39d412082bf8bb2403c075c448fb`.
- `mutant-query-fatal-mutation`: `71b4f39c89711626f190678a2b6f1c31fd5b915ef0461a78a7750168ca2e9055`.
- `mutant-begin-request-bookkeeping`: `dfc02940f5aedd797d89c6a9d5bc31904d8cb84fb3d71917112a37d8792ae207`.
- `mutant-accepted-outcome-bookkeeping`: `bff94ebf30f65cf8351f0e38c1af972f8d3ea2ac5e2f4631ac2a5d572f191e74`.
- `mutant-reconcile-commit`: `980ae9d29ae1417bf649f1e3197ab2088cc9766c4b6e758c557dbb7a8a1d5bce`.
- `mutant-absence-unused-evidence`: `3351a40255ed71d60f1d1a56f021f02ff8d8f377c8333039014e44d7b04725c6`.

Full trace completeness, optional worker-received/sent mapping, malformed-reply
diagnostics, G3a8 interleaving, process-observation-derived projections, snapshot
capture timing, final-store contradiction, physical publication/durability,
restart recovery, actual control admission, deadlines and native lifecycle effects
remain deferred. Child execution and product admission remain BLOCKED. Brain owns
fresh independent review, immutable pinning, canonical roadmap and shared PRs.

### G3a9 independent acceptance

PASSED: fresh independent review1/3 returned **Ready**, no actionable findings.
Reviewer independently passed exact offline Go1.25.13 test/race/vet/build and both
diff checks; verified source/reference/provenance hashes, all20 archive author logs
and4 canonical baseline logs, and all12 exact mutation assertion counts. Mutation
execution and canonical full-check results were inspected, not independently rerun.
Report retained in canonical .planning/c5b19-snapshot-correspondence/review-1.md,
SHA256 `eb877a513f345642468b776f0b9fc6e6ac8ed6b64c1949c45e09dc719d4103bb`.
Final canonical commit/PR links are recorded in archive PR38. Reviewed source/test
bytes stay unchanged; only acceptance metadata follows freeze.

Full Gate3 remains IN_PROGRESS — TRENDING_GOOD. Child execution, Gates4–6 and
admission remain BLOCKED. No child fixture ran. Next recommended bounded work is
supplied worker-received/sent sidecar correspondence, preserving partial evidence
and keeping decoding context distinct from independently supplied worker capture.


## G3a10 supplied worker-received/sent sidecar correspondence

Status: PASSED for bounded implementation and local checks. Independent review
IN_PROGRESS — TRENDING_GOOD, pending fresh review. Full Gate3 remains IN_PROGRESS —
TRENDING_GOOD; child execution, Gates4–6 and product admission remain BLOCKED.

Defensively validate supplied inert worker slots against privately retained
submissions in this owned archive with ordinary offline Go unit/compiler processes.
No native fixture, child/guest, lifecycle/signal/wait target, live store/clock/network,
credentials or user data. Brain accepted scope before implementation. Canonical
reference fe9009d5398a883735219e2a3a33c351c79aa54c; archive baseline
7646d8faabb670ce8b5ff1b213c414d91deda2d9. C5b19 test-only ADOPT-PLATFORM /
BUILD-NARROWLY composition adds no dependency, primitive, serialized format, event
kind, manifest/ABI change, privileged responsibility or product import. Prior
source/test prefixes and all previous parsed provenance remain exact.

### Contract and flow

Append-only `snapshotHistory.inspectWorkerSidecars` accepts at most three distinct
actually retained operations. Each selection requires independent raw397-byte
WorkerReceived. Nil WorkerSent means omitted; any nonnil value must be exact98
bytes and paired with strict kind5 WorkerReply. Optional strict kind7
ControlReceived requires that pair. Only received-only, received/sent/kind5, and
received/sent/kind5/kind7 rows are supported. Pair Request remains decoding context:
it never substitutes for WorkerReceived. Empty selection on an initialized history
is no evidence; nil/uninitialized history refuses it.

The query strictly decodes received bytes, finds an exact private submitted request,
refuses duplicate operations, validates optionality, then validates kind5 and kind7
with unchanged strict helpers and compares their request/reply bytes to independent
slots. Supplied sent bytes also equal the complete retained accepted reply whenever
accepted outcome is nonzero (confirmed1, failed2 or indeterminate3). Rejected code2
never replaces accepted evidence. Received-only never infers a missing send from
accepted state. A pending confirmed worker reply or kind7 receipt never settles.

Fixed three-entry value output exposes explicit presence plus separate accepted and
worker outcomes and copied history. No confirmation/complete-roundtrip/admission
boolean, aliases, history mutation or partial result on error. Input selection order
is preserved; historical events are not compared with current control watermark.
Per-event strict lane/field/timebase checks remain, but no lane sequence ordering,
uniqueness, gaps, cross-lane clock, causal or elapsed-time contract is added.

### Verification and sensitivity

Tests were appended before implementation; red compiler output names the missing
workerSidecarSelection/result/query API. Minimal implementation then passed. Ten
new test groups cover all16 presence combinations, three valid partial rows and all
outcomes, independent well-formed substitutions, malformed members, exact membership,
accepted/rejected separation, three entries and duplicates/cap+1, arbitrary/historical
order, zero error output, fatal/pending preservation, copied values and input
nonmutation on success and refusal. Baseline prefixes remain byte-exact.

Exact executable: `/Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go`
(`go version go1.25.13 darwin/arm64`). Cwd this experiment; environment
`GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOCACHE=/tmp/c5b19-g3a10-go-cache`.
Final commands `go test ./... -count=1`, `go test -race ./... -count=1`,
`go vet ./...`, `go build ./...` all exited0. All runs and exact raw-log SHA256
values are below and in ORIGINS.g3a10. Source restoration uses finally and checks
exact original bytes. No mutant remains.

Fourteen corrected selected mutants compiled, exited1, and reached17 exact intended
assertion occurrences after valid setup. ORIGINS.g3a10 retains each exact replacement,
command, assertion location/count and output hash. They are bounded sensitivity
evidence, not exhaustive proof. The control request/reply relation needs a disclosed
combined bypass because strict reply identity also binds request digest. The
three-entry capacity guard is reinforced by membership/duplicate checks; no isolated
cap necessity is claimed.

Two invalid constructions are retained separately and not counted: first control-
kind deletion removed the only use of `received` and failed compilation; corrected
predicate keeps variable use. Initial broad optional-pair bypass reached its target
but later panicked on a parent-level empty-member case; corrected one-sided bypass
keeps the required nil guard and reaches its intended assertion without panic.
No fixture setup failure or survivor is claimed as a useful kill. The final explicit
refusal-input nonmutation test was appended after mutation runs without changing any
prior target bytes or line numbers; final full/race/vet/build checks then passed.

| Corrected mutant | Intended assertion occurrences |
|---|---:|
| retained-membership | 4 |
| worker-request | 1 |
| worker-sent | 1 |
| worker-kind | 1 |
| control-kind | 1 |
| control-request-and-reply | 1 |
| control-reply | 1 |
| accepted-reply | 1 |
| duplicate-operation | 1 |
| sent-pair-presence | 1 |
| control-needs-sent | 1 |
| worker-outcome-from-control | 1 |
| query-clears-fatal | 1 |
| partial-result-on-error | 1 |

Exact verification log hashes (temporary raw logs; definitions retained in ORIGINS):

- red exit1: `b88c066e49a61c1ce659e872fae2f17b411c3b2cd4901c630185c0f2d8f3ad5d`
- green exit0: `e5bd60ef196d77fdecbef9ce3131b7f9c2fb3bfbace7055c2450957a9cbeb54c`
- refined-green exit0: `f5e624fcb40238f144faf7ae9f2bcbaa353cfc68e5e5f31f3c70a757bdc56994`
- mutation-baseline exit0: `ca273146ad5426302e32e046919ac582694de81ce83a3dfad7e8d4f9cae53b08`
- restored exit0: `28471f8304d1de94427a5e58e0eca88b9e9303e6c442391ca07ee88997d4b3a2`
- race exit0: `12373c05568dd4c5611f25d202f093d726175770476b3499213dc7dbaa5962a8`
- vet exit0: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- build exit0: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- final-test exit0: `068b8ae823e4e6f5577b8f1557c50233869c22bc57fb28c32238f5167b108a73`
- final-race exit0: `90eea5e2916f45bb0b006dfc760b0365aff1dda3cfee6ff903832238ee8d930b`
- final-vet exit0: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- final-build exit0: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- mutant-retained-membership exit1: `36167ccd6e32f102645a2a1543ecf1cf3fe6e3bab70fb35e11d42077a9ec48a7`
- mutant-worker-request exit1: `b0df84e2fb324f4e4741be7b5ad1fd93a6b0b86bbf9dbc44d7d14e401e41c428`
- mutant-worker-sent exit1: `0cb4297aa8f7300af3a7be99547be34b0724a7e3df9ebc2445fbbcda99b2c10a`
- mutant-worker-kind exit1: `368d50e2c059e741ce2848a64efe24fb5f9b54147ee52c19cd8f7ed7b56b9a96`
- mutant-control-kind exit1: `2861a429c70164192df228d8a44fc637f03a310b954ea91732198884613b0adc`
- mutant-control-request-and-reply exit1: `9ff732e192d29fcbb841e59c4b983f097308af8a1ccb39fbd4bc46a33b05d6a0`
- mutant-control-reply exit1: `dd5c94f35d434f0c2818c70430593d89f5676b0b3e26b7c4498c71e533451ef9`
- mutant-accepted-reply exit1: `891162f11effd2d21976bda2ac41993b9ac2aca1b3477855cfd31d0be44689ae`
- mutant-duplicate-operation exit1: `8e2862a711099d7531dc91fee217f726351064934e67f060f007b86710694f8d`
- mutant-sent-pair-presence exit1: `e69c7cd271137f54cd0f9cd7429289fe28290eeb8b5cc14e22e93850d52ca408`
- mutant-control-needs-sent exit1: `441f2e4dde0dea0430eb42883c32fc701b0eae5c6bcece57aedc3f5e297f9b65`
- mutant-worker-outcome-from-control exit1: `55d1e1a163091cb8d9b4c915d17e143dbaf1c3f9dd4a4f81f4db482b2179567b`
- mutant-query-clears-fatal exit1: `779a087e646b4e2cc2a81e1b2dd00ab9eb53558ff7454a0a42f2dff99366111f`
- mutant-partial-result-on-error exit1: `efe3693e09cef55cf05d85e0502df7a23e643a81b6cffd3849f34ecd2291d6a5`
- invalid-control-kind exit1: `2a68c2679839756810cd00ce757eaa64786ba1bc9dfa0412847e2c5f2aa34192`
- invalid-sent-pair-presence exit1: `3662ced6877d8235b9ec78d24fd5633a0d1d17bf0513359ab6c939e2f15ca56c`

Frozen source hashes:

- go.mod: `5f40cde18c2d82fe5d57f3a8822377c12e473f1026f174165dfecd126bea3eeb`
- tests/oracle.go: `df113eff8793f07a2156984aebdf69e3dc77deda39dbdc1c80573ec8c6e392ef`
- tests/oracle_test.go: `05197b095ed3ed7da6ff9562b1b6e6da34a2624bf86821c138623a6f12a9448c`
- tests/model_test.go: `b0f3b9d063c225eb887cecaf16f4058f0ed07ae8f14c3d92c49acacabb0a931e`
- Scope report: `49c058ebccaaffc53d69abfa3e871ed9afd618dd3ab5ba2fa0f13b1538c28578`
- Resumed mutation driver: `c6fb3fdfd738ecfeb29babb1a49c7b8d4ea8067e2126534bd249665450b93229`

### Limits and integration

Supplied bytes cannot prove capture authenticity/completeness, omitted frames,
physical transport or successful syscalls, full lane/causal/timing consistency,
actual durability, stop/start permission, native absence, completion or capacity
release. G3a9 absent/older snapshots remain uncertain. Child execution stays BLOCKED.
Next supplied write/result correspondence (kind3→4 and kind5→6), full control trace,
native implementation and later first-run gates remain deferred. Brain owns review,
canonical pinning, commits, pushes and shared PR38 integration; the author does not
issue an independent-review readiness verdict.

### G3a10 Brain acceptance after independent review

PASSED: fresh independent review instance 1 of 3 returned **Ready**, with no
actionable findings. Report SHA256 `e7ac4de9d08d2956db21730e47d15aeefc1b830995277d4e5ff88134a1af7620` is retained in canonical
`.planning/c5b19-worker-sidecars/review-1.md`; preliminary source-first ledger is
retained beside it. Reviewer independently reran offline Go 1.25.13 test/race/vet/
build and verified hashes, prior provenance, and all intended mutation assertions.
Canonical baseline and mutation executions were inspected evidence, not reviewer
reruns. Both invalid mutation constructions remain excluded. Reviewed source and
test bytes are unchanged; only this acceptance metadata follows the freeze.
Brain owns immutable archive pinning and canonical PR publication. Archive PR #38
remains draft. Full Gate 3 remains IN_PROGRESS — TRENDING_GOOD; child execution,
Gates 4–6 and admission remain BLOCKED. No child fixture ran.


## G3a11 supplied write/result correspondence

Status: PASSED for bounded implementation and local verification. Fresh independent
review IN_PROGRESS — TRENDING_GOOD (pending). Full Gate3 IN_PROGRESS — TRENDING_GOOD;
child execution, Gates4–6 and product admission remain BLOCKED.

Defensively validate supplied inert pre-write/result bytes using ordinary offline
Go unit/compiler processes in this owned archive. No native fixture, child/guest,
lifecycle/signal/wait target, live store/clock/network, credentials or user data.
Brain accepted the exact scope and raw-result/errno semantics before edits/tests.
Archive baseline d698bd9332a000ad3c2b9f23f87d0353dc5964b4; canonical reference
 d042e53a877e494bd2eb0e325ec084d4b9cc692a. C5b19 remains test-only ADOPT-PLATFORM /
BUILD-NARROWLY; no new import/dependency, primitive, format, manifest, ABI, privileged
role or product consumer. Prior source/test prefixes and parsed provenance preserved.

### Contract and implementation

The appended stateless `inspectWriteResults` accepts only captured kind3 request
with kind4 result, or captured kind5 worker reply with kind6 result. Both members
are required and strictly validated under one frozen context/timebase. Kind5 Request
is still decoding context, not independent receipt. Operation, generation, request/
candidate digest and outcome/recorddigest match exactly (kind3/4 reply fields are
strictly zero). Result sequence must increase and tick must not regress; same ticks
and gaps are valid. Direct comparisons avoid arithmetic overflow.

Collections allow at most6 pairs,3 per category,3 distinct operation IDs. Same
category/operation duplicates refuse even with changed diagnostics. Cross-category
same-operation pairs require the exact full397 request bytes. Neither category
requires the other; nil/empty selection with valid context is no evidence. Context
is validated even when empty. Selection order is preserved; inter-pair lane ordering
or sequence uniqueness and cross-lane clocks are explicitly unchecked. This does
not retroactively strengthen G3a10 or establish complete stream chronology.

Fixed value facts retain category, decoded request operation, raw signed i32 result
and errno, and ExactFrameCount. That flag is only result==397 for request or==98 for
reply, independent of errno. Packet does not freeze errno zeroing on success; this
layer invents neither normalization nor an errno whitelist. Negative, excess or
contradictory diagnostic values remain raw: valid representation does not establish
that a conforming syscall could produce them. No FullWrite, Success, retry, transport
progress, receipt, application or settlement verdict is exposed. All errors return
an entirely zero result, even after an earlier valid item. No history or input mutates.

### Tests-first and verification

Nine new groups (335 appended test lines) preceded or refined the89-line appended
implementation. The first test command failed compilation on the missing new pair,
facts and query names; the minimal implementation then passed. Tests cover each
category and all reply outcomes; valid/malformed/missing members; independent valid
tuple/outcome/digest substitutions; strict roles/timebase/bindings; sequence/tick
zero/max/gap/equality/regression boundaries; Cartesian raw signed result/errno
boundaries and errno-independent exact category counts;6 pairs/3 operations,
duplicate and fourth-operation/category/total bounds; cross-category exact request;
arbitrary order and deliberately repeated inter-pair sequence values; copied facts,
input preservation and all-zero late error. No real syscall or pipe fixture runs.

Exact executable `/Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go`
reports Go1.25.13 darwin/arm64. Cwd this experiment; environment
`GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOCACHE=/tmp/c5b19-g3a11-go-cache`.
Final `go test ./... -count=1`, `go test -race ./... -count=1`, `go vet ./...`,
`go build ./...` all exited0. `git diff --check` passed.

Eighteen selected mutants compiled, exited1 and reached27 exact intended assertion
occurrences after valid setup. No construction failure, panic, setup failure or
survivor occurred in this slice. ORIGINS.g3a11 retains every exact source replacement,
command, assertion location/count and raw-log hash. The campaign restored exact
original source in finally after each attempt; no mutant remains. These are selected
sensitivity checks, not exhaustive proof. Category/total caps overlap with unique
operation and duplicate guards; no isolated redundant-cap necessity is claimed.

| Selected mutant | Intended assertion occurrences |
|---|---:|
| result-kind | 2 |
| pair-operation | 2 |
| pair-generation | 2 |
| pair-request | 2 |
| pair-candidate | 2 |
| pair-outcome | 1 |
| pair-record | 1 |
| equal-sequence | 2 |
| regressed-tick | 2 |
| duplicate-category-operation | 1 |
| unique-operation-cap | 1 |
| cross-category-request | 3 |
| category-frame-length | 1 |
| errno-dependent-exact-count | 1 |
| normalized-errno | 1 |
| normalized-result | 1 |
| empty-timebase | 1 |
| partial-result-on-error | 1 |

Verification log hashes (temporary raw logs; exact definitions retained in ORIGINS):

- red exit1: `b185a38514ca77801877dd96673a34c6d86da09205bae559be7514768f2f8ab5`
- green exit0: `0b3a4e17c1e8ac8c460a69bf285084d9bc088314f13d1e74a74245e6b6937960`
- mutation-baseline exit0: `b26a014b4ef8d8fb0aa9c6c050a405f349404d17cfa6d3745d83d5594ade6765`
- restored exit0: `adec114e8281fcda240a9dab64468b0f35a0917f8ef1f49c8035b0d2e0b314af`
- race exit0: `517e2bf60ac2bf212c1861377f4f20bee5e6966fd67356af5dfa568f0bf6e160`
- vet exit0: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- build exit0: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- mutant-result-kind exit1: `594630a196d9910e22a9d5ab06cfe05d7d27e2128169454ed31d3228e1b895e5`
- mutant-pair-operation exit1: `55a8c9d98ceeb029df3c1bc1945c2489a1889867c0c7b1ab36f18f13cde4641b`
- mutant-pair-generation exit1: `54ebbe5648e815305b60c90feb373e44d933d1e4b6606ee9e01deee9e899c097`
- mutant-pair-request exit1: `f0c35e617b329d94b72fc1224d0eefe271c7137a0dde3401c348c9b8f91e6cdb`
- mutant-pair-candidate exit1: `4352128aa702212f2886b460e7cd45e8a71d7934bb24c8b3a458741e6435a4ca`
- mutant-pair-outcome exit1: `13f1807e7024cf1512f23cf847591d96e09a6a2a6c6d37269815118a5a07ac81`
- mutant-pair-record exit1: `03ade7fcccd7406585d940e7eef4312e2052e395d21ead82e8b8776bcfea24ce`
- mutant-equal-sequence exit1: `fa4a5c076d083de3db3385702b63bc5b9f816449856f91c3a6ed3c12bd1314e6`
- mutant-regressed-tick exit1: `f601e71b2e163566a3b6c96ec0491886276adb4a9e65454c99ddfd8f178d2fa2`
- mutant-duplicate-category-operation exit1: `e22b443ee73db1dab2c70f521ae0d09c1c9122211e6446a18257a6c1be2871fa`
- mutant-unique-operation-cap exit1: `2e9338218889e1c890a4c9ad92453727d3776fdbcb7583ead259961837c21d7f`
- mutant-cross-category-request exit1: `338741f1d720447ed991a4b549ae5e82ac97efa1270391d32099ffc44f0102d6`
- mutant-category-frame-length exit1: `0e2c87631fab1c1540f78e385c6dcd3fea9e2ad2402e58560793644e4892e879`
- mutant-errno-dependent-exact-count exit1: `ec4a39fbe2c36916e0828f9df8cdc947e9a362a6ab328c7bd4bc9acf2875ad99`
- mutant-normalized-errno exit1: `92d9a14d31dbc661522dffd25c89616a2080945e049fd4b62d347320c546d7bd`
- mutant-normalized-result exit1: `220f1c69d2a617e5c1362d771fa71c6d10ede8769a1fea75dd97f8ea2b5e6a9d`
- mutant-empty-timebase exit1: `4e0be6d746dd54d9c93fb7876de59f91e513cc3ec62bb5aebc25f4006b5e1ab8`
- mutant-partial-result-on-error exit1: `dd92dd8b14aaa36232a6ff494a821a8f2dfb9e8ad1f7153b4da278b614c5a94a`

Frozen source hashes:

- go.mod: `5f40cde18c2d82fe5d57f3a8822377c12e473f1026f174165dfecd126bea3eeb`
- tests/oracle.go: `4b9012aa8e19b5b35995e5fb48a7e6fd8cd2f858ac7a92ea2c4678e85ce6bc69`
- tests/oracle_test.go: `acb23007854fc92f8ddbffa7daea3c1bfeaa172ea85e88644fc7a0ef2f51975c`
- tests/model_test.go: `b0f3b9d063c225eb887cecaf16f4058f0ed07ae8f14c3d92c49acacabb0a931e`
- Accepted scope report: `f14ce069d653afd3c6819d89acd1dd2f511e14c844083fcd53c16d0a70a5a8e4`
- Mutation driver: `8a08b5ae5414b69be92c404045ac2e008df5dc351d7554422bfb6a8aed3dd888`

### Limits and delivery

No authenticity/completeness, physical transfer, normalized syscall success,
worker/control receipt, application, durability, full roundtrip, global chronology,
timing, stop/start, native absence or authority follows. Kind3/4 and5/6 are supplied
local observations only. Further transport-lane consistency across selected kinds3–8,
producer errno semantics, full trace/control/native and first-run gates remain
separately deferred. Child execution remains BLOCKED. Brain owns fresh review,
immutable canonical pinning, commits, pushes and shared PR38 integration; author
readiness is not an independent review verdict.

### G3a11 Brain acceptance after independent review

PASSED: fresh independent review instance 1 of 3 returned **Ready**, no actionable
findings. Report SHA256 `8cc9291674610ac9f2f97a571186c6796e1b82edec88e6cf9c97b1f1f135bea6` is retained in canonical
`.planning/c5b19-write-results/review-1.md`; source-first preliminary ledger is
retained beside it. Reviewer independently reran offline Go 1.25.13 test/race/vet/
build and checked frozen hashes, prior provenance and all eighteen mutation logs
with twenty-seven intended assertions. Canonical baseline and mutation executions
were inspected evidence, not reviewer reruns. Reviewed source/test bytes remain
unchanged; only acceptance metadata follows the freeze. Brain owns immutable
pinning and canonical publication; archive PR #38 remains draft. Full Gate 3
remains IN_PROGRESS — TRENDING_GOOD; child execution, Gates 4–6 and admission
remain BLOCKED. No child fixture ran.


## G3a12 supplied transport lane consistency

Status: PASSED for bounded implementation and local verification. Fresh independent
review IN_PROGRESS — TRENDING_GOOD (pending). Full Gate3 IN_PROGRESS — TRENDING_GOOD;
child execution, Gates4–6 and admission remain BLOCKED.

Defensive scope: owned inert event/frame fixtures and ordinary offline Go unit/
compiler processes only. No native fixture, child/guest, lifecycle/signal/wait target,
live clock/store/network, credentials or user data. Brain accepted the bounded
contract before edits/tests. Archive base7ec433aa17c623f58a81118bab87f1ada49770f3;
canonical reference f1ded569af4a6ae20f2a93b7e476825959f97143. C5b19 remains test-only
ADOPT-PLATFORM / BUILD-NARROWLY, with no dependency, primitive, format, manifest,
ABI, privilege or product consumer change. Prior source/test prefixes, earlier
parsed provenance and false run/admission flags remain exact.

### Contract and flow

Append `validateTransportLanes`, a stateless error-only function over raw event
selections. Validate frozen context/nonzero timebase even when empty; cap18 entries.
Every selected entry strictly decodes under the same context and must be kind3–8.
Cap3 per kind and3 distinct operation IDs; duplicate kind/operation refuses even
when generation/digest/other bytes differ. Fixed local decoded-value storage avoids
mutating or sorting caller slices.

For every same-lane pair, sequence reuse refuses and ticks must be nondecreasing
in sequence order, regardless of input order. Direct unsigned comparisons avoid
subtraction/cast overflow. Equal ticks, gaps, nonzero origins and zero/max widths
are allowed where consistent. Different lanes may reuse sequences and have arbitrary
relative clocks; no global watermark is created. Empty success is no evidence.

Only selected lane contradictions are checked. Raw-frame/tuple correspondence,
kind3→4/5→6/7→8 pairing and decision/history checks remain separate obligations;
none is called or inferred. A lone result/application or different strict tuples
for one operation across different kinds may pass. Even semantically reversed kind
labels may pass consistent lane coordinates. No complete-stream, capture, transport,
settlement, timing or authority verdict follows. No state, input bytes, outer order
or inner slice identity is changed/retained. Error-only output cannot leak a prefix.

### Tests-first and verification

Compiler-red first named the missing validator; tests were refined with written-
scope requirements before the53-line appended implementation, which passed green.
Ten new groups (341 appended test lines) cover valid partial kinds/context, strict
malformed/unsupported domain, locally valid control/worker write-result and received/
applied counterexamples, cross-kind sequence reuse, forward/reverse/interleaved
regressions, all24 four-event permutations and full18 deterministic permutation,
independent lane clocks, equal ticks/gaps, zero/max boundaries, caps/duplicates,
explicit layer-separation positives and outer order/slice identity/input preservation
on success/error. Signed syscall diagnostics remain uninterpreted strict-event facts.

Exact Go executable `/Users/dsteele/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.25.13.darwin-arm64/bin/go`
reports Go1.25.13 darwin/arm64. Cwd this experiment; environment
`GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOCACHE=/tmp/c5b19-g3a12-go-cache`.
Final `go test ./... -count=1`, `go test -race ./... -count=1`, `go vet ./...`,
`go build ./...` all exited0. `git diff --check` passed.

Twelve selected mutants compiled, exited1 and reached17 exact intended assertion
occurrences after valid setup. No construction failure, panic, setup failure or
survivor occurred. Source restored byte-exactly in finally after every attempt.
ORIGINS.g3a12 retains each exact replacement, command, named assertion/count and
log hash. The final18-event permutation/raw-diagnostic test was appended after the
campaign without changing earlier target bytes/line numbers; all final checks passed.
Total/per-kind caps overlap with operation/duplicate caps; no isolated redundant-cap
necessity is claimed. Supported-kind mutation removes only the lower bound, keeping
array indexing safe; no high-kind bypass evidence is claimed. This is finite
sensitivity evidence, not exhaustive mutant proof.

| Selected mutant | Intended assertion occurrences |
|---|---:|
| supported-kind-lower-bound | 1 |
| duplicate-kind-operation | 1 |
| same-lane-sequence | 4 |
| reverse-input-tick-branch | 2 |
| forward-input-tick-branch | 2 |
| cross-lane-filter | 1 |
| strict-tick-increase | 1 |
| unique-operation-cap | 1 |
| unintended-adjacency | 1 |
| unintended-correspondence | 1 |
| empty-timebase | 1 |
| reordered-caller-slices | 1 |

Verification log hashes (temporary raw logs; definitions retained in ORIGINS):

- red exit1: `1f6176723bf4ead02bb4db7407f79d5b3b9d507b1b3ed9da06314a7097af2d45`
- green exit0: `e5bd60ef196d77fdecbef9ce3131b7f9c2fb3bfbace7055c2450957a9cbeb54c`
- mutation-baseline exit0: `bb187a81052ac031864853d38f58f81b9ff6114da1ecc06e8aad39c63f4bf2e7`
- restored exit0: `7c7510df158490436c19b19d491c83634c5d6ca1eaf0bb290bc90322dedd080f`
- race exit0: `f80ae054612f80c4ffcd0f8d3ea26685cda6d5ba4f9d5d124b9afb755993b853`
- vet exit0: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- build exit0: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- final-test exit0: `8aa6efdf3a3c9270a2dd274117fdb9f3a1b5d56698c6278841a406615697b79f`
- final-race exit0: `ae26aa7403c36406625080b2a24629e34629b9b868f6508d8747c71435235395`
- final-vet exit0: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- final-build exit0: `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`
- mutant-supported-kind-lower-bound exit1: `3d21a07c883f3a9ca35206c568ab9b1a2797291f0e734531a259f052ca290b60`
- mutant-duplicate-kind-operation exit1: `e2b665007bf56da08643408283e0087b1036254e11b30746eb5b731cfd6e3a00`
- mutant-same-lane-sequence exit1: `3e9e61db3f6cea19fe73367b87b5d5631765135c72447532fec6b9370906f6d2`
- mutant-reverse-input-tick-branch exit1: `68fcd2c06600f5615002127307ac235122a82a60c787075274df2fa60795b269`
- mutant-forward-input-tick-branch exit1: `f5c188ec6a0cd6d815eefa57a4a31dadc0814a0fe0f5e0fc2962e9826b9a1619`
- mutant-cross-lane-filter exit1: `e5b7125f26d0f0e8b9893dede2089e7a1f99d7282934e8dc749d1ea5eb51f074`
- mutant-strict-tick-increase exit1: `3a574dd38b1576403d4861ebc317c0e60719fefb172cc9437a401bf81963a784`
- mutant-unique-operation-cap exit1: `5b251db99d3bce383d31a5dedf081353280af32efb6e7cc155168e0585cf58b3`
- mutant-unintended-adjacency exit1: `57657ba8577e6bf210e086df9f7ae331660a6c58832cdc685834587a62f3919a`
- mutant-unintended-correspondence exit1: `eed83546d2bc7ea9f966aec87a6c4fd77ccbaa776f0591e92980616028df38a4`
- mutant-empty-timebase exit1: `12fc0f91d1da97c16e401a6a13853f195eec6a01cc8837bba915bc85037fb32d`
- mutant-reordered-caller-slices exit1: `7a2b3269241afcb94ec004ac34e0393639ac672f5cb3cc088702dc0003b5c921`

Frozen source hashes:

- go.mod: `5f40cde18c2d82fe5d57f3a8822377c12e473f1026f174165dfecd126bea3eeb`
- tests/oracle.go: `22e91fd0c95e778f9e8e68480bcb586fb4fe64d4d3c0ebb9b0c56b887b7ac0be`
- tests/oracle_test.go: `8c10cdab499b5e0e9260848548adae83fc788b9f1c26defae054dd06c9cf5b2c`
- tests/model_test.go: `b0f3b9d063c225eb887cecaf16f4058f0ed07ae8f14c3d92c49acacabb0a931e`
- Accepted scope report: `a4f53ac068916ba94897bfeed8275a594c2b2127ed7b858cf8dcb0a45045eef4`
- Mutation driver: `6c89a5789eba75faf5f47a9dfd41879aa57e83cf6d6459e1f4f856bf4a38708b`

### Limits and delivery

No complete/contiguous lane, omitted-event detection, capture authenticity, raw-frame
correspondence, operation causality, physical effect, successful syscall, durable
publication, settlement, full roundtrip, elapsed timing, start/stop permission or
native absence is established. Same-operation control ordering is the recommended
next bounded slice and is deferred here; full trace/native and first-run gates also
remain deferred. Child execution and product admission stay BLOCKED. Brain owns
fresh review, immutable canonical pinning, commits, pushes and shared PR38 delivery.
The author provides no independent-review readiness verdict.

### G3a12 Brain acceptance after independent review

PASSED: fresh independent review instance 1 of 3 returned **Ready**, no actionable
findings. Report SHA256 `b4b3439e43c40466703442212b77b707ac2915bb47f24fca0a2627e239567ee1` is retained in canonical
`.planning/c5b19-transport-lanes/review-1.md`, with its source-first preliminary ledger.
Reviewer independently reran offline Go 1.25.13 test/race/vet/build and verified
frozen hashes, prior provenance and twelve mutation logs with seventeen intended
assertions. Canonical baseline and mutation executions were inspected evidence,
not reviewer reruns. Reviewed source/test bytes remain unchanged; only acceptance
metadata follows the freeze. Brain owns immutable pinning and canonical publication;
archive PR #38 remains draft. Full Gate 3 remains IN_PROGRESS — TRENDING_GOOD;
child execution, Gates 4–6 and admission remain BLOCKED. No child fixture ran.

## D1 offline integration checkpoint, December 13, 2026

IN_PROGRESS — TRENDING_GOOD for D1. This is a partial implementation of the
[completion plan](https://github.com/Shrimpworks/capsule-corp/blob/3347263cd9057db22aa698e6aad6fc8bb8062e8b/docs/C5B19_GATE3_COMPLETION_PLAN.md).
Only deterministic synthetic evidence was consumed. The checker has no
executable entry point, Supervisor import, process operations or result authority.
Gate 4, native execution and product admission remain BLOCKED.

### Supported observations

Can the existing byte checks distinguish a complete fixed attempt from
partial or contradictory evidence? The v1 test adapter uses one-based lane
sequences, caller-supplied expected and observed executable digests, a single
payload-free harness entry and per-operation request/reply captures. These are
synthetic conventions pending producer integration. The digest comparisons do
not establish the origin of an executable. No claimed pass bit is consumed.

- A failed, control-applied preparation with no record or child observations
  yields preparationRefused. Missing worker/control correspondence fails.
- Confirmed preparation, runner identity, and terminal settlement are required
  for absenceRecorded. A wall stop or exact cancellation before or after start
  may lead to this result. Setup and wall service use the original anchors.
  The exact child must be observed live before the signal latch. Each later
  wait is paced from the previous zero result. Only the synthetic forced-stop
  status 9 and exact PID can support the modeled absence. The final record
  must correspond to the accepted terminal operation.
- All other histories return invalidAttempt. Unsupported histories include
  potentially valid diagnostic cases. This verdict alone cannot distinguish
  actual timing failure from missing evidence. No verdict grants public
  completion or capacity.

### Reproduction and limits

From this experiment directory on Darwin ARM64, export GOTOOLCHAIN=go1.25.13
and GOPROXY=off. Run go test -count=1 ./..., go test -race -count=1 ./...,
go vet ./... and go build ./... against the offline Go package only.

The first test failed to compile without checkAttempt. A one-tick late wall
service initially passed and now fails. Fresh review 1 identified missing
pre-latch live observation. TestPreSignalObservation/missing reproduced
acceptance of an unsafe trace before correction. Review 2 confirmed the
corrected ordering and highlighted the missing terminal-status mutation.
TestTerminalWait now distinguishes the final wait from the initial live check.

The synthetic generators retain the input traces and changes. Removing
each of the following checks individually in a temporary copy produced
the indicated failing tests, then the original source was restored.

| Removed or weakened check | Observed failing case |
| --- | --- |
| Pre-latch identity | TestPreSignalObservation/pid |
| Wait pacing | TestWaitPacingAndBudget, 23,999 ticks |
| Exact wall service | TestAttemptClocks, one tick late |
| Setup equality refusal | TestAttemptClocks, delayed token result at 24,000,000 ticks |
| Latest terminal record | TestAttemptMutations/stale-record |
| Supervisor digest comparison | TestAttemptMutations/supervisor |
| Absence identity | TestAttemptMutations, kind 25 offset 128 |
| High product word | TestAttemptClocks, wrapped product |
| Terminal status | TestTerminalWait/status |
| Terminal PID and status together | TestTerminalWait/pid |

The setup mutation originally survived because the test shifted wall service
as well. Restricting the delay to the token result and post-service isolated
the intended bound. The terminal PID comparison alone survived because the
field decoder requires matching PID for nonzero status and this grammar
requires status 9. The paired mutation failed. No exhaustive coverage claim.

Remaining D1 work includes pending and uncertain writes during stop,
same-tick races, store fault sites, explicit timing/failure classifications,
full trace capacity and readiness/EOF/EINTR simulations, C5b18 differential
coverage and integrated restoration evidence. The current budget test checks
arithmetic and paced waits only. D2–D4 and first-run work are not accepted.

## D1 offline review checkpoint

The [completion plan](https://github.com/Shrimpworks/capsule-corp/blob/3347263cd9057db22aa698e6aad6fc8bb8062e8b/docs/C5B19_GATE3_COMPLETION_PLAN.md)
defines the scope. The integrated checker consumes supplied synthetic evidence only.
Independent review 3 returned `BLOCKED` at
`cdb4c4a3533e7f4eede307a57f8a2746e3e48055`. The finding is accepted.
Pending identity or terminal storage concealed a timing violation. The correction
retains that distinction in `storagePendingLate` with completion and capacity
still closed. See `inputs/ORIGINS.json` under `d1_review_correction` for the
regression matrix and revised hashes. The earlier `d1_v1` hashes describe
the reviewed candidate. All 23 negative captures were rejected again and all
18 selected mutations still failed their named tests on the correction.
Independent acceptance remains open. D2 and any child run remain on hold.

### D1 admission tie

Review 4 confirmed the pending timing fix and returned `BLOCKED` on
`6785afd2a6d1a3929bf240fdf5114e0a998ca385`. Accept the finding.
The previous same-tick test exercised the reply check. With identity applied
one tick earlier, the checker allowed admission and cancellation on the same
tick. The finite D1 corpus conservatively rejects this ambiguous history
under the experiment plan's stop precedence rule. Lane sequence still orders
events. The tie alone cannot prove when cancellation became available.
`TestAdmissionCancellationTie` also confirms the following tick remains valid.
See `inputs/ORIGINS.json` under `d1_admission_correction` for the red and green
outcomes and hashes. The project completion plan tracks independent acceptance.

## D2 offline implementation

IN_PROGRESS — TRENDING_GOOD pending independent acceptance. Base D1
b69950dae787d73642bb345c6b5484babc5d51d7. The
[Gate 3 exits](https://github.com/Shrimpworks/capsule-corp/blob/7e8007d6cafa8fd8c20ae53b9f9a9fdc1575a734/docs/C5B19_GATE3_COMPLETION_PLAN.md)
bound the work. D3 transport and D4 packaging remain separate. No fixture,
live store, child or service ran. No product admission.

### Interfaces, locks and limits

C owns big-endian encoding, canonical re-encoding, one pending control copy,
exact reply application and cancellation, bounded assembly and a single
whole-write check. Control must stop on any transport failure. Only D3 can
establish custody, consume actual pipe readiness, stop and enforce deadlines.
The worker entry receives a private received copy. It cannot clear control
pending. D3 must supply the sole pre-enrolled storage thread, a pinned 0700
directory descriptor with close-on-exec, a worker-local observation hook and
the verified nonblocking control transport. No concurrent descriptor reuse
or directory mutation is in scope. C records no control clock.

The process-lifetime enrollment mutex admits one storage thread. Thread-local
state scopes the call and preconfigured A–D fault. The worker calls only
BridgeApply with fixed input/output. Go sync.Once installs the worker, whose
TryLock refuses concurrent entry. Go copies, validates and orders publication.
Worker-only C shims operate relative to the borrowed directory. The exclusive
owner file and nonblocking flock remain held to process exit. Stale names
refuse reuse. A failed operation leaves residue for harness review. The
candidate is written once, synced, closed, renamed, then the directory is
synced. The final sync failure returns indeterminate. A missing reply cannot
establish settlement. Go has no lifecycle or control-descriptor interface.

The ecosystem C5b19 exchange row selects platform APIs and narrow framing.
Apple CommonCrypto and Go crypto/sha256 supply hashing. No new module,
generated schema or general queue. The explicit c519archive build tag
selects the bridge because standalone executable linking lacks C worker
symbols. Always build, vet and link it separately as below. inputs/ORIGINS.json
retains the Go import closure and mutation diagnostics. The Gate 3 owner must
repeat correspondence and restoration on any pin change. Removing this
experiment requires no product migration. Actual linked runtime, waiter and
descriptor closure remain Gate 4 obligations.

### Reproduce on Darwin arm64

From this directory with Apple clang 21 and Go 1.25.13 installed, run

```sh
export GOTOOLCHAIN=go1.25.13 GOPROXY=off
out="$(mktemp -d)"
cat >"$out/check.py" <<'PY'
import re,subprocess,itertools,sys
data=bytes.fromhex(''.join(re.findall(r'^\s*"([0-9a-f]+)",',open('source/store/store_test.go').read(),re.M)))
assert len(data)==3315,len(data)
cases=list(itertools.product((2,3),range(1,5),(0,800,1200,1600),(0,)))+[(0,0,0,i) for i in range(8)]
for case in cases:
 subprocess.run([sys.argv[1],*map(str,case)],input=data,check=True)
print(len(cases),'linked cases passed')
PY
set -e
test -z "$(gofmt -l source)"
go test -count=1 ./...
go test -count=1 -race ./...
go vet ./...
go build ./...
go vet -tags c519archive ./source/bridge
go build -tags c519archive -buildmode=c-archive -o "$out/d2.a" ./source/bridge
clang -std=c11 -Wall -Wextra -Werror -c inputs/protocol.c -o "$out/protocol.o"
clang -std=c11 -Wall -Wextra -Werror -DC519_CHECK -Iinputs -include "$out/d2.h" inputs/protocol.c "$out/d2.a" -framework CoreFoundation -framework Security -o "$out/d2-check"
python3 "$out/check.py" "$out/d2-check"
```

The 16 fixture strings were exported in a temporary test using the unchanged
D1 confirmedScript, tick increment, cancel, stop, write(3,1,true,1) and
expect(absenceRecorded). Each row uses Request, recordFromRequest, WorkerSent
and replyFromRequest outcomes 2 and 3. The last frame is the attempt's Cancel.
The linked driver uses only simulated effects under C519_CHECK. It compares
the actual C encoders and Go archive with these bytes across 32 delay cases,
normal publication and seven preparation failures. It checks short, zero,
error and excess writes, malformed frames, replay, and preparation expiry.
Go tests separately model stalled operations, aliases, uncertainty and
substitution. D1 remains the independent supplied-history verdict.

Initial tests failed on missing Worker, Cancel and protocol.c. The late
preparation test failed before the sticky expiry guard. All above checks
then passed. Removing TryLock alone with the matching unlock initially
escaped the nested-call test because closed was already true. A held-lock
test now covers contention before snapshot. All seven selected weakened
versions failed their named tests. No exhaustive mutation claim.

### D2 independent review 1

`BLOCKED` on b8f7a08e13f11c9b02ff739360fae4b4333c068a. Accept the P2 test
finding. A temporary copy with the C generation comparison removed passed
all 40 cases. Rejecting the original reply was insufficient evidence of
request refusal. The driver now asserts the exact expected begin verdict for
every one-byte XOR-1 request mutation. Only a fresh later operation ID or
a structurally distinct first runner can pass and neither may consume the
original reply. Also refuse operation reuse, a jointly substituted terminal
runner and absence, and missing confirmed prefix. The same weakened copy now
fails at accepted==alternative. Restoring the guard passes all 40 linked cases.

## D3 simulated control and trace replay

IN_PROGRESS — TRENDING_GOOD pending independent review. This experiment
uses the [D3 exits](https://github.com/Shrimpworks/capsule-corp/blob/2821ff8410a9c7a8875eac250ccebb1d826c6be6/docs/C5B19_GATE3_COMPLETION_PLAN.md)
and D2 b470951d6f4d55f95d561547a4d8df5a2ae00af8. Recheck the D1/D2
source hashes before reproduction. No fixture, live store, guest or installed
service ran. The native objects are compile-only. No native entry program,
run decision, scheduling guarantee, hardware durability or custody claim.

### Source and authority inventory

- The clock uses Darwin continuous ticks and a single frozen numer/denom,
  copied to private lane clocks. A regressed sample poisons its lane. Checked
  deadlines refuse a nonrepresentable anchor. The 96/84-bit products fit
  unsigned 128 bits. Clock tests exercise three ratios, overflow, regression,
  exact 1,000/1,200 ms and one tick on each side.
- supervisor.c preconfigures worker pipes and the start gate, checks pipe
  minima and configures nonblocking control ends. The separate harness must
  supply a dedicated cancellation channel and protect its writer. D4 must
  establish exclusive waiter, executable readback, directory identity, fixed
  cwd, authorization and descriptor ownership before the private entry point.
  The caller exits the single-attempt Supervisor on failure. No join or retry.
- Only control creates the direct fixture, holds its positive PID, samples
  deadlines, admits start, applies results, latches stop and calls waitpid or
  signals the exact unreaped child. One zero-return probe precedes the latch.
  No Go call, worker lock or filesystem serialization in native control during
  custody. A failed or missing observation cannot establish absence.
- One worker uses D2 enrollment, BridgeApply and the owner lock. A–C use the
  pre-delay observer, D drops the response after recording its outcome.
  E/F stall final control admission or token service. No second request before
  settlement. Control serializes after absence before draining any remaining
  reply. Separate lane files reserve the full slot region, three requests,
  three replies, cancellation and an eight-byte count trailer. Worker evidence
  flush precedes the delay. Harness serialization belongs to D4.
- C519_SIM alone links the D2 in-memory test backend. A deterministic scheduler
  steps the worker during simulated endpoint service with separate time and
  reply availability. A stuck edge is a frozen prefix. Worker dispatch inside
  simulated polling is excluded from native control. The synthetic harness
  supplies kind 29. The test driver may inspect partial memory on failed
  custody. Native control may not serialize it during custody.

### Evidence

The initial clock test failed to compile before the clock declarations.
Empty replay failed before the producer existed. The first 59-case replay
exposed a wrong expected verdict for a 1,200-ms E stall. Corrected to timing
violation and covered both E and F at all four delays. Expanded negative
tests exposed missing refusal of excess bytes. The reader now checks one
extra byte. A pending write at the stop edge cannot release start.

The D3 entry in inputs/ORIGINS.json retains source hashes, comparison drivers,
case digests, sample raw captures and compiled mutation traces. The replay
overlay is test-only. It invokes the unchanged D1 checkAttempt over supplied
bytes. File names encode the scenario, operation, site, delay, blocked flag and
expected D1 verdict. Each binary field has a u32 big-endian byte count. Order
is three lanes, cancellation, visible record, then three sets of control request,
worker receipt, worker send and control receipt. The driver also changes one
generation and claims success on each structurally valid history. All such
mutations must fail. The delayed-stop mutant produces a valid timing failure.
The other thirteen targeted mutants produce invalid evidence. The diagnostics
refer to temporary paths. Neither checksums nor self-generated traces
authenticate their producer.

### Offline reproduction

Review the four test drivers in inputs/ORIGINS.json before extraction.
Use the D2 toolchain on Darwin arm64. No native executable is linked here.

```sh
set -eu
export GOTOOLCHAIN=go1.25.13 GOPROXY=off
out=$(mktemp -d)
export C519_TRACES="$out/traces"
mkdir "$C519_TRACES"
python3 - "$out" <<'PY'
from pathlib import Path
import sys,json
out=Path(sys.argv[1])
d=json.load(open('inputs/ORIGINS.json'))['d3']
for name in ('sim3.py','replay.go','mut3.py','edits.json'):
    (out/name).write_text(d['drivers'][name])
(out/'d3.json').write_text(json.dumps({'Replace':{str(Path.cwd()/'tests/d3_test.go'):str(out/'replay.go')}}))
PY
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./...
go vet -tags c519archive ./source/bridge
go build -tags c519archive -buildmode=c-archive -o "$out/d2.a" ./source/bridge
clang -std=c11 -Wall -Wextra -Werror -DC519_CLOCK_TEST inputs/clock.c -o "$out/clock"
"$out/clock"
for unit in supervisor protocol clock; do
  clang -std=c11 -Wall -Wextra -Werror -c "inputs/$unit.c" -o "$out/$unit.o"
done
clang -std=c11 -Wall -Wextra -Werror -DC519_SIM inputs/supervisor.c inputs/clock.c "$out/d2.a" -framework CoreFoundation -framework Security -o "$out/simulation"
python3 "$out/sim3.py" "$out/simulation" "$C519_TRACES"
go test -count=1 -overlay "$out/d3.json" -run '^TestD3Replay$' ./tests
python3 "$out/mut3.py" "$out"
```

### D3 review round 1

Independent GPT-6.3 Astra High review returned `BLOCKED` at
2f142b83aff03f9e8d32744d1b0345e9cedccd7f. All four findings accepted.

- P1 identity. A failed binding could still lead to simulated signalling.
  Failed, zero or substituted identity now prevents start and signal. A
  substitution before stop prevents signal. The worker has no such authority.
- P1 shutdown. Pre-poll time alone let a late EOF through. Poll uses the
  remaining interval and control resamples after service. The first test
  added the simulated poll increment twice. The corrected pair uses the
  original boundary, exactly two seconds and one tick beyond.
- P2 capacity. The 6,999-wait case had only 28 other slots. Two more runs
  put pressure on the actual control writer inside cleanup. D1 checks
  14,510 slots, including 512 non-wait events, and refuses the extra slot.
  Both intentionally padded histories fail lifecycle validation. The C writer
  refuses the overflowing event without changing its recorded prefix.
- P2 receipt. A ready reply was read before stop and logged after absence.
  Leave it unread when stop wins. Record kind 7 and the sidecar at receipt,
  separately from kind 8. Simulated read and receipt ticks must match.

The failed identity and late EOF assertions reproduced before correction.
All 101 histories met their expected verdicts after correction. The fourteen
compiled mutation cases were repeated against the revised implementation.

### D3 review round 2

Independent GPT-6.2 Sol High review returned `BLOCKED` at
5f92c5f3b29768b1c40ac815a500227a97216232. Accepted all three findings.

- P1 cancellation. A misbound frame concurrent with the wall could be lost
  and return success. Capture and validate it before deadline selection.
  The badWall regression failed before correction. Malformed frames carry
  a trace fault. Keep the earlier wall anchor even after a late wake.
  When a valid cancellation coincides with a deadline, keep both observations
  and fail closed. The frozen D1 grammar cannot credit simultaneous triggers.
  The same conservative rule covers start and settlement ties.
- P2 publication. A worker write end was missing O_NONBLOCK. Test the shared
  descriptor configuration and use one nonblocking worker write. The first
  replyAgain assertion failed before injection. EAGAIN, EPIPE, short and zero
  writes now leave settlement pending and never license retry or start.
- P2 framing. Accumulate short worker requests and cancellation reads within
  their exact bounds. Short reads of an atomic cancellation continue under
  nonblocking I/O. Missing remainder, mid-frame EOF and excess fail closed.
  Exercise all three split frames, partial EOFs and competing readiness.

All 122 expected verdicts and 14 compiled mutation checks passed after these
corrections. The D1/D2 implementation hashes remain unchanged.

### D3 final paired review and corrections

`BLOCKED` for independent acceptance. The third and final round consisted
of two fresh reviewers at 18c99bddaf84f71a9a05dc9a1367b7365a4f2dfc.
Both returned Not ready. Accept both distinct findings.

- GPT-6.3 Astra High P1. At exact setup expiry a one-tick delay before
  fatal service could produce a timely disposition. fatalTick reproduced
  local success. The correction uses the actual kind 18 service sample and
  preserves earlier lateness. The new case requires a timing violation.
- GPT-6.3 Astra High and GPT-6.1 Sol High P2. Both identified backdated
  preparation cancellation. Sol reproduced missing kind 19 independently.
  prepTick and preSpawnTick reproduced loss of evidence or stale service
  time. Kind 19 now records the current sample and retains the original
  ingress action in its auxiliary field. Both tests require a one-tick
  separation, intact trace, no creation and preparation refusal.

The implementation task verified the correction against 125 histories
and the 14 compiled mutations. The correction changes timing behavior and
has no fresh independent verdict. The user-defined three rounds are
exhausted. Keep D3 acceptance and D4 blocked pending owner disposition.

## D3 acceptance and D4 offline handoff, December 14

D3 PASSED at 8d4fa7e8ee3958d348acf7440cf1f4bca7d8bc0d. A fresh scoped
Astra High verification checked full-width fatalTick, prepTick and preSpawnTick
observations, the setup deadline pair, 125 histories and 14 mutations after the
three overnight reviews. This supersedes the pending D3 decision above.

D4 IN_PROGRESS — TRENDING_GOOD. From this directory run scripts/check.sh twice
in separate clean source copies on the frozen host. Only test builds with
simulated effects and the synthetic oracle execute. Keep the two private output
pairs reported by the script. Compare SHA256SUMS, profile, generated sources,
archive, headers, images, imported symbols, libraries and raw trace hashes.
Investigate all differences before review, including path-dependent dependency
metadata. Never copy a result between directories. Live reproduction in two
fresh disposable roots remains BLOCKED for Gate 5.

- scripts/build.sh packages tests/oracle.go with only its package declaration
  changed and a bounded reader. The separate synthetic build substitutes D3
  digest constants. The oracle owns no waiter or lifecycle action. It reads
  distinct sparse lane snapshots and the post-reap record. No shell watchdog.
- inputs/harness.c supplies both native entry points. The harness owns the
  Supervisor and its cancellation writer. Only Supervisor owns the fixture.
  Default SIGCHLD and no SA_NOCLDWAIT are mandatory. Control uses Mach
  continuous ticks and one worker, with owner lock confined to store effects.
  The reserved harness event uses the payload-free kind 29 subset. Preserve
  every attempt for manual cleanup after checking status, record and worker
  shutdown. Never infer fixture absence from containment.
- inputs/fixture.c checks the pre-read alarm and FD premises alongside D3's
  explicit spawn actions. Gate 4 must inspect actual linked runtime behavior,
  including Go signal initialization, all wait paths, auto-reap and synthesized
  environment, and establish exclusive access to an immutable private root.
  A same-user concurrent writer invalidates pathname identity.
- scripts/run.sh and both native entries refuse all deployments. The zero pin
  is deliberately unusable. No owner decision, run token or activation path
  ships. The independent decision must bind the reviewed inventory outside
  the images (embedding their own hashes would be circular). Re-review any
  changed bytes before permission. Keep child creation BLOCKED.
- One case per fresh directory after authorization. normal, cancel, 2/3 at
  A–D and 0 at E/F each at 0, 800, 1200 and 1600 ms. Stop on any uncertainty.
  Keep preparation faults, indefinite blockage, competing waiters, natural
  exits, lost responses, frame errors and late scheduling in the synthetic
  D3 matrix. Retain the 14 restoration rejections and snapshot negatives.
  Native and sanitizer images are compile-only. No timing or admission claim.

## D4 first review correction

GPT-6.3 Astra High marked 7a78f3a BLOCKED. The revised build records
source hashes in SOURCES, hashes the complete output in SHA256SUMS and
retains the portable inventory in inputs/ORIGINS.json. Git binds PLAN and
ORIGINS to avoid self-digests. Dependency JSON has local paths, so compare
import lists separately. ZERO_AR_DATE, omitted Go build IDs and stripped
linker debug paths remove observed image differences. Inspect all resulting
symbols and dynamic libraries again at Gate 4.

The harness now captures case and readback hashes separately from the
oracle's compiled expectations. E/F delay checks use the actual control
ticks. Cancellation is requested once after 500 ms from Supervisor spawn.
Early delivery relative to preparation or missing ingress fails the run.
Synthetic negatives include mislabeled stalls, changed and truncated
snapshots, missing authorization and changed inventory. Fixture test builds
replace effects around the same admission and read code. Harness tests
simulate EINTR, a late wake, delayed cancellation and unresolved custody.

The earlier zero pin description is superseded. A detached owner receipt
reader checks a private immutable 32-byte decision against the case, root
and four measured images under exclusive owner control. This local receipt
is insufficient to grant authority. Native and script release switches
are both hard closed. No provisioned receipt or live path is tested.
Gate 4 must review the separate owner release process and any changed bytes
before a first run. A failed or unresolved attempt preserves all evidence.

## D4 second review correction

GPT-6.2 Sol High marked c23f7b5 BLOCKED. The exact-deadline
watchdog assertion failed before correcting the elapsed comparison, then
passed. The harness preserves a separate 64-byte custody sidecar, even
on unresolved direct-child custody. Big-endian fields are PID (4), start
tick (8), last poll tick (8), wait result, errno and status (4 each),
watchdog tick (8), result and errno (4 each), cancellation tick (8),
write result (4) and zero reserved (4). A nonzero watchdog tick excludes
success regardless of the derived status. Only reaped direct children
reach the oracle. Unresolved custody requires manual cleanup.

Admission simulations now substitute filesystem observations underneath
the receipt reader. They cover altered permissions, identity, contents,
environment and immutable state. The release switches stay closed.
The check requires the exact paths, retained source hashes and portable
build hashes. In separate offline replay, classification and permission
to report a successful attempt are distinct. Keep timing violations,
pending storage and unknown custody adverse even when expected. The
packaged reader checks 32 store-delay histories, eight E/F histories,
normal, delayed cancellation and four adverse scenarios. Only the fake
cancel ingress schedule and synthetic harness timestamp are adapted for
packaging. No live evidence is implied.

## D4 final round and local corrections

The third round used two fresh independent reviewers at d39a50b.
GPT-6.1 Sol High returned PASSED for the offline source scope. GPT-6.3
Astra High returned BLOCKED. Both findings are addressed in this follow-up.

- The harness marks both cancellation endpoints close-on-exec, closes
  all four duplicated spawn sources and the original reader after spawn,
  and closes the writer after supervision. Simulated cleanup checks the
  exact set. A close error prevents success.
- The build supplies a second read-only verifier pinned to the sanitizer
  fixture and Supervisor. The check recomputes both pairs of digests.
  Keep matching sets together in separate roots with canonical deployment
  names. The verifier itself is ordinary Go in both sets.

D4 independent acceptance remains BLOCKED. The three-round limit is
reached. No reviewer has approved these final edits. A bounded check of
descriptor closure and paired verifier hashes is the outstanding decision.
No migration of these bytes to product packages or permission to run.

## Gate 4 remediation, December 14

Gate 3 PASSED at 8b40c2c3fb5e7be6c7be2ae5a81d67e171cfb0db.
The fresh scoped verification supersedes the pending D4 note. Gate 4
acceptance remains BLOCKED. This revision addresses the first inspection
in capsule-corp PR 423. It grants no launch, signing or cleanup authority.

- Before correction the simulated changed disposition permitted a signal
  attempt and the immutable-image negative was admitted. The revised
  simulation refuses changed disposition before wait, between live probe
  and signal and at terminal observation, automatic reaping and modeled
  competing waiters. No query proves the absence of a competing waiter.
  Native linked-waiter approval remains false. Only the isolated replay
  build substitutes that premise. Release switches remain false.
- The harness rechecks the host, private root and immutable image identity.
  Supervisor rechecks its fixture before the final time and ingress checks.
  Exclusivity against a concurrent owner, including changes to immutable
  flags, remains a required external premise. The harness hands the original
  attempt's read-only directory descriptor to the verifier as stdin.
  No writable transport descriptor crosses that handoff.
- Local evidence files supplement the unchanged wire, lane and record
  formats. Big-endian origin records the harness's directory device and inode
  plus pre-spawn tick (eight bytes each). Supervision records Supervisor PID
  (four bytes), device and inode (eight each), four single bytes for guard
  stages, clean reply EOF, signal and absence, then endpoint, shutdown and
  EOF observations (eight each). Guard bits 1, 2, 4 and 8 record pre-probe,
  pre-signal, post-signal wait and terminal disposition checks. Missing,
  inconsistent or late evidence cannot pass. Status 124 indicates verifier
  timeout without a diagnostic write. Only synthetic tests print intermediate
  classifications.
- scripts/check.sh builds offline, checks the portable gate4 inventory
  and exercises simulated effects. Keep the reported build directory and
  the private Go WORK directory named in work.log together. generated.raw
  hashes exact generated units. generated.normalized substitutes only work
  and checkout prefixes for cross-directory comparison. go-inputs lists
  standard library inputs. Inspect sanitizer-runtime, sanitizer-imports,
  all image imports and LC_RPATH. Runtime identity at load and complete
  waiter exclusion still require review. Never use these hashes as a grant.

### Cleanup decision for a future authorized run

While the verifier is read-only, preserve the attempt. Only after a
successful verifier exit, confirmed exact child status, bounded worker EOF,
record snapshot and independent evidence retention may the disposable-root
owner clean the exact attempt. Compare the retained root and attempt device
and inode to the still-owned directories. Inspect entries without following
links and reject any unexpected name, alias or type. Account for inventory,
owner, control, worker, harness, record, origin, observed, custody and
supervision. Remove only verified individual files and the empty attempt
directory under exclusive ownership. Never traverse recursively. A candidate
file, missing evidence, mismatched identity, unresolved custody, timeout,
containment or any failure requires preservation and manual reconciliation.
No automatic cleanup or live procedure was exercised.

## Second Gate 4 review and corrections

GPT-6.2 Sol High marked c34722a BLOCKED. The follow-up supersedes
the earlier owner-only cleanup procedure and the active directory name
for a successful run. Gate 4 remains BLOCKED for live admission.

- A simulated in-range shutdown at the endpoint was accepted before the
  correction. For successful evidence the verifier now checks the exact
  absence and terminal write result before shutdown, then the EOF tick
  before the final harness observation. Adverse synthetic classification
  is separate from the custody-dependent decision.
- Re-resolve the original absolute directory path and compare the named
  directory with the working directory. Check the dyld-reported executable
  path against the selected inode. This does not authenticate the initial
  load. A separately established exclusive deployment remains mandatory.
- The harness requires a successful supervised exit, raw wait corroboration,
  no watchdog action and the bounded worker shutdown required by Supervisor
  success. It snapshots and hashes the 395-byte record, refuses a remaining
  candidate and verifies the directory. Only then may it retire the active
  attempt via a no-overwrite rename to snapshot under the same private root.
  This preserves the exact inode and all evidence for the verifier, which
  compares the record digest and directory handle. It never creates a second
  run directory. Failed or uncertain cases remain for manual reconciliation.
  A failure after retirement preserves snapshot. Later evidence disposal
  stays with the owner. No automatic recursive deletion or verifier cleanup.
- Both sanitizer reporting hooks request raw addresses for offline
  symbolization. Verify both exports and the sole pinned runtime search
  directory. The library's own pre-main initialization, interposition,
  and potential subprocess paths still require independent review.
  Include indirect imports from otool -Iv alongside nm, especially for Go.
  Neither the linked-waiter premise nor owner authorization is enabled.

### Inherited channels

Before worker enrollment, Supervisor compares FDs 4 and 5 to the distinct
empty owned control and worker files relative to FD 3. It rejects aliasing,
append mode, incorrect access and unexpected file types. FD 6 must be a
read-only FIFO. The shared predicate is exercised against synthetic modes,
swapped identities and aliases. The instrumented configuration remains
compile-only pending separate resolution of sanitizer pre-main behavior.
No live authorization has been supplied.

## Final dual review and local follow-up

At 520d253, GPT-6.1 Sol High passed the bounded offline review and
GPT-6.3 Astra High returned BLOCKED. Both withheld Gate 4 acceptance.
Two corrective changes follow that review.

1. The simulated Supervisor now uses PID 41 and its fixture uses PID 42.
   Matching custody and supervision files that both name the fixture
   previously passed. The verifier now rejects that alias against the
   kind-10 creation event. The new negative failed before correction.
2. The harness checks its entry descriptor set and uses the Darwin
   POSIX_SPAWN_SETEXEC replacement operation with CLOEXEC_DEFAULT instead
   of plain execve for the verifier. This is the same process role and
   lifetime. The only allowlisted descriptors are the original attempt
   directory at stdin and /dev/null at stdout and stderr. There is no
   alternative launch if setup fails. Synthetic tests cover an extra FD,
   missing stdin and the configured replacement flags and descriptor set.

These changes have local evidence only. The three-round cap has been
reached. Gate 4 acceptance and first-run permission remain BLOCKED.
The ordinary and instrumented native paths remain disabled. Neither a
build nor a review is permission to create any live fixture.

## Gate 4B ordinary build, December 14, 2026

The [reviewed amendment](https://github.com/Shrimpworks/capsule-corp/blob/2f19114b9388df2c226b8417eb80b5b2998cadd7/docs/C5B19_GATE2_IMPLEMENTATION_PACKET.md#gate-4a-amendment--separate-configuration-decisions)
separates configuration reviews. From this directory use `scripts/check.sh --ordinary`
for the offline suite or `scripts/build.sh --ordinary` for compilation alone.
Neither path requires the diagnostic runtime. The original no-argument
commands still produce combined offline evidence only. Other arguments
are refused. Only the check command compares the build to retained pins.

The gate4b inventory retains 30 ordinary hashes from gate4 and pins the
current 18 shared source files. Git binds this plan and ORIGINS.json.
The check also requires an exact build directory including the five local
records and SHA256SUMS. Preserve generated units with their raw inventory.
These checks cover the build snapshot only. Continuous ownership, actual
runtime behavior and deployment remain separate admission requirements.
Both configurations remain **BLOCKED** for execution. No change to the
experiment binaries, process authority or release switches is intended.

### Gate 4B round-one corrections

The gate4b entry above records the first reviewed build. The active
gate4b_review entry pins the revised ordinary and combined outputs and
shared sources. The verifier rejects a worker event before the matching
request or a prewrite after receipt. Equal readings and late write
completion remain valid. A fresh deployment contains only fixture,
supervisor, harness, oracle and gate4.approval. The wrapper resides outside
that directory. Only attempt may appear during work, renamed to snapshot
after clean containment. Initial attempt files are control, worker, harness
and inventory. Successful verification requires those four plus record,
record.digest, supervision, origin, custody and observed. Extra names
fail admission. Directory snapshots cannot establish lifetime exclusivity.

Execution remains **BLOCKED**. The separate verifier timer uses Go
monotonic time on Darwin. Sleep-inclusive expiry is unresolved. Keep
release closed pending clock, deployment and runtime review.

### Gate 4B continuous verifier clock and custody checks

The active gate4b_clock inventory replaces gate4b_review for this build.
Reuse inputs/clock.c and clock.h inside the generated post-reap verifier
through the pinned Go cgo toolchain. The external link omits DWARF and
retains symbols. Inspect each oracle work log and normalized generated
inventory alongside the bridge. The ordinary build has 31 portable
entries and the combined build has 56. No new Go module, external ABI,
helper, grant, transport, process or launch authority is introduced.

The nine-second limit begins in verifier main. Go ticker events schedule
one-millisecond checks. Only continuous samples decide expiry, including
the final decision. Invalid timebase, zero, regression and elapsed time
at or beyond nine seconds fail closed. This is an in-process budget,
without a guarantee of scheduling while asleep or while blocked in the OS.
The new direct call-site check uses the indirect table and disassembly
of the four ordinary images. It cannot establish dynamic library behavior.
The directory tests use disposable empty placeholders.

Both configurations remain **BLOCKED** for live execution. Same-user
immutability, pre-main loader state, lifetime waiter and disposition
exclusion and a separate reviewed release mechanism remain unresolved.
