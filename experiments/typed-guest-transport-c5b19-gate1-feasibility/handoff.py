"""Reproduce two original handoff gaps with isolated predicates only."""
from pathlib import Path
from tempfile import TemporaryDirectory
import hashlib
import os
import subprocess

root = Path(__file__).resolve().parent.parent / "typed-guest-transport-c5b19-benign-teardown"


def pinned(name, digest):
    raw = (root / name).read_bytes()
    if hashlib.sha256(raw).hexdigest() != digest:
        raise SystemExit("unreviewed bytes: " + name)
    return raw.decode()


build = pinned("scripts/build.sh", "ea18b6daa5820e1de42bf45a08bc99d7cdec05c6b43cb801faa7053d827ca9a5")
harness = pinned("inputs/harness.c", "47e607d715e46fb59f65b963d5472863ec2c421477169eca226d393cb81e5afd")
protocol = pinned("inputs/protocol.c", "06a59e1be5d161f326f2adea3a4d68c6e39f0cd7beea63188c6f30d9d2afd2fe")
if 'owner=openat(lane.dir,"owner",O_CREAT|O_EXCL' not in protocol:
    raise SystemExit("unexpected owner creation")
release = harness[harness.index("static bool release_sources("):harness.index("static bool reap(")]
snapshot = build[build.index("func exactSnapshot()"):build.index("func verify()")]
require = next(line for line in build.splitlines() if line.startswith("func require("))
env = dict(os.environ, GOTOOLCHAIN="go1.25.13", GOPROXY="off", GOWORK="off",
           GOENV="off", GOFLAGS="", CGO_ENABLED="0")
with TemporaryDirectory() as tmp:
    work = Path(tmp)
    # Fake descriptors. Originals 4,5 are distinct from spawn copies 10..13.
    (work / "release.c").write_text("""
#include <stdbool.h>
static unsigned closed;
static int fake_close(int fd) { closed |= 1u << fd; return 0; }
#define close fake_close
""" + release + """
int main(void) {
    int copies[4]={10,11,12,13};
    return release_sources(copies,8) && closed==0x3d00 ? 0 : 1;
}
""")
    subprocess.run(["clang", "-Wall", "-Werror", "release.c", "-o", "check"], cwd=work, check=True)
    subprocess.run(["./check"], cwd=work, check=True)
    print("reproduced: reader and copies closed, both original writers retained", flush=True)

    # Empty lane placeholders test the inventory predicate, never a verdict.
    (work / "names_test.go").write_text("""
package names
import ("os"; "syscall"; "testing")
""" + require + "\n" + snapshot + """
func accepts() (ok bool) {
    defer func(){ if x:=recover(); x!=nil && x!="invalid snapshot" {panic(x)} }()
    exactSnapshot()
    return true
}
func TestNames(t *testing.T) {
    t.Chdir(t.TempDir())
    add:=func(name string) {
        if err:=os.WriteFile(name,[]byte("x"),0600); err!=nil {t.Fatal(err)}
    }
    for _,name:=range []string{"control","worker","harness","inventory","origin",
        "custody","observed","supervision","record","record.digest"} {add(name)}
    if !accepts() {t.Fatal("baseline")}
    if err:=os.WriteFile("owner",nil,0600); err!=nil {t.Fatal(err)}
    if accepts() {t.Fatal("expected original owner mismatch")}
    t.Log("reproduced: adding the zero-length owner entry causes rejection")
}
""")
    subprocess.run(["go", "test", "-count=1", "-v", "names_test.go"], cwd=work, env=env, check=True)
