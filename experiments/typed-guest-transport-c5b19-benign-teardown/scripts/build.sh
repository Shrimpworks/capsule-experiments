#!/bin/sh
set -eu
umask 077
export ZERO_AR_DATE=1 GOTOOLCHAIN=go1.25.13 GOPROXY=off GOWORK=off GOENV=off GOFLAGS=
mode=combined
if [ "$#" -ne 0 ]; then
  [ "$#" -eq 1 ] && [ "$1" = --ordinary ] || exit 64
  mode=ordinary
fi
[ "$(sw_vers -productVersion)" = 26.6.2 ]
[ "$(sw_vers -buildVersion)" = 25G83 ]
[ "$(uname -m)" = arm64 ]
[ "$(xcodebuild -version)" = "Xcode 26.6
Build version 17F113" ]
[ "$(xcrun --sdk macosx --show-sdk-version)" = 26.5 ]
clang --version | grep '^Apple clang version 21\.0\.0 ' >/dev/null
[ "$(go version)" = "go version go1.25.13 darwin/arm64" ]
[ "$(go list -m all)" = capsule.experiments/c5b19 ]
out=$(mktemp -d /private/tmp/c519-build.XXXXXXXX)
{ sw_vers; uname -m; xcodebuild -version; xcrun --sdk macosx --show-sdk-version; clang --version; go version; go list -m all; } >"$out/profile"
python3 -I - "$out" <<'PY'
from pathlib import Path
import re,sys
out=Path(sys.argv[1])
raw=bytes.fromhex(re.search(r'"(43353139[0-9a-f]+)"',Path("source/store/store_test.go").read_text())[1])
assert len(raw)==397
def array(data): return '{'+','.join(map(str,data))+'}'
(out/'bindings.h').write_text('static const Bindings fixed={'+array(raw[8:248])+'};\n')
(out/'fixed.go').write_text('package main\nvar fixed=[240]byte'+array(raw[8:248])+'\n')
PY
go list -deps -json -tags c519archive ./source/bridge >"$out/bridge-deps"
# Preserve the exact generated cgo units from the build under review.
# Force regeneration rather than depending on cache-hit artifacts.
go build -a -work -ldflags=-buildid= -trimpath -buildvcs=false -tags c519archive -buildmode=c-archive -o "$out/d2.a" ./source/bridge 2>"$out/work.log" || { cat "$out/work.log" >&2; exit 1; }
if [ "$mode" = combined ]; then
  rt=/Applications/Xcode.app/Contents/Developer/Toolchains/XcodeDefault.xctoolchain/usr/lib/clang/21/lib/darwin
  [ "$(clang -print-resource-dir)/lib/darwin" = "$rt" ]
  lib="$rt/libclang_rt.asan_osx_dynamic.dylib"
  [ ! -L "$lib" ] && [ -f "$lib" ] || exit 1
  echo "fe1e17021123184ac0380808606a7cce00ad657158d2d4f62916970df1e8eaef  $lib" | shasum -a 256 -c - >&2
  shasum -a 256 "$lib" "$rt/libclang_rt.osx.a" >"$out/sanitizer-runtime"
  nm -u "$lib" >"$out/sanitizer-imports"
fi
compile() { clang -std=c11 -Wall -Wextra -Werror -I"$out" "$@"; }
native() {
  suffix=$1
  shift
  compile "$@" inputs/fixture.c -o "$out/fixture$suffix"
  compile "$@" inputs/harness.c inputs/clock.c -o "$out/harness$suffix"
  compile "$@" -Wl,-S -DC519_SUPERVISOR inputs/harness.c inputs/clock.c inputs/protocol.c "$out/d2.a" -framework CoreFoundation -framework Security -o "$out/supervisor$suffix"
}
native ''
if [ "$mode" = combined ]; then
  # Link the same runtime explicitly without clang's sibling search path.
  native .asan -DC519_INSTRUMENTED -fsanitize=address,undefined -fno-omit-frame-pointer -fno-sanitize-link-runtime "-Wl,-rpath,$rt" "$lib"
  for image in fixture supervisor harness; do
    paths=$(otool -l "$out/$image.asan" | awk '/cmd LC_RPATH/{getline;getline;print $2}')
    [ "$paths" = "$rt" ]
    nm -g "$out/$image.asan" | grep -E ' T ___asan_default_options$' >/dev/null
    nm -g "$out/$image.asan" | grep -E ' T ___ubsan_default_options$' >/dev/null
    otool -L "$out/$image.asan" | grep -F '@rpath/libclang_rt.asan_osx_dynamic.dylib ' >/dev/null
  done
fi
sed 's/^package oracle$/package main/' tests/oracle.go >"$out/oracle.go"
cat >"$out/main.go" <<'GO'
package main
import (
 "bytes"
 "encoding/binary"
 "crypto/sha256"
 "fmt"
 "io"
 "math/bits"
 "os"
 "syscall"
 "time"
)
func require(ok bool) { if !ok { panic("invalid snapshot") } }
func read(name string,n int) []byte {
 fd,err:=syscall.Open(name,syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK,0)
 if name=="record" && err==syscall.ENOENT {return nil}
 require(err==nil)
 f:=os.NewFile(uintptr(fd),name)
 defer f.Close()
 s,err:=f.Stat()
 require(err==nil && s.Mode().IsRegular() && s.Size()==int64(n))
 st:=s.Sys().(*syscall.Stat_t)
 require(st.Nlink==1 && st.Uid==uint32(os.Geteuid()) && st.Mode&07777==0600)
 b,err:=io.ReadAll(io.LimitReader(f,int64(n+1)))
 require(err==nil && len(b)==n)
 return b
}
func lane(name string,cap int,worker bool,a *attemptCapture) []byte {
 off:=cap*256
 data:=read(name,off+3*397+3*98+57+8)
 tail:=data[len(data)-8:]
 count:=int(binary.BigEndian.Uint32(tail))
 require(count<=cap && tail[4]<=3 && tail[5]<=3 && tail[6]<=1 && tail[7]==0)
 require(bytes.Equal(data[count*256:off],make([]byte,off-count*256)))
 for i:=0;i<3;i++ {
  q:=data[off+i*397:off+(i+1)*397]
  r:=data[off+1191+i*98:off+1191+(i+1)*98]
  if i>=int(tail[4]) {require(bytes.Equal(q,make([]byte,397)));q=nil}
  if i>=int(tail[5]) {require(bytes.Equal(r,make([]byte,98)));r=nil}
  if q==nil && r==nil {continue}
  for len(a.Frames)<=i {a.Frames=append(a.Frames,attemptFrames{})}
  f:=&a.Frames[i]
  if worker {f.WorkerReceived=q;f.WorkerSent=r} else {f.Request=q;f.Received=r}
 }
 cancel:=data[off+1485:off+1542]
 if tail[6]==1 {require(!worker);a.Cancel=cancel} else {require(bytes.Equal(cancel,make([]byte,57)))}
 return data[:count*256]
}
func stall(raw []byte,edge byte,ms uint64,n,d uint32) bool {
 var start,end uint64
 for len(raw)>=256 {
  kind:=binary.BigEndian.Uint16(raw[6:])
  tick:=binary.BigEndian.Uint64(raw[16:])
  if edge=='E' && kind==8 && binary.BigEndian.Uint64(raw[88:])==2 || edge=='F' && kind==13 {start=tick}
  if start!=0 && (edge=='E' && kind==2 || edge=='F' && kind==14) {end=tick;break}
  raw=raw[256:]
 }
 if start==0 || end<start || n==0 || d==0 {return false}
 hi,lo:=bits.Mul64(end-start,uint64(n))
 x,y:=bits.Mul64(ms*1000000,uint64(d))
 return hi>x || hi==x && lo>=y
}
// Only the offline replay build substitutes simulated custody assumptions.
// Linked waiter exclusion remains unapproved for both native configurations.
const synthetic = false
const linkedWaiterReviewed = false
func exactSnapshot() {
 expected:=map[string]bool{"control":true,"worker":true,"harness":true,"inventory":true,"origin":true,
  "custody":true,"observed":true,"supervision":true,"record":true,"record.digest":true}
 dir,err:=os.Open(".")
 require(err==nil)
 names,err:=dir.Readdirnames(len(expected)+1)
 require(err==nil && dir.Close()==nil && len(names)==len(expected))
 for _,name:=range names { require(expected[name]);delete(expected,name) }
 var st syscall.Stat_t
 require(syscall.Lstat("inventory",&st)==nil && st.Mode&syscall.S_IFMT==syscall.S_IFREG &&
  st.Mode&07777==0600 && st.Uid==uint32(os.Geteuid()) && st.Nlink==1 && st.Size>0 && st.Size<=2048)
}
func verify() bool {
 require(len(os.Args)==3)
 id:=os.Args[1]
 c:=attemptContext{Fixture:fixture,Supervisor:supervisor}
 require(binary.Read(bytes.NewReader(fixed[:]),binary.BigEndian,&c.Bindings)==nil)
 var edge byte
 var delay uint64
 if id!="normal" && id!="cancel" {
  var k,s byte
  var ms uint64
  n,err:=fmt.Sscanf(id,"%d-%c-%d",&k,&s,&ms)
  require(n==3 && err==nil && id==fmt.Sprintf("%d-%c-%d",k,s,ms))
  if s=='E'||s=='F' {edge=s;delay=ms;require(k==0 && (ms==0||ms==800||ms==1200||ms==1600))} else {
    require(s>='A' && s<='D' && k!=0)
    c.Fault=storeFault{k,s-'A'+1,ms}
  }
 }
 location:="attempt"
 if os.Args[2]=="reaped" || synthetic {location="snapshot"}
 fd,err:=syscall.Open(location,syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW,0)
 require(err==nil)
 defer syscall.Close(fd)
 var directory,anchor syscall.Stat_t
 require(syscall.Fstat(0,&anchor)==nil)
 require(syscall.Fstat(fd,&directory)==nil && directory.Mode&07777==0700 && directory.Uid==uint32(os.Geteuid()))
 require(directory.Dev==anchor.Dev && directory.Ino==anchor.Ino && syscall.Fchdir(0)==nil)
 if os.Args[2]=="reaped" {exactSnapshot()}
 origin:=read("origin",24)
 u32:=binary.BigEndian.Uint32
 u64:=binary.BigEndian.Uint64
 require(u64(origin)==uint64(uint32(directory.Dev)) && u64(origin[8:])==directory.Ino)
 proof:=read("supervision",48)
 require(bytes.Equal(proof[4:20],origin[:16]))
 c.DefaultDisposition=proof[20]==15
 c.ExclusiveWaiter=synthetic || linkedWaiterReviewed
 observed:=read("observed",81)
 var name [16]byte
 require(len(id)<=16)
 copy(name[:],id)
 require(bytes.Equal(name[:],observed[:16]) && observed[80]<=1)
 a:=attemptCapture{Fixture:[32]byte(observed[16:48]),Supervisor:[32]byte(observed[48:80])}
 a.Lanes[0]=lane("control",32768,false,&a)
 a.Lanes[1]=lane("worker",1024,true,&a)
 h:=read("harness",256)
 a.Lanes[2]=h
 c.Numer=binary.BigEndian.Uint32(h[32:])
 c.Denom=binary.BigEndian.Uint32(h[36:])
 if edge!=0 { require(stall(a.Lanes[0],edge,delay,c.Numer,c.Denom)) }
 a.Record=read("record",395)
 v,err:=checkAttempt(c,a)
 // Synthetic adverse cases assert the classification independently of admission.
 if synthetic && os.Args[2]=="classify" {fmt.Printf("classification=%d error=%v\n",v,err);return false}
 digest:=sha256.Sum256(a.Record)
 require(len(a.Record)==395 && bytes.Equal(digest[:],read("record.digest",32)))
 raw:=read("custody",64)
 pid:=u32(raw)
 start,last:=u64(raw[4:]),u64(raw[12:])
 require(pid>0 && pid<=2147483647 && start>0 && last>=start && last<=u64(h[16:]))
 require(u32(proof)==pid && bytes.Equal(proof[20:24],[]byte{15,1,1,1}))
 before,endpoint,shutdown,eof:=u64(origin[16:]),u64(proof[24:]),u64(proof[32:]),u64(proof[40:])
 require(before>0 && before<=start && before<=endpoint && endpoint==u64(a.Lanes[0][16:]))
 require(endpoint<=shutdown && shutdown<=eof && eof<=last && c.Numer>0 && c.Denom>0)
 // The terminal request write result must follow absence and precede
 // closing the request endpoint. A reply may still arrive during drain.
 absent,terminal:=uint64(0),uint64(0)
 for p:=a.Lanes[0];len(p)>=256;p=p[256:] {
  if p[7]==10 {require(u32(p[160:])!=pid)}
  if p[7]==25 {absent=u64(p[16:])}
  if absent!=0 && p[7]==4 {terminal=u64(p[16:])}
 }
 require(absent>=endpoint && terminal>=absent && shutdown>=terminal)
 hi,lo:=bits.Mul64(eof-shutdown,uint64(c.Numer))
 require(hi==0 && lo<=2000000000*uint64(c.Denom))
 for _,p:=range a.Lanes[:2] {
  require(len(p)>=256 && u64(p[len(p)-240:])<=eof)
 }
 require(u32(raw[20:])==pid && u32(raw[24:])==0 && u32(raw[28:])==0)
 require(bytes.Equal(raw[32:48],make([]byte,16)) && u32(raw[60:])==0)
 if id=="cancel" {
  sent:=u64(raw[48:])
  require(sent>=start && sent<=last && u32(raw[56:])==57)
  ingress:=uint64(0)
  for p:=a.Lanes[0];len(p)>=256;p=p[256:] {if p[7]==12 {ingress=u64(p[16:])}}
  require(ingress>=sent && ingress<=last)
  high,low:=bits.Mul64(sent-start,uint64(c.Numer))
  require(high>0 || low>=500000000*uint64(c.Denom))
 } else {require(bytes.Equal(raw[48:60],make([]byte,12)))}
 return observed[80]==1 && err==nil && v==absenceRecorded && os.Args[2]=="reaped" && (id=="cancel")== (len(a.Cancel)==57)
}
// The Go ticker only schedules checks. The same continuous clock as the
// native lanes decides expiry, including the last sample after a wake.
type budget struct {
 clock C.Clock
 start uint64
 valid bool
}
func newBudget(n,d uint32) (b budget) {
 b.valid=bool(C.clock_init(&b.clock,C.uint32_t(n),C.uint32_t(d)))
 return
}
func (b *budget) sample(now uint64) bool {
 if b.start==0 {b.start=now}
 b.valid=b.valid && bool(C.sample_tick(&b.clock,C.uint64_t(now))) &&
  C.elapsed(&b.clock,C.uint64_t(b.start),C.uint64_t(now),9000)==-1
 return b.valid
}
func main(){
 var clock C.Clock
 if !bool(C.continuous_init(&clock)) {os.Exit(124)}
 b:=newBudget(uint32(clock.numer),uint32(clock.denom))
 check:=func(){if !b.sample(uint64(C.continuous_tick())) {os.Exit(124)}}
 check()
 done:=make(chan bool,1)
 wake:=time.NewTicker(time.Millisecond)
 go func(){defer func(){if recover()!=nil {done<-false}}();done<-verify()}()
 for {
  select {
  case ok:=<-done:
   check()
   if ok{return}
   os.Exit(1)
  case <-wake.C:
   check()
  }
 }
}
GO
python3 -I - "$out" "$mode" <<'PY'
from pathlib import Path
import sys,hashlib
out=Path(sys.argv[1])
# Embed the existing clock implementation in the generated verifier.
main=out/'main.go'
clock=Path('inputs/clock.c').read_text().replace('#include "clock.h"',Path('inputs/clock.h').read_text())
main.write_text(main.read_text().replace('package main','package main\n/*\n'+clock+'\n*/\nimport "C"',1))
base=(out/'fixed.go').read_text()
for suffix in (('',) if sys.argv[2]=='ordinary' else ('','.asan')):
 with (out/('fixed'+suffix+'.go')).open('w') as f:
  f.write(base)
  for name in ['fixture','supervisor']:
   digest=hashlib.sha256((out/(name+suffix)).read_bytes()).digest()
   print('var '+name+'=[32]byte{'+','.join(map(str,digest))+'}',file=f)
PY
set -- "$out/oracle.go" "$out/fixed.go" "$out/main.go"
CGO_ENABLED=1 go list -deps -json "$@" >"$out/oracle-deps"
verifier() {
  image=$1
  shift
  CGO_ENABLED=1 go build -a -work -ldflags='-buildid= -w -linkmode=external' -trimpath -buildvcs=false -o "$out/$image" "$@" 2>"$out/$image.work" || { cat "$out/$image.work" >&2; exit 1; }
}
verifier oracle "$@"
if [ "$mode" = combined ]; then
  verifier oracle.asan "$out/oracle.go" "$out/fixed.asan.go" "$out/main.go"
fi
python3 -I - "$out" "$mode" <<'PY'
import hashlib,pathlib,sys,json
out=pathlib.Path(sys.argv[1])
def sha(b): return hashlib.sha256(b).hexdigest()
logs=['work.log','oracle.work']
if sys.argv[2]=='combined': logs.append('oracle.asan.work')
with (out/'generated.raw').open('w') as raw:
 for log in logs:
  work=pathlib.Path((out/log).read_text().splitlines()[0].removeprefix('WORK='))
  if not work.is_absolute() or not work.is_dir(): raise SystemExit("missing retained build")
  units=sorted(p for p in work.glob('b*/*') if p.suffix in ('.go','.h','.c','.s','.S') and p.is_file())
  required='bridge.cgo1.go' if log=='work.log' else 'main.cgo1.go'
  if not any(p.name==required for p in units): raise SystemExit("missing cgo unit "+required)
  def normalized(p):
   return p.read_bytes().replace(str(work).encode(),b'$WORK').replace(str(out).encode(),b'$OUT').replace(str(pathlib.Path.cwd()).encode(),b'$SRC')
  raw.writelines(sha(p.read_bytes())+'  '+str(p)+'\n' for p in units)
  name='generated.normalized' if log=='work.log' else log+'.normalized'
  (out/name).write_text(''.join(sha(normalized(p))+'  '+str(p.relative_to(work))+'\n' for p in units))
files={}
for lane in ('bridge','oracle'):
 text=(out/(lane+'-deps')).read_text().strip()
 while text:
  pkg,n=json.JSONDecoder().raw_decode(text)
  text=text[n:].lstrip()
  if pkg.get('Standard'):
   for field in ('GoFiles','CgoFiles','CFiles','HFiles','SFiles','SysoFiles','EmbedFiles'):
    for name in pkg.get(field,[]):
     files[pkg['ImportPath']+'/'+name]=sha((pathlib.Path(pkg['Dir'])/name).read_bytes())
if not any(k.startswith('runtime/') for k in files): raise SystemExit("no Go runtime inventory")
(out/'go-inputs').write_text(''.join(files[k]+'  '+k+'\n' for k in sorted(files)))
paths=sorted([pathlib.Path(p) for p in ("PLAN.md","go.mod")]+[p for folder in ("inputs","scripts","source","tests") for p in pathlib.Path(folder).rglob("*") if p.is_file()])
expected="""PLAN.md go.mod inputs/ORIGINS.json inputs/fixture.c inputs/harness.c inputs/clock.c inputs/clock.h inputs/supervisor.c inputs/protocol.c inputs/protocol.h inputs/bridge.h source/bridge/bridge.go source/store/store.go source/store/store_test.go tests/model_test.go tests/oracle.go tests/oracle_test.go scripts/build.sh scripts/check.sh scripts/run.sh"""
if paths!=sorted(map(pathlib.Path,expected.split())) or any(q.is_symlink() for p in paths for q in [p,*p.parents]):
 raise SystemExit("changed source inventory")
(out/"SOURCES").write_text("".join(hashlib.sha256(p.read_bytes()).hexdigest()+"  "+str(p)+"\n" for p in paths))
PY
(
 cd "$out"
 set -- fixture harness supervisor oracle
 if [ "$mode" = combined ]; then set -- "$@" fixture.asan harness.asan supervisor.asan oracle.asan; fi
 for file do
   chmod 500 "$file"
   dyld_info -uuid -dependents "$file" >/dev/null
   otool -L "$file" >"$file.libs"
   nm -m "$file" >"$file.symbols"
   nm -u "$file" >"$file.imports"
   # Include dyld indirect symbols even when nm omits Go trampolines.
   otool -Iv "$file" >"$file.indirect"
 done
 go version -m oracle >oracle.modules
 if [ "$mode" = combined ]; then go version -m oracle.asan >oracle.asan.modules; fi
 shasum -a 256 * >SHA256SUMS
 shasum -a 256 -c SHA256SUMS >/dev/null
)
printf '%s\n' "$out"
