"""Prospective corrections for the two isolated Gate 1 handoff predicates."""
from pathlib import Path
from tempfile import TemporaryDirectory
import hashlib
import os
import subprocess

src = Path(__file__).resolve().parent.parent / "typed-guest-transport-c5b19-benign-teardown"


def extract(path, digest, start, end):
    data = (src / path).read_bytes()
    if hashlib.sha256(data).hexdigest() != digest:
        raise SystemExit("source drift: " + path)
    text = data.decode()
    index = text.index(start)
    return text[index:text.index(end, index)]


release = extract("inputs/harness.c",
                  "47e607d715e46fb59f65b963d5472863ec2c421477169eca226d393cb81e5afd",
                  "static bool release_sources(", "static bool reap(")
release = release.replace("int reader)", "int reader,int control,int worker)").replace(
    "return ok;", """if (close(control)) ok=false;
    if (close(worker)) ok=false;
    return ok;""")

# Only fake handles. Preserve the harness's unconditional reap even when
# release fails. The two originals, four copies and reader are all distinct.
ctest = """
#include <stdbool.h>
#include <assert.h>
static unsigned seen, failed;
static int reaps;
static int fake_close(int fd) {
    assert(fd>=0 && fd<32);
    unsigned bit=1u<<fd;
    assert(!(seen & bit));
    seen|=bit;
    return (failed & bit) ? -1 : 0;
}
#define close fake_close
""" + release + """
static bool simulated_reap(bool result) { reaps++; return result; }
int main(void) {
    int copies[4]={10,11,12,13};
    unsigned bits[]={8,10,11,12,13,4,5};
    for (unsigned faults=0;faults<128;faults++) {
        failed=0;
        for (unsigned i=0;i<7;i++) if (faults&(1u<<i)) failed|=1u<<bits[i];
        for (int outcome=0;outcome<=1;outcome++) {
            seen=0;
            reaps=0;
            bool ok=release_sources(copies,8,4,5);
            ok=simulated_reap(outcome) && ok;
            assert(seen==0x3d30 && reaps==1);
            assert(ok==(outcome && !faults));
        }
    }
}
"""

snapshot = extract("scripts/build.sh",
                   "ea18b6daa5820e1de42bf45a08bc99d7cdec05c6b43cb801faa7053d827ca9a5",
                   "func exactSnapshot()", "func verify()")
snapshot = snapshot.replace("exactSnapshot()", "exactSnapshot(expectedOwner syscall.Stat_t)")
snapshot = snapshot.replace('{"control":true', '{"owner":true,"control":true')
snapshot = snapshot.replace("var st syscall.Stat_t", """
 var st syscall.Stat_t
 require(syscall.Lstat("owner",&st)==nil && st.Dev==expectedOwner.Dev &&
  st.Ino==expectedOwner.Ino && st.Mode&syscall.S_IFMT==syscall.S_IFREG &&
  st.Mode&07777==0600 && st.Uid==uint32(os.Geteuid()) && st.Nlink==1 && st.Size==0)
""")
gotest = """
package handoff
import ("os"; "syscall"; "testing")
func require(ok bool) { if !ok { panic("invalid snapshot") } }
""" + snapshot + """
func accepted(anchor syscall.Stat_t) (ok bool) {
    defer func(){ if x:=recover(); x!=nil && x!="invalid snapshot" {panic(x)} }()
    exactSnapshot(anchor)
    return true
}
func TestHandoff(t *testing.T) {
    t.Chdir(t.TempDir())
    must:=func(err error){if err!=nil {t.Fatal(err)}}
    for _,name:=range []string{"control","worker","harness","inventory","origin",
        "custody","observed","supervision","record","record.digest"} {
        must(os.WriteFile(name,[]byte("x"),0600))
    }
    must(os.WriteFile("owner",nil,0600))
    anchor,err:=os.Open("owner")
    must(err)
    defer anchor.Close()
    var original syscall.Stat_t
    must(syscall.Fstat(int(anchor.Fd()),&original))
    want:=func(label string,ok bool) {
        t.Helper()
        if accepted(original)!=ok {t.Fatal(label)}
    }
    want("intact",true)
    other:=original
    other.Dev++
    if accepted(other) {t.Fatal("different device")}
    must(os.Chmod("owner",0400))
    want("mode",false)
    must(os.Chmod("owner",0600))
    must(os.WriteFile("owner",[]byte("x"),0600))
    want("content",false)
    must(os.Truncate("owner",0))
    spare:=t.TempDir()+"/saved"
    must(os.Link("owner",spare))
    want("hardlink",false)
    must(os.Remove(spare))
    must(os.Rename("owner",spare))
    want("missing",false)
    must(os.Symlink(spare,"owner"))
    want("symlink",false)
    must(os.Remove("owner"))
    must(os.WriteFile("owner",nil,0600))
    want("new inode",false)
    must(os.Remove("owner"))
    must(os.Rename(spare,"owner"))
    want("restored",true)
    for _,s:=range []string{"candidate",".extra","oracle.asan"} {
        must(os.WriteFile(s,nil,0600))
        want(s,false)
        must(os.Remove(s))
    }
    want("intact again",true)
}
"""
env = dict(os.environ, GOTOOLCHAIN="go1.25.13", GOPROXY="off", GOWORK="off",
           GOENV="off", GOFLAGS="", CGO_ENABLED="0")
with TemporaryDirectory() as tmp:
    work = Path(tmp)
    (work / "transfer.c").write_text(ctest)
    (work / "snapshot_test.go").write_text(gotest)
    subprocess.run(["clang", "-std=c11", "-Wall", "-Wextra", "-Werror",
                    "transfer.c", "-o", "transfer"], cwd=work, check=True)
    subprocess.run(["./transfer"], cwd=work, check=True)
    print("PASSED 128 close masks x 2 synthetic reap outcomes", flush=True)
    subprocess.run(["go", "test", "-count=1", "-v", "snapshot_test.go"],
                   cwd=work, env=env, check=True)
