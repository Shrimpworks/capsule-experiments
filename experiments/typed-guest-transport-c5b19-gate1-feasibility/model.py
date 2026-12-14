"""Gate 1 design model only. No real approval, process, time or filesystem inputs."""
from dataclasses import dataclass, replace

CAP = 65536


def require(condition, name):
    if not condition:
        raise SystemExit("unexpected model result: " + name)


def go_attempts_write(soft, hard):
    # Pinned syscall/rlimit.go after a successful query, before Darwin adjustment.
    return hard > 0 and soft < hard - 1


def limits(approved, before, current, table, room):
    return (4 <= approved <= CAP and before == current == (approved, approved)
            and table is not None and 4 <= table <= CAP and room is True)


@dataclass(frozen=True)
class Facts:
    publication: tuple = ("ancestor-A", "v1", "ordinary")
    root: str = "bound-A"
    protected: bool = True
    grant: str = "fresh"
    consumed: bool = False
    reserved: bool = False
    same_publication: bool = True
    peer_excluded: bool = True
    custody: bool = True
    compatible_limits: bool = True
    writers: tuple = ()
    reaped: bool = True
    shutdown: bool = True
    owner_entry: str = "bound-regular-empty"
    snapshot: str = "bound-A"
    handoff: str = "complete"


# One known grant in an ideal sequential ledger independent of caller facts.
# Only the spent bit survives a simulated restart. Never retry a failed finish.
@dataclass
class Ledger:
    spent: bool = False
    pending: bool = False


def reserve(ledger, f):
    if (ledger.spent or f.publication != ("ancestor-A", "v1", "ordinary") or f.root != "bound-A"
            or f.grant != "fresh" or f.consumed or f.reserved
            or not all(x is True for x in (f.protected, f.peer_excluded, f.custody,
                                           f.compatible_limits, f.same_publication))):
        return None
    ledger.spent = ledger.pending = True
    return replace(f, grant="spent", consumed=True, reserved=True)


def finish(ledger, f):
    if not ledger.spent or not ledger.pending:
        return False
    ledger.pending = False
    if f is None or f.publication != ("ancestor-A", "v1", "ordinary"):
        return False
    if (f.grant != "spent" or not f.consumed or not f.reserved
            or f.writers != () or f.root != "bound-A" or f.snapshot != f.root
            or f.owner_entry != "bound-regular-empty" or f.handoff != "complete"):
        return False
    return all(x is True for x in (f.same_publication, f.peer_excluded, f.protected,
                                   f.custody, f.compatible_limits, f.reaped, f.shutdown))


base = Facts()
ledger = Ledger()
spent = reserve(ledger, base)
require(finish(ledger, spent), "consistent synthetic state")
require(not finish(ledger, spent), "repeated finish")
require(not finish(Ledger(), base), "no consumption")
require(reserve(ledger, replace(base)) is None, "copied fresh facts")
require(reserve(Ledger(spent=True), base) is None, "restart with fresh copy")
require(reserve(Ledger(), replace(spent, reserved=False)) is None, "restart after consumption")
before = {
    "changed ancestor": dict(publication=("ancestor-B", "v1", "ordinary")),
    "stale image": dict(publication=("ancestor-A", "v0", "ordinary")),
    "mixed configuration": dict(publication=("ancestor-A", "v1", "asan")),
    "unprotected launcher": dict(protected=False),
    "wrong attempt parent": dict(root="other"),
    "unknown grant": dict(grant="uncertain"),
    "unknown runtime": dict(custody=None),
    "changed limit": dict(compatible_limits=False),
    "stale writer": dict(peer_excluded=False),
}
after = {
    "retained control": dict(writers=("control",)),
    "retained worker": dict(writers=("worker",)),
    "both originals": dict(writers=("control", "worker")),
    "retained mapping": dict(writers=("mapping",)),
    "unknown close": dict(writers=None),
    "substituted tuple": dict(publication=("ancestor-A", "stale", "ordinary")),
    "concurrent update": dict(same_publication=False),
    "snapshot substitution": dict(snapshot="other"),
    "missing lock record": dict(owner_entry="missing"),
    "changed lock record": dict(owner_entry="different"),
    "interrupted handoff": dict(handoff="interrupted"),
    "no shutdown": dict(shutdown=False),
    "uncertain reap": dict(reaped=None),
    "waiter or disposition changed": dict(custody=False),
    "peer access": dict(peer_excluded=False),
    "runtime limit drift": dict(compatible_limits=False),
}
for label, changes in before.items():
    require(reserve(Ledger(), replace(base, **changes)) is None, label)
for label, changes in after.items():
    attempt = Ledger()
    original = reserve(attempt, base)
    failed = replace(original, **changes)
    require(not finish(attempt, failed), label)
    require(not finish(attempt, original) and reserve(attempt, base) is None, label)
print("model only:", len(before), "preconditions and", len(after), "handoff faults rejected")
for soft, hard, attempt, compatible in (
    (65536, 65536, False, True), (65537, 65537, False, False),
    (65536, 65537, False, False), (65535, 65537, True, False)
):
    require(go_attempts_write(soft, hard) == attempt, "Go initialization")
    require(limits(soft, (soft, hard), (soft, hard), soft, True) == compatible, "limit policy")
    print(soft, hard, "Go attempts write", attempt, "model compatible", compatible)
pair = (CAP, CAP)
for observed, table, room in ((None, CAP, True), ((CAP-1, CAP), CAP, True),
                              (pair, CAP+1, True), (pair, None, True),
                              (pair, 3, True), (pair, CAP, False)):
    require(not limits(CAP, pair, observed, table, room), "drift, table or headroom")
print("PASSED model checks only. Platform enforcement BLOCKED.")
