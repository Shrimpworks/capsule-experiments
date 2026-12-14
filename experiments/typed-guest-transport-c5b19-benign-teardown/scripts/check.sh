#!/bin/sh
set -eu
export GOTOOLCHAIN=go1.25.13 GOPROXY=off
export GOWORK=off GOENV=off GOFLAGS=
umask 077
build=$(scripts/build.sh)
out=$(mktemp -d /private/tmp/c519-check.XXXXXXXX)
echo "build=$build tests=$out"
for unit in fixture harness; do
  clang -std=c11 -Wall -Wextra -Werror -DC519_TEST "inputs/$unit.c" inputs/clock.c -o "$out/$unit-test"
  "$out/$unit-test"
done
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
python3 "$out/sim3.py" "$out/simulation" "$C519_TRACES"
go test -count=1 -overlay "$out/d3.json" -run '^TestD3Replay$' ./tests
python3 "$out/mut3.py" "$out"
sed -e 's/^var fixture=.*/var fixture=[32]byte{44}/' -e 's/^var supervisor=.*/var supervisor=[32]byte{55}/' "$build/fixed.go" >"$out/synthetic.go"
cp "$build/main.go" "$build/oracle.go" "$out/"
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o "$out/replay" "$out/main.go" "$out/synthetic.go" "$out/oracle.go"
python3 -I - "$out" <<'PY'
import subprocess,sys,pathlib
out=pathlib.Path(sys.argv[1])
root=out/'attempt'
root.mkdir()
def replay(case,state,ok):
 p=subprocess.run([out/'replay',case,state],cwd=out,timeout=12,capture_output=True)
 assert p.returncode==(0 if ok else 1),(case,p.stdout,p.stderr)
for case in ['normal','cancel']:
 raw=(out/'traces'/(case+'-0-0-0-0-2')).read_bytes()
 blocks=[]
 for i in range(17):
  n=int.from_bytes(raw[:4],'big')
  blocks.append(raw[4:4+n])
  raw=raw[4+n:]
 assert not raw
 for j,(name,size) in enumerate([('control',32768),('worker',1024)]):
  requests=blocks[5+j::4]
  replies=blocks[8-j::4]
  cancel=blocks[3] if not j else b''
  trailer=(len(blocks[j])//256).to_bytes(4,'big')+bytes([sum(map(bool,requests)),sum(map(bool,replies)),bool(cancel),0])
  (root/name).write_bytes(blocks[j].ljust(size*256,b'\0')+b''.join(q.ljust(397,b'\0') for q in requests)+b''.join(r.ljust(98,b'\0') for r in replies)+cancel.ljust(57,b'\0')+trailer)
 (root/'harness').write_bytes(blocks[2])
 (root/'record').write_bytes(blocks[4])
 observed=case.encode().ljust(16,b'\0')+bytes([44])+bytes(31)+bytes([55])+bytes(31)+bytes([1])
 (root/'observed').write_bytes(observed)
 replay(case,'reaped',True)
 for edge in ('0-E-1600','0-F-1600'):
  (root/'observed').write_bytes(edge.encode().ljust(16,b'\0')+observed[16:])
  replay(edge,'reaped',False)
 (root/'observed').write_bytes(observed)
 replay(case,'manual',False)
 replay('cancel' if case=='normal' else 'normal','reaped',False)
 for name in ['control','worker','harness','record','observed']:
  f=root/name
  b=f.read_bytes()
  f.write_bytes(bytes([b[0]^1])+b[1:])
  replay(case,'reaped',False)
  f.write_bytes(b[:-1])
  replay(case,'reaped',False)
  f.write_bytes(b)
print("PASSED packaged synthetic oracle and damaged snapshots")
PY
