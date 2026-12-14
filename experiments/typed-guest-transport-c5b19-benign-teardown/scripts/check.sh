#!/bin/sh
set -eu
export GOTOOLCHAIN=go1.25.13 GOPROXY=off
export GOWORK=off GOENV=off GOFLAGS=
umask 077
mode=combined
if [ "$#" -ne 0 ]; then
  [ "$#" -eq 1 ] && [ "$1" = --ordinary ] || exit 64
  mode=ordinary
fi
build=$(scripts/build.sh "$@")
python3 -I - "$build" "$mode" <<'PY'
from pathlib import Path
import json,hashlib,sys
b=Path(sys.argv[1])
d=json.loads(Path('inputs/ORIGINS.json').read_text())
ordinary=sys.argv[2]=='ordinary'
pins=d['gate4b_clock']['ordinary' if ordinary else 'combined']
expected=set(pins) | {'SOURCES','bridge-deps','oracle-deps','generated.raw','work.log','SHA256SUMS'}
expected.add('oracle.work')
if not ordinary: expected.add('oracle.asan.work')
def matches(names):
 return names==expected
if not matches({p.name for p in b.iterdir() if p.is_file() and not p.is_symlink()}) or any(p.is_symlink() or not p.is_file() for p in b.iterdir()):
 raise SystemExit('unexpected build inventory')
if matches(expected-{'oracle'}) or matches(expected|{'.extra'}) or (ordinary and matches(expected|{'fixture.asan'})):
 raise SystemExit('inventory negative control failed')
for root,inventory in [(b,pins),(Path.cwd(),d['gate4b_clock']['sources_excluding_self_and_plan'])]:
 for name,h in inventory.items():
  if hashlib.sha256((root/name).read_bytes()).hexdigest()!=h: raise SystemExit('inventory mismatch '+name)

PY
out=$(mktemp -d /private/tmp/c519-check.XXXXXXXX)
echo "build=$build tests=$out"
for unit in fixture harness; do
  clang -std=c11 -Wall -Wextra -Werror -DC519_TEST "inputs/$unit.c" inputs/clock.c -o "$out/$unit-test"
  if [ "$unit" = harness ]; then
    mkdir "$out/names"
    (cd "$out/names"; touch fixture supervisor harness oracle gate4.approval; "$out/$unit-test")
  else
    "$out/$unit-test"
  fi
done
# Resolve branch targets through the actual arm64 stubs. This bounds only
# direct call sites in our pinned ordinary bytes, never shared-cache behavior.
python3 -I - "$build" <<'PY'
import pathlib,re,subprocess,sys
b=pathlib.Path(sys.argv[1])
runtime={'_execve':['_syscall.libc_execve_trampoline.abi0'],
         '_kill':['_runtime.raiseproc_trampoline.abi0'],
         '_sigaction':['_runtime.sigaction_trampoline.abi0']}
expected={
 'harness':{'_waitpid':['_reap'],'_kill':['_reap'],'_sigaction':['_exclusive'],
            '_posix_spawn':['_main','_replace_with_verifier']},
 'supervisor':{**runtime,'_waitpid':['_probe'],'_posix_spawn':['_create_child'],
               '_kill':['_cleanup',*runtime['_kill']],
               '_sigaction':['_c519_supervise',*runtime['_sigaction'],'_waiter_premise']},
 'oracle':runtime,'fixture':{'_sigaction':['_enter']}}
for image,want in expected.items():
 rows=(b/(image+'.indirect')).read_text().splitlines()
 if not rows[1].startswith('Indirect symbols for (__TEXT,__stubs) '): raise SystemExit(image)
 stubs={}
 for row in rows[3:3+int(rows[1].split()[-2])]:
  address,_,name=row.split()
  if name in {'_waitpid','_wait4','_wait','_waitid','_posix_spawn','_execve','_kill','_sigaction','_fork','_vfork'}:
   stubs[int(address,16)]=name
 got={name:[] for name in stubs.values()}
 symbol=None
 for line in subprocess.check_output(['otool','-tvV',str(b/image)],text=True).splitlines():
  if line.endswith(':'): symbol=line[:-1]
  m=re.match(r'^[0-9a-f]+\s+(?:bl|b)\s+(0x[0-9a-f]+)',line)
  if m and int(m[1],16) in stubs: got[stubs[int(m[1],16)]].append(symbol)
 if {k:sorted(v) for k,v in got.items()}!=want: raise SystemExit(str((image,got)))
print("PASSED ordinary direct custody call sites")
PY
# Exercise just the directory predicates with empty placeholders.
python3 -I - "$out/names.c" <<'PY'
from pathlib import Path
import sys
s=Path("inputs/harness.c").read_text()
Path(sys.argv[1]).write_text("""#include <dirent.h>
#include <errno.h>
#include <stdbool.h>
#include <string.h>
"""+s[s.index("static bool exact_names("):s.index("#ifndef C519_SUPERVISOR\ntypedef struct { pid_t created;")]+"""
int main(void) {
 return deployment_names("attempt") && initial_files() ? 0 : 1;
}
""")
PY
clang -std=c11 -Wall -Wextra -Werror "$out/names.c" -o "$out/name-test"
(
 cd "$out/names"
 mkdir "$out/unused"
 mv fixture.asan "$out/unused/"
 touch attempt/control attempt/worker attempt/harness attempt/inventory
 "$out/name-test"
 touch attempt/.extra
 if "$out/name-test"; then exit 1; else test $? = 1; fi
 mv attempt/.extra attempt/inventory "$out/unused/"
 if "$out/name-test"; then exit 1; else test $? = 1; fi
)
sh -n scripts/run.sh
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
python3 -I - "$out" <<'PY'
import pathlib,re,subprocess,sys
vector=bytes.fromhex(re.search(r'"(43353139[0-9a-f]+)"',pathlib.Path("source/store/store_test.go").read_text())[1])
for fault in ("changedCHLD","autoReap","competingWaiter","changedAfterProbe","changedAtReap"):
 subprocess.run([pathlib.Path(sys.argv[1])/"simulation",fault,"0","0","0","0"],input=vector[8:248],check=True,timeout=10)
print("PASSED custody refusals")
PY
python3 "$out/sim3.py" "$out/simulation" "$C519_TRACES"
go test -count=1 -overlay "$out/d3.json" -run '^TestD3Replay$' ./tests
python3 "$out/mut3.py" "$out"
sed -e 's/^var fixture=.*/var fixture=[32]byte{44}/' -e 's/^var supervisor=.*/var supervisor=[32]byte{55}/' "$build/fixed.go" >"$out/synthetic.go"
cp "$build/oracle.go" "$out/"
sed 's/^const synthetic = false$/const synthetic = true/' "$build/main.go" >"$out/main.go"
cat >"$out/budget_test.go" <<'GO'
package main
import "testing"

func TestBudget(t *testing.T) {
 for _,tc:=range []struct{
  name string
  n,d uint32
  ticks []uint64
  want bool
 }{
  {"before",125,3,[]uint64{1,216000000},true},
  {"equal samples",1,1,[]uint64{1,1,1},true},
  {"at",125,3,[]uint64{1,216000001},false},
  {"resume after sleep",125,3,[]uint64{1,2,300000000},false},
  {"regression",1,1,[]uint64{1,3,2},false},
  {"zero",1,1,[]uint64{0},false},
  {"bad numerator",0,1,[]uint64{1},false},
  {"bad denominator",1,0,[]uint64{1},false},
  {"wide",^uint32(0),1,[]uint64{1,^uint64(0)},false},
 } {
  b:=newBudget(tc.n,tc.d)
  for _,tick:=range tc.ticks { b.sample(tick) }
  if b.valid!=tc.want {t.Fatal(tc.name)}
  if !tc.want && b.sample(4) {t.Fatal("revived",tc.name)}
 }
}
GO
CGO_ENABLED=1 go test -count=1 "$out/main.go" "$out/synthetic.go" "$out/oracle.go" "$out/budget_test.go"
CGO_ENABLED=1 go build -trimpath -buildvcs=false -o "$out/replay" "$out/main.go" "$out/synthetic.go" "$out/oracle.go"
# Keep the accepted D3 traces untouched. Change only the fake cancel
# arrival in a private simulation to match the harness delivery schedule.
sed 's/if (scenario("startTie")) sim.cancel_at=sim.now;/if (scenario("cancel")) sim.cancel_at=12000001;/' inputs/supervisor.c >"$out/delayed.c"
clang -std=c11 -Wall -Wextra -Werror -DC519_SIM -DC519_AUDIT_TEST -Iinputs "$out/delayed.c" inputs/clock.c "$out/d2.a" -framework CoreFoundation -framework Security -o "$out/delayed"
python3 -I - "$out" "$build" "$mode" <<'PY'
import re
import subprocess,sys,pathlib
out=pathlib.Path(sys.argv[1])
root=out/'snapshot'
root.mkdir()
import os
anchor=os.open(root,os.O_RDONLY|os.O_DIRECTORY)
wrong=os.open(out,os.O_RDONLY|os.O_DIRECTORY)
def replay(case,state,ok,selected=anchor):
 p=subprocess.run([out/'replay',case,state],stdin=selected,cwd=out,timeout=12,capture_output=True)
 assert p.returncode==(0 if ok else 1),(case,p.stdout,p.stderr)
classified=positive=0
for path in sorted((out/'traces').iterdir()):
 name,k,s,ms,blocked,want=path.name.split('-')
 if name=='tie': case=k+'-'+chr(64+int(s))+'-'+ms
 elif name[0] in 'EF' and name[1:].isdigit(): case='0-'+name[0]+'-'+name[1:]
 elif name in ('normal','cancel','refusal','pending','esrch','lost'): case=name if name=='cancel' else 'normal'
 else: continue
 raw=path.read_bytes()
 if name in ('normal','cancel'):
  vector=bytes.fromhex(re.search(r'"(43353139[0-9a-f]+)"',pathlib.Path("source/store/store_test.go").read_text())[1])
  raw=subprocess.run([out/'delayed',name,'0','0','0','0'],input=vector[8:248],capture_output=True,timeout=10,check=True).stdout
 blocks=[]
 for i in range(17):
  n=int.from_bytes(raw[:4],'big')
  blocks.append(raw[4:4+n])
  raw=raw[4+n:]
 observations=bytes([15,1,1,1])+bytes(24)
 if name in ('normal','cancel'):
  assert len(raw)==32 and int.from_bytes(raw[:4],'big')==28
  observations=raw[4:]
  raw=b''
 assert not raw
 for j,(lane,size) in enumerate([('control',32768),('worker',1024)]):
  requests=blocks[5+j::4]
  replies=blocks[8-j::4]
  cancel=blocks[3] if not j else b''
  trailer=(len(blocks[j])//256).to_bytes(4,'big')+bytes([sum(map(bool,requests)),sum(map(bool,replies)),bool(cancel),0])
  (root/lane).write_bytes(blocks[j].ljust(size*256,b'\0')+b''.join(q.ljust(397,b'\0') for q in requests)+b''.join(r.ljust(98,b'\0') for r in replies)+cancel.ljust(57,b'\0')+trailer)
 # Replace D3's synthetic pre-run harness timestamp with post-reap time.
 last=max(int.from_bytes(l[i+16:i+24],'big') for l in blocks[:2] for i in range(0,len(l),256))+1
 last=max(last,int.from_bytes(observations[20:28],'big')+1)
 blocks[2]=blocks[2][:16]+last.to_bytes(8,'big')+blocks[2][24:]
 (root/'harness').write_bytes(blocks[2])
 if blocks[4]: (root/'record').write_bytes(blocks[4])
 elif (root/'record').exists(): (root/'record').unlink()
 def be(x,n):return x.to_bytes(n,'big')
 last=int.from_bytes(blocks[2][16:24],'big')
 custody=be(41,4)+be(1,8)+be(last,8)+be(41,4)+bytes(24)
 custody+=(be(12000001,8)+be(57,4) if case=='cancel' else bytes(12))+bytes(4)
 st=root.stat()
 origin=be(st.st_dev&0xffffffff,8)+be(st.st_ino,8)+be(1,8)
 proof=be(41,4)+origin[:16]+observations
 (root/'inventory').write_bytes(b'synthetic')
 (root/'origin').write_bytes(origin)
 (root/'supervision').write_bytes(proof)
 (root/'custody').write_bytes(custody)
 observed=case.encode().ljust(16,b'\0')+bytes([44])+bytes(31)+bytes([55])+bytes(31)+bytes([1])
 (root/'observed').write_bytes(observed)
 probe=subprocess.run([out/'replay',case,'classify'],stdin=anchor,cwd=out,timeout=12,capture_output=True)
 assert probe.returncode==1 and ('classification='+want+' ').encode() in probe.stdout,(name,case,want,probe.stdout,probe.stderr)
 classified+=1
 if name not in ('normal','cancel'):
  replay(case,'manual',False)
  continue
 positive+=1
 import hashlib
 (root/'record.digest').write_bytes(hashlib.sha256(blocks[4]).digest())
 replay(case,'reaped',True)
 # Reject impossible causal order without ordering unrelated lane events.
 worker=(root/'worker').read_bytes()
 bad=bytearray(worker)
 for i in range(0,len(blocks[1]),256): bad[i+16:i+24]=be(1,8)
 (root/'worker').write_bytes(bad)
 replay(case,'reaped',False)
 (root/'worker').write_bytes(worker)
 for extra in ('fixture.asan','.extra','candidate'):
  (root/extra).touch()
  replay(case,'reaped',False)
  (root/extra).unlink()
 # A single attempt cannot use its Supervisor PID for its own child.
 child=next(blocks[0][i+160:i+164] for i in range(0,len(blocks[0]),256) if blocks[0][i+7]==10)
 assert child==be(42,4)
 (root/'custody').write_bytes(child+custody[4:20]+child+custody[24:])
 (root/'supervision').write_bytes(child+proof[4:])
 replay(case,'reaped',False)
 (root/'custody').write_bytes(custody)
 (root/'supervision').write_bytes(proof)
 # An in-range shutdown that precedes absence must still be rejected.
 (root/'supervision').write_bytes(proof[:32]+proof[24:32]+proof[40:])
 replay(case,'reaped',False)
 (root/'supervision').write_bytes(proof)
 replay(case,'reaped',False,wrong)
 for offset in (0,4,12,20,21,22,23,24,32,40):
  bad=bytearray(proof)
  bad[offset]^=0x80
  (root/'supervision').write_bytes(bad)
  replay(case,'reaped',False)
 (root/'supervision').write_bytes(proof)
 (root/'custody').write_bytes(be(43,4)+custody[4:20]+be(43,4)+custody[24:])
 replay(case,'reaped',False)
 (root/'custody').write_bytes(custody)
 (root/'custody').write_bytes(custody[:32]+be(99,8)+custody[40:])
 replay(case,'reaped',False)
 (root/'custody').write_bytes(custody)
 for edge in ('0-E-1600','0-F-1600'):
  (root/'observed').write_bytes(edge.encode().ljust(16,b'\0')+observed[16:])
  replay(edge,'reaped',False)
 (root/'observed').write_bytes(observed)
 replay(case,'manual',False)
 replay('cancel' if case=='normal' else 'normal','reaped',False)
 for name in ['control','worker','harness','record','observed','custody','origin','supervision','record.digest']:
  f=root/name
  b=f.read_bytes()
  f.write_bytes(bytes([b[0]^1])+b[1:])
  replay(case,'reaped',False)
  f.write_bytes(b[:-1])
  replay(case,'reaped',False)
  f.write_bytes(b)
os.close(anchor)
os.close(wrong)
assert positive==2 and classified==46,(positive,classified)
for suffix in (('',) if sys.argv[3]=='ordinary' else ('','.asan')):
 expected=(pathlib.Path(sys.argv[2])/('fixed'+suffix+'.go')).read_text()
 import hashlib
 for name in ['fixture','supervisor']:
  digest=hashlib.sha256((pathlib.Path(sys.argv[2])/(name+suffix)).read_bytes()).digest()
  assert 'var '+name+'=[32]byte{'+','.join(map(str,digest))+'}' in expected
print("PASSED 46 packaged classifications, custody and damaged snapshots")
PY
