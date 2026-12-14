"""Run with python3 -B test_model.py, against repository files only."""

from copy import deepcopy
from dataclasses import replace
from hashlib import sha256
import json
from pathlib import Path
import unittest

from model import (ABSENT, CHECKS, COORD, CURRENT, LEGACY, Stop, World,
                   descriptor, refusal, verify)


def pinned(suffix, path, digest):
    prefix = "macos-installation-i2b3-supervisor-authority-epoch-"
    raw = (Path(__file__).parent.parent / (prefix + suffix) / path).read_bytes()
    if sha256(raw).hexdigest() != digest:
        raise ValueError(path)
    return json.loads(raw)


packet = pinned("e0", "fixtures/e0-packet.json",
                "76cb1f5fff4bb91509022da08edb039a1b2e81799a61859ab78587f46cfb4de3")
receipt = pinned("e1-signed-profile-preflight", "evidence/result.json",
                 "09203acf3ab8a6181e0688bb218bc1baa535465c8cc45b0ae561b3d8f6b09360")
roles = {role: {k: receipt["signedReadback"][role][k] for k in
                ("appGroup", "bundleIdentifier", "keychainAccessGroups")}
         for role in (CURRENT, LEGACY, COORD)}
expected = dict(candidate=descriptor(packet["authority"], roles), roles=roles,
                queries={r: [{"kSecAttrAccessGroup": g} for g in v["keychainAccessGroups"]]
                         for r, v in roles.items()})


def fixture():
    return dict(baseline=ABSENT.copy(), final=ABSENT.copy(),
                coverage="independent-observer-ready",
                finalCoverage="continuous-independent-synthetic", metadata="inventoried-synthetic",
                static=deepcopy(expected), containers={CURRENT: "return-A", LEGACY: "return-B"},
                checks=[refusal(check) for check in CHECKS])


class Tests(unittest.TestCase):
    def test_positive_and_replay(self):
        w, h = World(), []
        verify(expected, fixture(), w, h)
        self.assertEqual(list(dict.fromkeys(h)), [9,10,11,12,1,2,3,4,5,6,7,8,14,15])
        self.assertEqual(w.removed, [CURRENT, LEGACY])
        self.assertFalse(w.entries)
        with self.assertRaises(Stop):
            verify(expected, fixture(), w, [])

    def test_inert_only(self):
        self.assertEqual(len(receipt["signedReadback"][CURRENT]["entitlementsSha256"]), 62)
        self.assertEqual(roles[LEGACY]["bundleIdentifier"], packet["legacy"]["supervisorSigningIdentifier"])
        for role in roles:
            for key in ("queries", "roles"):
                f, w = fixture(), World()
                f["static"][key][role] = None
                with self.assertRaises(Stop):
                    verify(expected, f, w, [])
                self.assertFalse(w.created)

    def test_wrong_group(self):
        for role, wrong in ((CURRENT, LEGACY), (LEGACY, COORD), (COORD, CURRENT)):
            f, w = fixture(), World()
            f["static"]["queries"][role][0]["kSecAttrAccessGroup"] = roles[wrong]["keychainAccessGroups"][0]
            with self.assertRaises(Stop):
                verify(expected, f, w, [])
            self.assertFalse(w.created)

    def test_session_substitution(self):
        for role in (CURRENT, LEGACY):
            first, second = World(), World()
            first.create(role, "A")
            second.create(role, "A")
            first.entries["A"] = second.entries["A"]
            with self.assertRaises(Stop):
                first.cleanup(role)
            self.assertIs(first.entries["A"], second.entries["A"])
            self.assertFalse(first.removed)

    def test_no_adoption_or_alias(self):
        for existing in ((), ("already present",)):
            w = World()
            w.entries["return-A"] = existing
            with self.assertRaises(Stop):
                verify(expected, fixture(), w, [])
            self.assertIs(w.entries["return-A"], existing)
            self.assertFalse(w.created)
        f = fixture()
        f["containers"][LEGACY] = "return-A"
        with self.assertRaises(Stop):
            verify(expected, f, World(), [])

    def test_cleanup_refuses_uncertain_ownership(self):
        for field, value in dict(session="old", owner=LEGACY, container="other", parent_id=9,
                                file_id=9, name="other", data=b"other", links=2, mode=0).items():
            w = World()
            w.create(CURRENT, "A")
            changed = replace(w.created[CURRENT], **{field: value})
            for entries in ((changed,), (), (w.created[CURRENT], changed)):
                w.entries["A"] = entries
                with self.assertRaises(Stop):
                    w.cleanup(CURRENT)
                self.assertIs(w.entries["A"], entries)
                self.assertFalse(w.removed)

    def test_first_failure_stops(self):
        for index, check in enumerate(CHECKS):
            for key, value in dict(error="ENOENT", exit=0, result="timeout", stage="later",
                                   prompt=True, retained=True, mapped=True, opened=True,
                                   complete=False, changed=True, extra=0, check=None).items():
                with self.subTest(index=index, key=key):
                    f, w, h = fixture(), World(), []
                    f["checks"][index][key] = value
                    with self.assertRaisesRegex(Stop, check[-1]):
                        verify(expected, f, w, h)
                    self.assertEqual(h[-1], check[0])
                    self.assertFalse(w.removed)

    def test_matrix(self):
        for n in (0, 1, 2):
            f = fixture()
            if n == 0:
                f["checks"].reverse()
            elif n == 1:
                f["checks"].pop()
            else:
                f["checks"][1] = f["checks"][0]
            with self.assertRaises(Stop):
                verify(expected, f, World(), [])

    def test_absence(self):
        for when in ("baseline", "final"):
            for item in ABSENT:
                for state in ("present", "unknown", None):
                    f, w = fixture(), World()
                    f[when][item] = state
                    with self.assertRaisesRegex(Stop, when):
                        verify(expected, f, w, [])
                    self.assertEqual(bool(w.created), when == "final")
        for key in ("coverage", "finalCoverage", "metadata"):
            f, w = fixture(), World()
            f[key] = "gap"
            with self.assertRaises(Stop):
                verify(expected, f, w, [])
            self.assertEqual(bool(w.created), key != "coverage")


if __name__ == "__main__":
    unittest.main(verbosity=2)
