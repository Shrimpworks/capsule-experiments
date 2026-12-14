"""Abstract feasibility only. No keys, files, services or process operations."""
from dataclasses import dataclass, replace
from itertools import product


def require(ok, reason):
    if not ok:
        raise SystemExit(reason)


@dataclass(frozen=True)
class Request:
    grant: str
    tuple_id: str  # represents every approved input including epoch and roots
    instance: str  # represents fresh challenges and authenticated peer sessions


class Witness:
    """Ideal external ledger. Equality with issued models verified signatures."""
    def __init__(self):
        self.spent = False
        self.issued = None

    def decide(self, req, interrupt=False):
        if self.spent or (req.grant, req.tuple_id) != ("G", "ordinary-A"):
            return None
        self.spent = True
        if interrupt:
            return None
        self.issued = req
        return req


class Session:
    def __init__(self, instance):
        self.request = Request("G", "ordinary-A", instance)
        self.open = True

    def consume(self, witness, reply, local_fresh=True):
        pending = self.open
        self.open = False
        return (pending and local_fresh and reply == self.request
                and reply == witness.issued and witness.spent)


def races():
    # Dispatch, response replay, and coherent local disk restoration.
    # A restored host has fresh volatile identity. Live memory is never cloned.
    for first, interrupted, lost, delivery in product("AB", (0, 1), (0, 1), ("AB", "BA")):
        witness = Witness()
        sessions = {k: Session(k) for k in "AB"}
        response = witness.decide(sessions[first].request, interrupted)
        require(witness.decide(sessions[delivery[0]].request) is None, "double issuance")
        wins = []
        for k in delivery:
            if sessions[k].consume(witness, None if lost else response):
                wins.append(k)
            require(not sessions[k].consume(witness, response), "duplicate delivery")
        expected = [] if interrupted or lost else [first]
        require(wins == expected, "wrong receiver")
        restored = Session("C")
        require(not restored.consume(witness, response), "restored host accepted replay")
        require(witness.decide(restored.request) is None, "rollback revived grant")

    for changed in (dict(grant="other"), dict(tuple_id="diagnostic"), dict(instance="D")):
        session = Session("A")
        w = Witness()
        response = w.decide(session.request)
        require(not session.consume(w, replace(response, **changed)), "changed reply")
    session = Session("A")
    w = Witness()
    require(not session.consume(w, w.decide(session.request), False), "uncertain local state")
    # Counterexamples. These must succeed if the corresponding premise is removed.
    first = Session("A")
    w = Witness()
    response = w.decide(first.request)
    require(first.consume(w, response), "positive")
    require(Session("A").consume(w, response), "cloned volatile state not detected")
    require(Witness().decide(Session("C").request) is not None, "rolled-back witness")
    print("PASSED 16 delivery schedules, substitutions and uncertainty")
    print("Counterexamples reproduced: cloned session, restored witness")


def authority():
    # Static rights always propagate. Handles and active scope are separate.
    forbidden = {"spent", "lane-write", "record-write", "bookmark", "snapshot-write"}
    for shared, active, leaked, retained, writable in product((False, True), repeat=5):
        static = {"scratch"}
        if shared:
            static |= {"spent", "lane-write", "record-write"}
        fixture = static.copy()
        if active:
            fixture.add("record-write")  # model worst-case extension propagation
        if leaked:
            fixture.add("bookmark")
        verifier = static | {"snapshot-read"}
        if retained:
            verifier.add("lane-write")
        if writable:
            verifier.add("snapshot-write")
        unsafe = (fixture | verifier) & forbidden
        require(bool(unsafe) == any((shared, active, leaked, retained, writable)),
                "authority mismatch")
    print("PASSED 32 abstract inheritance and transfer combinations")


if __name__ == "__main__":
    races()
    authority()
