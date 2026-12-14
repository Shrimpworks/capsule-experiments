#!/bin/sh
set -eu
umask 077
export ZERO_AR_DATE=1 GOTOOLCHAIN=go1.25.13 GOPROXY=off GOWORK=off GOENV=off GOFLAGS=
[ "$#" = 0 ]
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
go build -ldflags=-buildid= -trimpath -buildvcs=false -tags c519archive -buildmode=c-archive -o "$out/d2.a" ./source/bridge
compile() { clang -std=c11 -Wall -Wextra -Werror -I"$out" "$@"; }
native() {
  suffix=$1
  shift
  compile "$@" inputs/fixture.c -o "$out/fixture$suffix"
  compile "$@" inputs/harness.c inputs/clock.c -o "$out/harness$suffix"
  compile "$@" -Wl,-S -DC519_SUPERVISOR inputs/harness.c inputs/clock.c inputs/protocol.c "$out/d2.a" -framework CoreFoundation -framework Security -o "$out/supervisor$suffix"
}
native ''
native .asan -fsanitize=address,undefined -fno-omit-frame-pointer
sed 's/^package oracle$/package main/' tests/oracle.go >"$out/oracle.go"
cat >"$out/main.go" <<'GO'
package main
import (
 "bytes"
 "encoding/binary"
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
func verify() bool {
 require(len(os.Args)==3)
 id:=os.Args[1]
 c:=attemptContext{ExclusiveWaiter:true,DefaultDisposition:true,Fixture:fixture,Supervisor:supervisor}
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
 fd,err:=syscall.Open("attempt",syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW,0)
 require(err==nil && syscall.Fchdir(fd)==nil)
 defer syscall.Close(fd)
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
 fmt.Printf("classification=%d error=%v\n",v,err)
 raw:=read("custody",64)
 u32:=binary.BigEndian.Uint32
 u64:=binary.BigEndian.Uint64
 pid:=u32(raw)
 start,last:=u64(raw[4:]),u64(raw[12:])
 require(pid>0 && pid<=2147483647 && start>0 && last>=start && last<=u64(h[16:]))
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
func main(){
 done:=make(chan bool,1)
 timer:=time.NewTimer(9*time.Second)
 go func(){defer func(){if recover()!=nil {done<-false}}();done<-verify()}()
 select {case ok:=<-done: if ok{return};case <-timer.C:}
 fmt.Fprintln(os.Stderr,"BLOCKED preserve attempt for manual review")
 os.Exit(1)
}
GO
python3 -I - "$out" <<'PY'
from pathlib import Path
import sys,hashlib
out=Path(sys.argv[1])
base=(out/'fixed.go').read_text()
for suffix in ('','.asan'):
 with (out/('fixed'+suffix+'.go')).open('w') as f:
  f.write(base)
  for name in ['fixture','supervisor']:
   digest=hashlib.sha256((out/(name+suffix)).read_bytes()).digest()
   print('var '+name+'=[32]byte{'+','.join(map(str,digest))+'}',file=f)
PY
set -- "$out/oracle.go" "$out/fixed.go" "$out/main.go"
CGO_ENABLED=0 go list -deps -json "$@" >"$out/oracle-deps"
CGO_ENABLED=0 go build -ldflags=-buildid= -trimpath -buildvcs=false -o "$out/oracle" "$@"
CGO_ENABLED=0 go build -ldflags=-buildid= -trimpath -buildvcs=false -o "$out/oracle.asan" "$out/oracle.go" "$out/fixed.asan.go" "$out/main.go"
python3 -I - "$out" <<'PY'
import hashlib,pathlib,sys
out=pathlib.Path(sys.argv[1])
paths=sorted([pathlib.Path(p) for p in ("PLAN.md","go.mod")]+[p for folder in ("inputs","scripts","source","tests") for p in pathlib.Path(folder).rglob("*") if p.is_file()])
expected="""PLAN.md go.mod inputs/ORIGINS.json inputs/fixture.c inputs/harness.c inputs/clock.c inputs/clock.h inputs/supervisor.c inputs/protocol.c inputs/protocol.h inputs/bridge.h source/bridge/bridge.go source/store/store.go source/store/store_test.go tests/model_test.go tests/oracle.go tests/oracle_test.go scripts/build.sh scripts/check.sh scripts/run.sh"""
if paths!=sorted(map(pathlib.Path,expected.split())) or any(q.is_symlink() for p in paths for q in [p,*p.parents]):
 raise SystemExit("changed source inventory")
(out/"SOURCES").write_text("".join(hashlib.sha256(p.read_bytes()).hexdigest()+"  "+str(p)+"\n" for p in paths))
PY
(
 cd "$out"
 for file in fixture harness supervisor oracle *.asan; do
   chmod 500 "$file"
   otool -L "$file" >"$file.libs"
   nm -m "$file" >"$file.symbols"
   nm -u "$file" >"$file.imports"
 done
 go version -m oracle >oracle.modules
 go version -m oracle.asan >oracle.asan.modules
 shasum -a 256 * >SHA256SUMS
 shasum -a 256 -c SHA256SUMS >/dev/null
)
printf '%s\n' "$out"
