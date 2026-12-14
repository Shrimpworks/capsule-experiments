# C5b19 custody v2 — offline implementation

December 14, 2026. **IN_PROGRESS — TRENDING_GOOD** for independent
offline review. Live work remains **BLOCKED**. Owner is the Capsule maintainer.

Can the [accepted packet](https://github.com/Shrimpworks/capsule-corp/blob/b1cf21853de968e73290653494f4a593a7ff8496/docs/C5B19_GATE2_SUCCESSOR.md)
preserve the original ordering and independent verifier in a simulated
workflow with one-use approval and acknowledged writer disposal?
[ADR-0048 adoption](https://github.com/Shrimpworks/capsule-corp/blob/f2a6ac8bc0ccdafe62a8b9801d7c2c8e26bee017/docs/adr/0048-separate-c5b19-evidence-custody.md)
covers this experiment only. This sibling replaces the harness entry and
packaging driver. No product imports. Frozen base 5efead56. Origin records
retain the inherited simulation and mutation drivers only.

## Reproduce

Use the pinned macOS 26.6.2 25G83 arm64 profile with Xcode 26.6,
SDK 26.5, clang 21.0.0 and local Go 1.25.13. Run `scripts/check.sh`
in this directory. Network module lookup is off. The first line naming
a private test directory identifies generated main.go, oracle.go, fixed.go,
the test binaries and the traces and mutation results. Retain this source
revision with results. No installed service, native fixture, live Supervisor,
operational signing, grant, worker storage operation or user data is needed.
scripts/run.sh always refuses. Do not load deployment files or use these
public deterministic test vectors as authority.

## Method and claim limit

- The harness reduces simulated observations. The C handoff suite exercises
  the phase guards, loss at each step, failed writer release, terminal
  refusal, time, scope and all 1024 close masks with both reap outcomes.
  Primitive success and failure observations stand in for platform calls.
- The original C519_SIM and independent Go oracle exercise the inherited
  traces. The generated replay in scripts/build.sh packs the normal and
  cancellation histories into fixed-size lanes and a virtual FD table.
  It uses the Go standard library with public fixture scalars 1 and 2
  for deterministic P-256 test signatures. Real service and owner keys
  are neither provisioned nor accessed. The verifier checks framed data,
  purpose, canonical signatures, hashes, identity, membership and time.
- Deployment files are inert, pinned data fixtures. The ordinary fixture
  uses a fixed normal owner input and a separate synthetic cancel tuple.
  Diagnostic substitution must fail. No diagnostic executable is admitted.
  Profile enforcement, GUI, hardware keys, trusted UTC, non-restorable
  paper custody, launchd, XPC, bookmark and FD rights, signing ACLs,
  crash durability, runtime closure, actual timing and containment remain
  unproven. No runnable image or production authority follows.
- Retain the original 125 histories, 14 supervisor mutations, five
  custody refusals and 46 packaged classifications. The two clean
  histories also exercise both sealed pipes, acknowledgment, each
  single-byte XOR-1 mutation and read-only descriptor mutations. The
  unmodified fixtures must pass again after restoration. All changes to
  actual deployment, pins or authority require renewed review.

## Offline provenance

The 35 non-generated source inputs include this plan and exclude release.bin,
owner.bin and peer.bin. The offline closure binds the role objects, generated
oracle and driver, build recipe, tool versions, peer profile and bindings.
The generated fixed.go embeds the release and is outside that digest to
avoid self-reference. This proves consistency only against the reviewed
tree. Actual images, shared libraries, code signatures and installed
dependencies need a different qualified release. The deployment fixture
deliberately cannot launch anything. Final status is recorded in the
[project work plan](https://github.com/Shrimpworks/capsule-corp/blob/codex/gate4-review/docs/CURRENT_WORK_PLAN.md).
