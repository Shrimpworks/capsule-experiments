#!/bin/sh
set -eu
[ "$#" = 0 ] || exit 64
export GOTOOLCHAIN=go1.25.13 GOPROXY=off GOWORK=off GOENV=off GOFLAGS=
umask 077
out=$(mktemp -d /private/tmp/c519-v2.XXXXXXXX)
for unit in peer custodian harness envelope; do
 clang -std=c11 -Wall -Wextra -Werror -Iinputs -c inputs/$unit.c -o "$out/$unit.o"
done
for unit in scope ceremony; do
 clang -std=c11 -fobjc-arc -Wall -Wextra -Werror -Iinputs -c inputs/$unit.m -o "$out/$unit.o"
done
clang -std=c11 -Wall -Wextra -Werror -Iinputs -c station/witness.c -o "$out/witness.o"
ar rcs "$out/effects.a" "$out"/*.o
clang -std=c11 -Wall -Wextra -Werror -Iinputs tests/handoff.c "$out/effects.a" -o "$out/handoff"

sed 's/^package oracle$/package main/' tests/oracle.go >"$out/oracle.go"
python3 -I - "$out" <<'PY'
import sys,hashlib,re
from pathlib import Path
out=Path(sys.argv[1])
d=Path('deployment')
r=(d/'release.bin').read_bytes()
peer=(d/'peer.bin').read_bytes()
owner=(d/'owner.bin').read_bytes()
H=lambda x:hashlib.sha256(x).digest()
assert H(r).hex()=='3df761f9e714843423e2e80b385225d1e7b257fe645b39aa9ce1e2ec036d5174'
assert H(owner).hex()=='9f4d74fd842f57a0837d813c8806b2f0c7ed0704295f48d05c8e0b95fffe5141'
assert len(peer)==1541 and H(peer)==r[-32:] and peer[4:36]==H((d/'login.plist').read_bytes())
for i,f in enumerate(['job.plist','harness.entitlements','child.entitlements','custodian.entitlements']):
 assert H((d/f).read_bytes())==r[575+32*i:607+32*i]
fixed=Path('tests/vectors.bin').read_bytes()
assert fixed==bytes.fromhex(re.search(r'"(43353139[0-9a-f]+)"',Path('source/store/store_test.go').read_text())[1])[8:248]
assert owner[4:36]==H(r) and owner[68:84]==fixed[80:96] and owner[116:148]==H(owner[84:100]+fixed)
with (out/'fixed.go').open('w') as f:
 print("package main",file=f)
 for name,v in [('release',r),('owner',owner),('fixed',fixed),('policy',owner[148:]),('fixture',r[479:511]),('supervisor',r[447:479])]:
  print('var '+name+'=[...]byte{'+','.join(map(str,v))+'}',file=f)
PY
cat >"$out/main.go" <<'GO'
package main
/*
#include "peer.h"
#include "envelope.h"
*/
import "C"
import (
 "bytes"
 "crypto"
 "crypto/sha256"
 "crypto/ecdsa"
 "crypto/elliptic"
 "encoding/asn1"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "io"
 "math/bits"
 "math/big"
 "os"
 "unsafe"
)
var names=[11]string{"control","worker","harness","inventory","origin","custody","observed","supervision","record","record.digest","owner"}
func require(ok bool){if !ok {panic("invalid synthetic capture")}}
func read(name string,n int) []byte {
 f,err:=os.Open(name)
 if name=="record" && os.IsNotExist(err){return nil}
 require(err==nil);defer f.Close();b,err:=io.ReadAll(io.LimitReader(f,int64(n+1)));require(err==nil && len(b)==n)
 return b
}
// Offline vectors use public test scalars 1 and 2 only. No keystore.
func key(n byte)*ecdsa.PrivateKey{
 raw:=make([]byte,32);raw[31]=n
 k,err:=ecdsa.ParseRawPrivateKey(elliptic.P256(),raw)
 require(err==nil);return k
}
func join(x ...[]byte) []byte {return bytes.Join(x,nil)}
func sign(k *ecdsa.PrivateKey,kind byte,body ...[]byte) []byte {
 b:=join([]byte{kind},join(body...))
 der,err:=k.Sign(nil,sum(join([]byte("C5B19/v2/"),b)),crypto.SHA256)
 require(err==nil)
 var pair struct{R,S *big.Int}
 rest,err:=asn1.Unmarshal(der,&pair);require(err==nil && len(rest)==0)
 neg:=new(big.Int).Sub(k.Params().N,pair.S)
 if neg.Cmp(pair.S)<0 {pair.S=neg}
 return join(b,pair.R.FillBytes(make([]byte,32)),pair.S.FillBytes(make([]byte,32)))
}
func num(n uint64) []byte {return binary.BigEndian.AppendUint64(nil,n)}
func pipe(x ...[]byte) []byte {
 var b []byte
 for _,v:=range x {require(len(v)<=8192);b=binary.BigEndian.AppendUint16(b,uint16(len(v)));b=append(b,v...)}
 return b
}
func prepare(id string,files *snapshot,config byte)(trust,[]byte,[]byte,[]byte,uint64){
 var p trust
 station,service:=key(1),key(2)
 p.station,p.service=&station.PublicKey,&service.PublicKey
 r:=append([]byte(nil),release[:]...)
 r[68]=config
 p.release=sha256.Sum256(r)
 t:=p.tuple[:];copy(t,p.release[:]);t[32]=1;t[48]=2;if id=="cancel"{t[32]=3;t[48]=4}
 copy(t[64:],fixed[80:96]);copy(t[80:],id)
 copy(t[96:],num(1000));copy(t[104:],num(2000));t[112]=1;t[113]=1
 copy(t[114:],sum(join(t[80:96],fixed[:])));copy(t[146:],policy[:])
 obj:=func(i int)[]byte{return join(num(1),num(uint64(100+i)))}
 for i:=0;i<13;i++ {copy(t[178+16*i:],obj(i))}
 copy(t[194:210],files[4].data[:16])
 for i:=range files {
 f:=&files[i];f.slot=i+3;f.readonly=true;f.single=true;f.private=true;f.regular=true
 copy(f.object[:],obj(i+5));if i==10 {copy(f.object[:],obj(4))}
 }
 p.a=sha256.Sum256([]byte("offline-a"+id));p.b=sha256.Sum256([]byte("offline-b"+id))
 p.nonce=sha256.Sum256([]byte("offline-N"+id))
 copy(p.harness[:],join([]byte{0,0,0,40},num(50),[]byte{0,0,0,1},sum([]byte("audit-h")),r[415:447]))
 copy(p.custodian[:],join([]byte{0,0,0,43},num(51),[]byte{0,0,0,2},sum([]byte("audit-s")),r[543:575]))
 q:=sign(service,4,t,p.harness[:],p.custodian[:],p.a[:],p.b[:],sum(p.nonce[:]))
 d:=sign(station,5,sum(q),[]byte{1})
 token:=bytes.Repeat([]byte{42},4096)
 six:=join(sign(service,6,sum(q),sum(d),sum(token)),[]byte{16,0},token)
 nine:=join([]byte{9},sum(six),sum(q))
 ten:=sign(service,10,sum(nine),sum(d))
 t0:=binary.BigEndian.Uint64(files[2].data[16:])+1
 a:=join([]byte{7},sum(q),sum(d),p.nonce[:],num(t0),[]byte{15})
 files[3].data=join(sum(q),t[194:210],t[80:96],files[5].data[:12],[]byte{1})
 m:=join(sum(q),sum(d),sum(a),t[194:210],[]byte{1})
 for i,f:=range files {m=append(m,join([]byte{byte(i)},f.object[:],num(uint64(len(f.data))),sum(f.data))...)}
 return p,pipe(r,q,d,six),pipe(r,q,d,a,sign(service,8,m)),pipe(nine,ten),t0
}

func checkedAck(p trust,boot,ack []byte) bool {
 x,ok:=unpack(boot,767,707,98,0);if !ok{return false}
 y,ok:=unpack(ack,65,129);if !ok{return false}
 return bytes.Equal(y[0],join([]byte{9},sum(x[3]),sum(x[1]))) &&
 signed(p.service,10,y[1],64) && bytes.Equal(y[1][1:65],join(sum(y[0]),sum(x[2])))
}
func shape(raw []byte,verify bool)bool{
 return len(raw)>0 && bool(C.parse_pipe((*C.uint8_t)(&raw[0]),C.size_t(len(raw)),C.bool(verify)))
}
func console(raw []byte)bool{
 text:=[]byte(hex.EncodeToString(raw));out:=make([]byte,len(raw))
 return bool(C.ceremony((*C.char)(unsafe.Pointer(&text[0])),C.size_t(len(text)),(*C.uint8_t)(&out[0]),C.size_t(len(out)))) && bytes.Equal(raw,out)
}
// Closed, synthetic XPC dictionaries, never live connections.
type message struct { kind byte; data []byte; keys,rights int; endpoint bool; from [80]byte }
func expect(p trust,m message,k byte,b []byte)bool{
 peer:=p.harness
 if k%2==0 {peer=p.custodian}
 n:=map[byte]int{6:8,8:11}[k]
 extra:=0;if k==2{extra=1}
 return m.kind==k && m.keys==1+n+extra && m.endpoint==(k==2) && m.rights==n && m.from==peer && len(m.data)<=8192 && bytes.Equal(m.data,b)
}
func transcript(p trust,x,y,z [][]byte) []message{
 m1:=join([]byte{1},p.tuple[:64],p.a[:])
 m2:=join([]byte{2},sum(m1),p.b[:])
 m3:=join([]byte{3},sum(m2),p.a[:],p.b[:],p.nonce[:],p.tuple[80:96])
 bodies:=[][]byte{m1,m2,m3,x[1],x[2],x[3],z[0],z[1],y[3],y[4]}
 var out []message
 for _,b:=range bodies{
 k:=b[0];m:=message{k,bytes.Clone(b),1,0,false,p.harness}
 if k%2==0 {m.from=p.custodian}
 switch k {case 2:m.keys++;m.endpoint=true;case 6:m.keys=9;m.rights=8;case 8:m.keys=12;m.rights=11}
 out=append(out,m)
 }
 return out
}
func grant(p trust,r,g []byte,id string,now uint64)bool{
 if len(r)!=767 || len(g)!=180 || !bytes.Equal(sum(r),p.release[:]) ||
 !bytes.Equal(g[:4],[]byte("C5G2")) || !bytes.Equal(g[4:100],p.tuple[:96]) ||
 !bytes.Equal(g[100:116],p.tuple[96:112]) || !bytes.Equal(g[116:],p.tuple[114:178]) ||
 !bytes.Equal(g[116:148],sum(join(g[84:100],fixed[:]))) || !bytes.Equal(g[148:],policy[:]) ||
 !bytes.Equal(g[84:100],append([]byte(id),make([]byte,16-len(id))...)) {return false}
 start,end:=binary.BigEndian.Uint64(g[100:108]),binary.BigEndian.Uint64(g[108:116])
 return start<end && end-start<=3600 && now>=start && now-start>=2 && now<end && end-now>2
}
func workflow(p trust,boot,raw,ack,g []byte,files snapshot,id string,t0 uint64) {
 x,ok:=unpack(boot,767,707,98,0);require(ok)
 y,ok:=unpack(raw,767,707,98,106,805);require(ok)
 z,ok:=unpack(ack,65,129);require(ok)
 require(grant(p,x[0],g,id,1500) && !grant(p,x[0],g,id,1001) && !grant(p,x[0],g,id,1998))
 for i:=range g {g[i]^=1;require(!grant(p,x[0],g,id,1500));g[i]^=1}
 msgs:=transcript(p,x,y,z)
 var s C.Session
 var book C.Register
 var transfer C.Transfer
 transfer.writers=8
 digest:=sum(x[1])
 for k:=0;k<int(C.DONE);k++{
  o:=C.Observation{proofs:^C.uint64_t(0),now:100+ C.uint64_t(k)}
  if k<=int(C.DRAINED) || k==int(C.REDEEM) || k==int(C.SNAPSHOT){
   i:=k;if k>=int(C.REDEEM){i=8+k-int(C.REDEEM)}
   m:=msgs[i];want:=[]byte{1,2,3,4,5,6,9,10,7,8}[i]
   require(expect(p,m,want,m.data))
   bad:=m;bad.keys++;require(!expect(p,bad,want,m.data))
   bad=m;bad.from[0]^=1;require(!expect(p,bad,want,m.data))
   bad=m;bad.rights++;require(!expect(p,bad,want,m.data))
   require(!expect(p,msgs[(i+1)%10],want,m.data))
  }
  if k>=int(C.FINALIZE){o.now=C.uint64_t(t0+uint64(k-int(C.FINALIZE)))}
  switch k {
  case int(C.REQUEST):require(console(x[1]) && p.common(x))
  case int(C.SPEND):require(console(x[2]))
  case int(C.TRANSFER):
   require(bool(C.deliver(&transfer,C.COPY)) && bool(C.deliver(&transfer,C.ENQUEUE)))
  case int(C.RECEIVED):
   require(bool(C.deliver(&transfer,C.RETURN_CALLBACK)) && bool(C.deliver(&transfer,C.RECEIPT)))
  case int(C.DRAINED):
   require(bool(C.deliver(&transfer,C.DROP_LOCAL)) && bool(C.deliver(&transfer,C.SEND_BARRIER)))
   require(bool(C.deliver(&transfer,C.ACK)) && checkedAck(p,boot,ack))
  case int(C.SUPERVISOR):require(bool(transfer.ack) && shape(boot,false) && p.bootstrap(boot))
  case int(C.FINALIZE):o.now=C.uint64_t(t0)
  case int(C.REPLACE):require(shape(raw,true))
  case int(C.VERIFY):require(p.authenticate(raw,files,uint64(o.now)) && verify(id,"reaped",&files))
  }
  require(bool(C.advance(&s,&book,(*C.uint8_t)(&digest[0]),C.enum_step(k),o)))
  if k==int(C.FIXTURE){require(bool(C.worker_scope(&s,true,true)))}
  if k==int(C.STOP){require(bool(s.stopped) && bool(C.worker_scope(&s,false,true)))}
 }
 require(s.next==C.DONE && bool(book.spent))
 // Exact presentation after a volatile reset still meets the original spent register.
 require(!bool(C.consume(&book,(*C.uint8_t)(&digest[0]),true)))
}
func auditV2(id string){
 var files snapshot
 for i,name:=range names {
  if i!=3 && i!=10 {files[i].data=read(name,lengths[i])}
 }
 p,boot,raw,ack,t0:=prepare(id,&files,release[68])
 require(len(boot)==5839 && len(raw)==2493)
 x,ok:=unpack(boot,767,707,98,0)
 require(ok && console(x[1]) && console(x[2]))
 require(shape(boot,false) && shape(raw,true) && p.bootstrap(boot) && checkedAck(p,boot,ack))
 g:=bytes.Clone(owner[:])
 if id=="cancel" {
 // Distinct preassigned grant fixture, never a caller-selected release.
 g[36]=3;g[52]=4;copy(g[84:100],[]byte("cancel"))
 copy(g[116:148],sum(join(g[84:100],fixed[:])))
 require(!grant(p,release[:],owner[:],id,1500))
 }
 workflow(p,boot,raw,ack,g,files,id,t0)
 // Diagnostic config cannot consume this ordinary release.
 other:=bytes.Clone(release[:]);other[68]=2
 require(!grant(p,other,g,id,1500))
 // A mathematically equivalent high-S signature is noncanonical.
 high:=bytes.Clone(x[1])
 v:=new(big.Int).SetBytes(high[len(high)-32:])
 v.Sub(p.service.Params().N,v).FillBytes(high[len(high)-32:])
 require(!signed(p.service,4,high,642))
 require(!signed(p.station,4,x[1],642))
 // Mutate one byte in every position independently. No operational keys.
 for _,buf:=range [][]byte{boot,raw,ack}{
  for i:=range buf {
   buf[i]^=1
   switch len(buf) {
   case 5839:require(!p.bootstrap(buf))
   case 2493:require(!p.authenticate(buf,files,t0+1))
   default:require(!checkedAck(p,boot,buf))
   }
   buf[i]^=1
  }
 }
 for i,f:=range files {
  for j:=0;j<7;j++{
   bad:=files
   switch j{
   case 0:bad[i].readonly=false
   case 1:bad[i].private=false
   case 2:bad[i].single=false
   case 3:bad[i].regular=false
   case 4:bad[i].slot++
   case 5:bad[i].object[0]^=1
   case 6:bad[i].data=append(bytes.Clone(f.data),0)
   }
   require(!p.authenticate(raw,bad,t0+1))
  }
 }
 for _,n:=range []int{0,1,len(raw)-1} {require(!shape(raw[:n],true))}
 require(!shape(append(bytes.Clone(raw),0),true))
 stale:=p;stale.nonce[0]^=1
 require(!stale.authenticate(raw,files,t0+1))
 stale=p;stale.release[0]^=1
 require(!stale.bootstrap(boot) && !stale.authenticate(raw,files,t0+1))
 require(!p.authenticate(raw,files,t0-1) && !p.authenticate(raw,files,t0+216000000))
 require(p.authenticate(raw,files,t0+1))
 fmt.Println("PASSED v2 signed fixture",id,"and mutations")
}
func main(){
 require(len(os.Args)==3)
 if os.Args[2]=="classify" {verify(os.Args[1],"classify",nil);os.Exit(1)}
 require(os.Args[2]=="offline" && (os.Args[1]=="normal" || os.Args[1]=="cancel"))
 auditV2(os.Args[1])
}
func lane(read func(string,int)[]byte,name string,cap int,worker bool,a *attemptCapture) []byte {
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
const synthetic = true
const linkedWaiterReviewed = false
func verify(id,state string,files *snapshot) bool{
 read:=read
 if files!=nil {
 read=func(name string,n int) []byte{
 for i,key:=range names {if name==key {b:=files[i].data;require(len(b)==n);return b}}
 panic("unknown slot")
 }
 }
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
 origin:=read("origin",24)
 u32:=binary.BigEndian.Uint32
 u64:=binary.BigEndian.Uint64
 require(u64(origin[8:])!=0)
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
 a.Lanes[0]=lane(read,"control",32768,false,&a)
 a.Lanes[1]=lane(read,"worker",1024,true,&a)
 h:=read("harness",256)
 a.Lanes[2]=h
 c.Numer=binary.BigEndian.Uint32(h[32:])
 c.Denom=binary.BigEndian.Uint32(h[36:])
 if edge!=0 { require(stall(a.Lanes[0],edge,delay,c.Numer,c.Denom)) }
 a.Record=read("record",395)
 v,err:=checkAttempt(c,a)
 // Synthetic adverse cases assert the classification independently of admission.
 if synthetic && state=="classify" {fmt.Printf("classification=%d error=%v\n",v,err);return false}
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
 return observed[80]==1 && err==nil && v==absenceRecorded && state=="reaped" && (id=="cancel")== (len(a.Cancel)==57)
}
GO
gofmt -w "$out"/*.go
CGO_ENABLED=1 CGO_CFLAGS="-I$PWD/inputs" CGO_LDFLAGS="$out/effects.a" go build -buildvcs=false -trimpath -o "$out/v2-replay" "$out/main.go" "$out/fixed.go" "$out/oracle.go"
echo "$out"
