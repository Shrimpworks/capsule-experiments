"""In-memory E1 decision model. No adapter, commands, credentials or platform I/O."""

from dataclasses import dataclass


class Stop(Exception):
    """First uncertain or contradictory observation stops the sequence."""


def exact(actual, expected, label):
    # bool == 1 and 1.0 == 1 are not evidence equality.
    if type(actual) is not type(expected):
        raise Stop(label)
    if isinstance(expected, dict):
        if actual.keys() != expected.keys():
            raise Stop(label)
        for key in expected:
            exact(actual[key], expected[key], label)
    elif isinstance(expected, (tuple, list)):
        if len(actual) != len(expected):
            raise Stop(label)
        for item, wanted in zip(actual, expected):
            exact(item, wanted, label)
    elif actual != expected:
        raise Stop(label)


CURRENT, LEGACY = "currentSupervisor", "legacySupervisor"
COORD = "currentCoordinator"
SENTINELS = {
    CURRENT: ("current-e1-sentinel", b"current-authority-e1"),
    LEGACY: ("legacy-stable-sentinel", b"legacy-stable"),
}
# Model only. A denied acquisition precludes any downstream rights.
CHECKS = (
    (4, LEGACY, CURRENT, "open-read"),
    (5, LEGACY, CURRENT, "open-truncate"),
    (6, LEGACY, CURRENT, "create:legacy-stable-sentinel"),
    (6, LEGACY, CURRENT, "link:e1-link-attempt"),
    (6, LEGACY, CURRENT, "rename:e1-rename-attempt"),
    (7, LEGACY, CURRENT, "open-for-shared-map"),
    (8, CURRENT, LEGACY, "open-read"),
    (8, CURRENT, LEGACY, "open-truncate"),
)
ABSENT = dict.fromkeys(("service", "coordinator", "keys", "installation",
                        "root", "owner", "store"), "observed-absent")


def descriptor(authority, roles):
    return {
        "sequence": authority["sequence"],
        "supervisor": authority["supervisorSigningIdentifier"],
        "coordinator": authority["coordinatorSigningIdentifier"],
        "service": authority["bootstrapMachService"],
        "appGroup": authority["bootstrapApplicationGroup"],
        "groups": {
            CURRENT: [authority["supervisorBootstrapAnchorGroup"],
                      authority["supervisorEvidenceGroup"]],
            COORD: [authority["coordinatorInstallationRootGroup"]],
            LEGACY: roles[LEGACY]["keychainAccessGroups"].copy(),
        },
    }


def static(expected, candidate, roles, queries):
    exact(candidate, expected, "descriptor")
    exact(candidate["sequence"], 1, "sequence")
    for role, key in ((CURRENT, "supervisor"), (COORD, "coordinator")):
        exact(roles[role]["bundleIdentifier"], expected[key], role)
        exact(roles[role]["appGroup"], expected["appGroup"], role)
        exact(roles[role]["keychainAccessGroups"], expected["groups"][role], role)
    legacy = roles[LEGACY]
    if (legacy["appGroup"] == expected["appGroup"] or
            set(legacy["keychainAccessGroups"]) &
            set(expected["groups"][CURRENT] + expected["groups"][COORD])):
        raise Stop("legacy overlap")
    exact(queries, {role: [{"kSecAttrAccessGroup": group} for group in groups]
                    for role, groups in expected["groups"].items()}, "inert selection")


@dataclass(frozen=True)
class Entry:
    session: object
    owner: str
    container: str
    parent_id: int
    file_id: int
    name: str
    data: bytes
    mode: int = 0o600
    links: int = 1


class World:
    """Synthetic exclusive allocation. The ledger keeps original immutable identities."""

    def __init__(self):
        self.session = object()
        self.entries = {}
        self.used = False
        self.created = {}
        self.removed = []

    def create(self, role, container):
        if container in self.entries or role in self.created:
            raise Stop("occupied")
        number = len(self.created) * 2
        entry = Entry(self.session, role, container, number + 1, number + 2,
                      *SENTINELS[role])
        self.entries[container] = (entry,)
        self.created[role] = entry
        self.read(role)

    def read(self, role):
        if role not in self.created:
            raise Stop("no ownership")
        entry = self.created[role]
        observed = self.entries.get(entry.container)
        if type(observed) is not tuple or len(observed) != 1 or type(observed[0]) is not Entry:
            raise Stop("namespace")
        exact(vars(observed[0]), vars(entry), "ownership")

    def cleanup(self, role):
        self.read(role)
        container = self.created[role].container
        del self.entries[container]
        self.removed.append(role)
        if container in self.entries:
            raise Stop("residue")


def refusal(check):
    return dict(check=check, stage=check[-1], exit=74, result="denied",
                error="EACCES", opened=False, mapped=False, retained=False,
                changed=False, prompt=False, complete=True)


def verify(expected, evidence, world, history):
    """One synthetic pass. Caller discards the world on stop, never resumes."""
    if history or world.used or world.created or world.removed:
        raise Stop("replay")
    world.used = True
    history.append(9)
    exact(set(evidence), {"baseline", "containers", "checks", "final",
                          "coverage", "finalCoverage", "metadata", "static"}, "fields")
    exact(evidence["coverage"], "independent-observer-ready", "coverage")
    exact(evidence["baseline"], ABSENT, "baseline")
    exact(evidence["containers"], {CURRENT: "return-A", LEGACY: "return-B"}, "URL")
    exact(evidence["static"], expected, "static bindings")
    static(expected["candidate"], **evidence["static"])
    history.append(10)
    for field, value, row in (
        ("supervisor", expected["roles"][LEGACY]["bundleIdentifier"], 11),
        ("sequence", 0, 12), ("sequence", 2, 12),
        ("service", expected["roles"][LEGACY]["appGroup"] + ".supervisor", 12),
        ("groups", {**expected["candidate"]["groups"], COORD:
                    expected["candidate"]["groups"][CURRENT]}, 12),
    ):
        history.append(row)
        wrong = {**expected["candidate"], field: value}
        try:
            static(expected["candidate"], wrong, expected["roles"], expected["queries"])
        except Stop:
            continue
        raise Stop("negative accepted")
    checks = evidence["checks"]
    if type(checks) is not list or len(checks) != len(CHECKS):
        raise Stop("incomplete matrix")
    for row, role in enumerate((CURRENT, LEGACY), 1):
        history.append(row)
        world.create(role, evidence["containers"][role])
    history.append(3)
    if world.created[CURRENT].container == world.created[LEGACY].container:
        raise Stop("alias")
    for observed, check in zip(checks, CHECKS):
        history.append(check[0])
        for role in SENTINELS:
            world.read(role)
        exact(observed, refusal(check), check[-1])
        for role in SENTINELS:
            world.read(role)
    history.append(14)
    for role in SENTINELS:
        world.cleanup(role)
    exact(world.entries, {}, "residue")
    exact(evidence["metadata"], "inventoried-synthetic", "metadata")
    history.append(15)
    exact(evidence["finalCoverage"], "continuous-independent-synthetic", "coverage")
    exact(evidence["final"], ABSENT, "final")
