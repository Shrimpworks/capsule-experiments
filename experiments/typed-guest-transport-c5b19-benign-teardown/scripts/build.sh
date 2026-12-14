#!/bin/sh
set -eu
umask 077
export GOTOOLCHAIN=go1.25.13 GOPROXY=off GOWORK=off GOENV=off GOFLAGS=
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
go build -trimpath -buildvcs=false -tags c519archive -buildmode=c-archive -o "$out/d2.a" ./source/bridge
compile() { clang -std=c11 -Wall -Wextra -Werror -I"$out" "$@"; }
native() {
  suffix=$1
  shift
  compile "$@" inputs/fixture.c -o "$out/fixture$suffix"
  compile "$@" inputs/harness.c inputs/clock.c -o "$out/harness$suffix"
  compile "$@" -DC519_SUPERVISOR inputs/harness.c inputs/clock.c inputs/protocol.c "$out/d2.a" -framework CoreFoundation -framework Security -o "$out/supervisor$suffix"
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
 "os"
 "syscall"
 "time"
)
func require(ok bool) { if !ok { panic("invalid snapshot") } }
func read(name string,n int) []byte {
 fd,err:=syscall.Open(name,syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK,0)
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
 require(count>0 && count<=cap && tail[4]<=3 && tail[5]<=3 && tail[6]<=1 && tail[7]==0)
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
func verify() bool {
 require(len(os.Args)==3)
 id:=os.Args[1]
 c:=attemptContext{ExclusiveWaiter:true,DefaultDisposition:true,Fixture:fixture,Supervisor:supervisor}
 require(binary.Read(bytes.NewReader(fixed[:]),binary.BigEndian,&c.Bindings)==nil)
 if id!="normal" && id!="cancel" {
  var k,s byte
  var ms uint64
  n,err:=fmt.Sscanf(id,"%d-%c-%d",&k,&s,&ms)
  require(n==3 && err==nil && id==fmt.Sprintf("%d-%c-%d",k,s,ms))
  if s=='E'||s=='F' {require(k==0 && (ms==0||ms==800||ms==1200||ms==1600))} else {
    require(s>='A' && s<='D' && k!=0)
    c.Fault=storeFault{k,s-'A'+1,ms}
  }
 }
 require(syscall.Chdir("attempt")==nil)
 a:=attemptCapture{Fixture:fixture,Supervisor:supervisor}
 a.Lanes[0]=lane("control",32768,false,&a)
 a.Lanes[1]=lane("worker",1024,true,&a)
 h:=read("harness",256)
 a.Lanes[2]=h
 c.Numer=binary.BigEndian.Uint32(h[32:])
 c.Denom=binary.BigEndian.Uint32(h[36:])
 a.Record=read("record",395)
 v,err:=checkAttempt(c,a)
 fmt.Printf("classification=%d error=%v\n",v,err)
 return err==nil && v==absenceRecorded && os.Args[2]=="reaped" && (id=="cancel")== (len(a.Cancel)==57)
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
with (out/'fixed.go').open('a') as f:
 for name in ['fixture','supervisor']:
  digest=hashlib.sha256((out/name).read_bytes()).digest()
  print('var '+name+'=[32]byte{'+','.join(map(str,digest))+'}',file=f)
PY
set -- "$out/oracle.go" "$out/fixed.go" "$out/main.go"
CGO_ENABLED=0 go list -deps -json "$@" >"$out/oracle-deps"
CGO_ENABLED=0 go build -trimpath -buildvcs=false -o "$out/oracle" "$@"
(
 cd "$out"
 for file in fixture harness supervisor oracle *.asan; do
   chmod 500 "$file"
   otool -L "$file" >"$file.libs"
   nm -m "$file" >"$file.symbols"
   nm -u "$file" >"$file.imports"
 done
 go version -m oracle >oracle.modules
 shasum -a 256 * >SHA256SUMS
 shasum -a 256 -c SHA256SUMS >/dev/null
)
printf '%s\n' "$out"
