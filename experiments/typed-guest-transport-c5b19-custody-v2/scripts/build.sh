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
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"math/bits"
	"os"
	"unsafe"
)

var names = [11]string{"control", "worker", "harness", "inventory", "origin", "custody", "observed", "supervision", "record", "record.digest", "owner"}

func require(ok bool) {
	if !ok {
		panic("invalid synthetic capture")
	}
}
func read(name string, n int) []byte {
	f, err := os.Open(name)
	if name == "record" && os.IsNotExist(err) {
		return nil
	}
	require(err == nil)
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, int64(n+1)))
	require(err == nil && len(b) == n)
	return b
}

// Offline vectors use public test scalars 1 and 2 only. No keystore.
func key(n byte) *ecdsa.PrivateKey {
	raw := make([]byte, 32)
	raw[31] = n
	k, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	require(err == nil)
	return k
}
func join(x ...[]byte) []byte { return bytes.Join(x, nil) }
func sign(k *ecdsa.PrivateKey, kind byte, body ...[]byte) []byte {
	b := join([]byte{kind}, join(body...))
	der, err := k.Sign(nil, sum(join([]byte("C5B19/v2/"), b)), crypto.SHA256)
	require(err == nil)
	var pair struct{ R, S *big.Int }
	rest, err := asn1.Unmarshal(der, &pair)
	require(err == nil && len(rest) == 0)
	neg := new(big.Int).Sub(k.Params().N, pair.S)
	if neg.Cmp(pair.S) < 0 {
		pair.S = neg
	}
	return join(b, pair.R.FillBytes(make([]byte, 32)), pair.S.FillBytes(make([]byte, 32)))
}
func num(n uint64) []byte { return binary.BigEndian.AppendUint64(nil, n) }
func pipe(x ...[]byte) []byte {
	var b []byte
	for _, v := range x {
		require(len(v) <= 8192)
		b = binary.BigEndian.AppendUint16(b, uint16(len(v)))
		b = append(b, v...)
	}
	return b
}
func prepare(id string, files *snapshot, config byte) trust {
	var p trust
	station, service := key(1), key(2)
	p.station, p.service = &station.PublicKey, &service.PublicKey
	r := append([]byte(nil), release[:]...)
	r[68] = config
	p.release = sha256.Sum256(r)
	t := p.tuple[:]
	copy(t, p.release[:])
	t[32] = 1
	t[48] = 2
	if id == "cancel" {
		t[32] = 3
		t[48] = 4
	}
	copy(t[64:], fixed[80:96])
	copy(t[80:], id)
	copy(t[96:], num(1000))
	copy(t[104:], num(2000))
	t[112] = 1
	t[113] = 1
	copy(t[114:], sum(join(t[80:96], fixed[:])))
	copy(t[146:], policy[:])
	obj := func(i int) []byte { return join(num(1), num(uint64(100+i))) }
	for i := 0; i < 13; i++ {
		copy(t[178+16*i:], obj(i))
	}
	copy(t[194:210], files[4].data[:16])
	for i := range files {
		f := &files[i]
		f.slot = i + 3
		f.readonly = true
		f.single = true
		f.private = true
		f.regular = true
		copy(f.object[:], obj(i+5))
		if i == 10 {
			copy(f.object[:], obj(4))
		}
	}
	p.a = sha256.Sum256([]byte("offline-a" + id))
	p.b = sha256.Sum256([]byte("offline-b" + id))
	p.nonce = sha256.Sum256([]byte("offline-N" + id))
	copy(p.harness[:], join([]byte{0, 0, 0, 40}, num(50), []byte{0, 0, 0, 1}, sum([]byte("audit-h")), r[415:447]))
	copy(p.custodian[:], join([]byte{0, 0, 0, 43}, num(51), []byte{0, 0, 0, 2}, sum([]byte("audit-s")), r[543:575]))
	return p
}
func checkedAck(p trust, boot, ack []byte) bool {
	x, ok := unpack(boot, 767, 707, 98, 0)
	if !ok {
		return false
	}
	y, ok := unpack(ack, 65, 129)
	if !ok {
		return false
	}
	return bytes.Equal(y[0], join([]byte{9}, sum(x[3]), sum(x[1]))) &&
		signed(p.service, 10, y[1], 64) && bytes.Equal(y[1][1:65], join(sum(y[0]), sum(x[2])))
}
func shape(raw []byte, verify bool) bool {
	return len(raw) > 0 && bool(C.parse_pipe((*C.uint8_t)(&raw[0]), C.size_t(len(raw)), C.bool(verify)))
}
func console(raw []byte) bool {
	text := []byte(hex.EncodeToString(raw))
	out := make([]byte, len(raw))
	return bool(C.ceremony((*C.char)(unsafe.Pointer(&text[0])), C.size_t(len(text)), (*C.uint8_t)(&out[0]), C.size_t(len(out)))) && bytes.Equal(raw, out)
}

// Closed, synthetic XPC dictionaries, never live connections.
type message struct {
	kind         byte
	data         []byte
	keys, rights int
	endpoint     bool
	from         [80]byte
}

func expect(p trust, m message, k byte, b []byte) bool {
	peer := p.harness
	if k%2 == 0 {
		peer = p.custodian
	}
	n := map[byte]int{6: 8, 8: 11}[k]
	extra := 0
	if k == 2 {
		extra = 1
	}
	return m.kind == k && m.keys == 1+n+extra && m.endpoint == (k == 2) && m.rights == n && m.from == peer && len(m.data) <= 8192 && (b==nil || bytes.Equal(m.data, b))
}
func grant(p trust, r, g []byte, id string, now uint64) bool {
	if len(r) != 767 || len(g) != 180 || !bytes.Equal(sum(r), p.release[:]) ||
		!bytes.Equal(g[:4], []byte("C5G2")) || !bytes.Equal(g[4:100], p.tuple[:96]) ||
		!bytes.Equal(g[100:116], p.tuple[96:112]) || !bytes.Equal(g[116:], p.tuple[114:178]) ||
		!bytes.Equal(g[116:148], sum(join(g[84:100], fixed[:]))) || !bytes.Equal(g[148:], policy[:]) ||
		!bytes.Equal(g[84:100], append([]byte(id), make([]byte, 16-len(id))...)) {
		return false
	}
	start, end := binary.BigEndian.Uint64(g[100:108]), binary.BigEndian.Uint64(g[108:116])
	return start < end && end-start <= 3600 && now >= start && now-start >= 2 && now < end && end-now > 2
}

// Independent observations from the synthetic launch and replacement adapters.
type lineage struct {
	pid                     uint32
	birth                   uint64
	micros, parent, session uint32
	image, token            [32]byte
 launcher,responsible,former [32]byte
 constrained bool
 numer,denom uint32
}

func replaced(p trust, l lineage) bool {
	u := binary.BigEndian
	return l.constrained && bytes.Equal(l.launcher[:],p.harness[48:]) &&
 bytes.Equal(l.responsible[:],release[415:447]) && bytes.Equal(l.former[:],p.harness[16:48]) &&
 l.pid == u.Uint32(p.harness[:]) && l.birth == u.Uint64(p.harness[4:]) &&
		l.micros == u.Uint32(p.harness[12:]) && l.parent == 1 && l.session == u.Uint32(release[77:]) &&
		bytes.Equal(l.image[:], release[511:543]) && l.token == sha256.Sum256([]byte("audit-verifier")) &&
		!bytes.Equal(l.token[:], p.harness[16:48])
}
func verdict(p trust, raw []byte, files snapshot, id string, l lineage, samples [4]uint64) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	if len(files[2].data)!=256 || binary.BigEndian.Uint32(files[2].data[32:])!=l.numer ||
 binary.BigEndian.Uint32(files[2].data[36:])!=l.denom || !replaced(p, l) || !shape(raw, true) {
		return false
	}
	frames, valid := unpack(raw, 767, 707, 98, 106, 805)
	if !valid {
		return false
	}
	last := binary.BigEndian.Uint64(frames[3][97:105])
	start := last
	for i, now := range samples {
		if now < last || !bool(C.within(C.uint64_t(start), C.uint64_t(now), C.uint32_t(l.numer), C.uint32_t(l.denom))) {
			return false
		}
		last = now
		switch i {
		case 0:
			if !p.authenticate(raw, files, now) {
				return false
			}
		case 1:
			if !verify(id, "reaped", &files) {
				return false
			}
		case 2:
			if !p.authenticate(raw, files, now) {
				return false
			}
		}
	}
	return true
}

type evidence struct {
	boot, raw, ack         []byte
	t0                     uint64
	spent, presented, durable, issued, spawned bool
}

// These are separate, deterministic test observations, independent of sender frames.
func observations(id string,g []byte,files snapshot) trust {
 var v trust
 v.station=&key(1).PublicKey;v.service=&key(2).PublicKey
 v.release=sha256.Sum256(release[:])
 copy(v.tuple[:],join(g[4:116],[]byte{1,1},g[116:]))
 for i:=0;i<13;i++ {copy(v.tuple[178+i*16:],join(num(1),num(uint64(i+100))))}
 copy(v.tuple[194:210],files[4].data[:16])
 copy(v.harness[:],join(binary.BigEndian.AppendUint32(nil,40),num(50),binary.BigEndian.AppendUint32(nil,1),sum([]byte("audit-h")),release[415:447]))
 copy(v.custodian[:],join(binary.BigEndian.AppendUint32(nil,43),num(51),binary.BigEndian.AppendUint32(nil,2),sum([]byte("audit-s")),release[543:575]))
 v.a=sha256.Sum256([]byte("offline-a"+id));v.b=sha256.Sum256([]byte("offline-b"+id))
 v.nonce=sha256.Sum256([]byte("offline-N"+id))
 return v
}
func workflow(p trust, g []byte, files *snapshot, id string, fault string) (e evidence, ok bool) {
	var s C.Session
	var book C.Register
	var transfer C.Transfer
	transfer.writers = 8
	var seq int
	order := []byte{1, 2, 3, 4, 5, 6, 9, 10, 7, 8}
	receiver:=observations(id,g,*files)
 custodian:=observations(id,g,*files)
 var incoming [11][]byte
 var lastPeer [2][80]byte
	deliver := func(frame []byte, from [80]byte, rights int, endpoint bool, want []byte) bool {
		kind := order[seq]
		m := message{frame[0], bytes.Clone(frame), 1 + rights, rights, endpoint, from}
		if endpoint {
			m.keys++
		}
		if fault == fmt.Sprintf("corrupt%d", kind) {
			m.data[len(m.data)-1] ^= 1
		}
		if fault == fmt.Sprintf("order%d", kind) {
			m.kind = order[(seq+1)%10]
		}
		recipient:=receiver
 if kind%2==1 {recipient=custodian}
 if fault==fmt.Sprintf("swap%d",kind){m.from[16]^=1}
 if fault==fmt.Sprintf("stale%d",kind) {
    // A valid signature over a different session or prior request digest.
    signer:=key(2);if kind==5{signer=key(1)}
    end:=len(m.data)-64;if kind==6{end=97}
    body:=bytes.Clone(m.data[1:end]);body[0]^=1
    m.data=join(sign(signer,kind,body),m.data[end+64:])
    require(signed(&signer.PublicKey,kind,m.data[:end+64],end-1))
 }
 if want==nil {
   var valid bool
   switch kind {
   case 4:valid=signed(recipient.service,4,m.data,642) && bytes.Equal(m.data[1:643],join(recipient.tuple[:],recipient.harness[:],recipient.custodian[:],recipient.a[:],recipient.b[:],sum(recipient.nonce[:])))
   case 5:valid=recipient.common([][]byte{release[:],incoming[4],m.data})
   case 6:valid=recipient.bootstrap(pipe(release[:],incoming[4],incoming[5],m.data))
   case 10:valid=checkedAck(recipient,pipe(release[:],incoming[4],incoming[5],incoming[6]),pipe(incoming[9],m.data))
   case 8:valid=recipient.authenticate(pipe(release[:],incoming[4],incoming[5],incoming[7],m.data),*files,e.t0+2)
   }
   if !valid{return false}
 }
 idx:=kind%2
 if incoming[kind]!=nil || (lastPeer[idx]!=[80]byte{} && lastPeer[idx]!=m.from){return false}
 bad := m
		bad.keys++
		require(!expect(recipient, bad, kind, want))
		bad = m
		bad.from[0] ^= 1
		require(!expect(recipient, bad, kind, want))
		bad = m
		bad.rights++
		require(!expect(recipient, bad, kind, want))
		if !expect(recipient, m, kind, want) {
			return false
		}
		lastPeer[idx]=m.from;incoming[kind]=bytes.Clone(m.data);seq++
		return true
	}
	var req [32]byte
	step := func(k int) bool {
		tick := uint64(100 + k)
		if k >= int(C.FINALIZE) {
			tick = e.t0 + uint64(k-int(C.FINALIZE))
		}
		o := C.Observation{proofs:C.required(C.enum_step(k)), now: C.uint64_t(tick)}
 o.wait=C.WaitSample{pid:41,birth:101,sequence:7,tick:C.uint64_t(tick),exclusive:true,default_chld:true,fixture_absent:true,waited:41}
 if k==int(C.REAP){
  w:=files[5].data
  o.wait.waited=C.int(binary.BigEndian.Uint32(w[20:]))
  o.wait.error=C.uint(binary.BigEndian.Uint32(w[24:]))
  o.wait.status=C.uint(binary.BigEndian.Uint32(w[28:]))
  o.wait.fixture_absent=C.bool(files[7].data[23]==1)
 }
		return bool(C.advance(&s, &book, (*C.uint8_t)(&req[0]), C.enum_step(k), o))
	}
	timely := func(k int) bool {
		now := uint64(1500 + k)
		if fault == fmt.Sprintf("expiry%d", k) {
			now = 1998
		}
		return grant(receiver, release[:], g, id, now) && bool(C.clock_pair(1500000000000, 0, C.uint64_t(now*1000000000), C.uint64_t(k*1000000000), C.uint64_t(k*1000000000), 1500000000000))
	}
	t := p.tuple[:]
	h, c := p.harness, p.custodian
	a, b := p.a[:], p.b[:]
	service, station := key(2), key(1)
	m1 := join([]byte{1}, t[:64], a)
	if !timely(0) || !deliver(m1, h, 0, false, join([]byte{1}, g[4:68], receiver.a[:])) || !step(C.HELLO) {
		return e, false
	}
	m2 := join([]byte{2}, sum(m1), b)
	if !deliver(m2, c, 0, true, join([]byte{2}, sum(m1), receiver.b[:])) || !step(C.ENDPOINT) {
		return e, false
	}
	m3 := join([]byte{3}, sum(m2), a, b, p.nonce[:], t[80:96])
	if !deliver(m3, h, 0, false, join([]byte{3}, sum(m2), receiver.a[:], receiver.b[:], receiver.nonce[:], g[84:100])) || !step(C.BIND) {
		return e, false
	}
	if !timely(3) {
		return e, false
	}
	q := sign(service, 4, t, h[:], c[:], a, b, sum(p.nonce[:]))
	if !deliver(q, c, 0, false, nil) || !console(q) || !signed(receiver.service, 4, q, 642) ||
		!bytes.Equal(q[1:643], join(receiver.tuple[:], receiver.harness[:], receiver.custodian[:], receiver.a[:], receiver.b[:], sum(receiver.nonce[:]))) || !step(C.REQUEST) {
		return e, false
	}
	req = sha256.Sum256(q)
	if !timely(4) || !step(C.SPEND) {
		return e, false
	}
	e.spent = bool(book.spent)
	if !e.spent || !timely(5) {
		return e, false
	}
	d := sign(station, 5, req[:], []byte{1})
	valid:=deliver(d,h,0,false,nil) && console(d) && receiver.common([][]byte{release[:],q,d})
 e.presented=true
 e.durable=bool(C.persist(&s,C.bool(valid),C.bool(fault!="file"),C.bool(fault!="parent")))
 if !e.durable{
  require(!bool(C.persist(&s,true,true,true)) && !bool(s.issued))
  require(!bool(C.consume(&book,(*C.uint8_t)(&req[0]),true)))
  return e,false
 }
 if !timely(6) || !bool(C.deliver(&transfer, C.COPY)) || !step(C.TRANSFER) {
		return e, false
	}
	token := bytes.Repeat([]byte{42}, 4096)
	six := join(sign(service, 6, sum(q), sum(d), sum(token)), []byte{16, 0}, token)
	e.boot = pipe(release[:], q, d, six)
	e.issued = true
	if !bool(C.deliver(&transfer, C.ENQUEUE)) || !deliver(six, c, 8, false, nil) || !shape(e.boot, false) || !receiver.bootstrap(e.boot) {
		return e, false
	}
	if !bool(C.deliver(&transfer, C.RETURN_CALLBACK)) {
		return e, false
	}
	nine := join([]byte{9}, sum(six), sum(q))
	if !deliver(nine, h, 0, false, join([]byte{9}, sum(six), req[:])) || !bool(C.deliver(&transfer, C.RECEIPT)) || !step(C.RECEIVED) {
		return e, false
	}
	if !bool(C.deliver(&transfer, C.DROP_LOCAL)) || !bool(C.deliver(&transfer, C.SEND_BARRIER)) || !bool(C.deliver(&transfer, C.ACK)) {
		return e, false
	}
	ten := sign(service, 10, sum(nine), sum(d))
	e.ack = pipe(nine, ten)
	if !deliver(ten, c, 0, false, nil) || !checkedAck(receiver, e.boot, e.ack) || !step(C.DRAINED) {
		return e, false
	}
	if !timely(8) || !step(C.SUPERVISOR) {
		return e, false
	}
	e.spawned = true
	for k := int(C.LOCK); k <= int(C.REAP); k++ {
		if !step(k) {
			return e, false
		}
		if k == int(C.FIXTURE) {
			require(bool(C.worker_scope(&s, true, true)))
		}
		if k == int(C.STOP) {
			require(bool(s.stopped) && bool(C.worker_scope(&s, false, true)))
		}
	}
	files[3].data = join(sum(q), t[194:210], t[80:96], files[5].data[:12], []byte{1})
	e.t0 = binary.BigEndian.Uint64(files[2].data[16:]) + 1
	if !step(C.FINALIZE) {
		return e, false
	}
	seven := join([]byte{7}, sum(q), sum(d), p.nonce[:], num(e.t0), []byte{15})
	if !deliver(seven, h, 0, false, join([]byte{7}, req[:], sum(d), receiver.nonce[:], num(uint64(s.t0)), []byte{15})) || !step(C.REDEEM) {
		return e, false
	}
	files[9].data = sum(files[8].data)
	m := join(sum(q), sum(d), sum(seven), t[194:210], []byte{1})
	for i, f := range files {
		m = append(m, join([]byte{byte(i)}, f.object[:], num(uint64(len(f.data))), sum(f.data))...)
	}
	eight := sign(service, 8, m)
	e.raw = pipe(release[:], q, d, seven, eight)
	if !deliver(eight, c, 11, false, nil) || !step(C.SNAPSHOT) || !receiver.authenticate(e.raw, *files, e.t0+2) || !step(C.REPLACE) {
		return e, false
	}
	l := lineage{40, 50, 1, 1, 3, [32]byte(release[511:543]), sha256.Sum256([]byte("audit-verifier")),
 [32]byte(release[415:447]),[32]byte(release[415:447]),sha256.Sum256([]byte("audit-h")),true,125,3}
	ticks := [4]uint64{e.t0 + 3, e.t0 + 4, e.t0 + 5, e.t0 + 6}
	for i := 0; i < 13; i++ {
		bad := l
		switch i {
		case 0:
			bad.pid++
		case 1:
			bad.birth++
		case 2:
			bad.micros++
		case 3:
			bad.parent++
		case 4:
			bad.session++
		case 5:
			bad.image[0]++
		case 6:
			bad.token[0]++
 case 7:bad.launcher[0]++
 case 8:bad.responsible[0]++
 case 9:bad.former[0]++
 case 10:bad.constrained=false
 case 11:bad.numer++
 case 12:bad.denom++
		}
		require(!verdict(receiver, e.raw, *files, id, bad, ticks))
	}
	for i := range ticks {
		bad := ticks
		bad[i] = e.t0 + 216000000
		require(!verdict(receiver, e.raw, *files, id, l, bad))
	}
	require(verdict(receiver, e.raw, *files, id, l, ticks) && step(C.VERIFY))
	require(!bool(C.consume(&book, (*C.uint8_t)(&req[0]), true)))
	return e, s.next == C.DONE && seq == 10
}
func auditV2(id string) {
	var files snapshot
	for i, name := range names {
		if i != 3 && i != 9 && i != 10 {
			files[i].data = read(name, lengths[i])
		}
	}
	p := prepare(id, &files, release[68])
	g := bytes.Clone(owner[:])
	if id == "cancel" {
		// Distinct preassigned grant fixture, never a caller-selected release.
		g[36] = 3
		g[52] = 4
		copy(g[84:100], []byte("cancel"))
		copy(g[116:148], sum(join(g[84:100], fixed[:])))
		require(!grant(p, release[:], owner[:], id, 1500))
	}
	for i := range g {
		g[i] ^= 1
		require(!grant(p, release[:], g, id, 1500))
		g[i] ^= 1
	}
	for _,fault:=range []string{"file","parent","corrupt5","stale5","order5"} {
 scratch:=files
 bad,ok:=workflow(p,g,&scratch,id,fault)
 require(!ok && bad.spent && bad.presented && !bad.durable && !bad.issued && !bad.spawned)
 }
 for _,k:=range []int{4,6,8,10} {
 scratch:=files
 bad,ok:=workflow(p,g,&scratch,id,fmt.Sprintf("stale%d",k))
 require(!ok && bad.spent==(k!=4) && bad.spawned==(k==8))
 }
 for _, k := range []int{0, 3, 4, 5, 6, 8} {
		scratch := files
		bad, ok := workflow(p, g, &scratch, id, fmt.Sprintf("expiry%d", k))
		require(!ok && !bad.spawned && bad.spent == (k > 4) && bad.issued == (k > 6))
	}
	for i, k := range []int{1, 2, 3, 4, 5, 6, 9, 10, 7, 8} {
		for _, kind := range []string{"corrupt", "order","swap"} {
			scratch := files
			bad, ok := workflow(p, g, &scratch, id, fmt.Sprintf("%s%d", kind, k))
			require(!ok && bad.spent == (i >= 4) && bad.issued == (i >= 5) && bad.spawned == (i >= 8))
		}
	}
	evidence, ok := workflow(p, g, &files, id, "")
	require(ok)
	boot, raw, ack, t0 := evidence.boot, evidence.raw, evidence.ack, evidence.t0
	require(len(boot) == 5839 && len(raw) == 2493)
	x, ok := unpack(boot, 767, 707, 98, 0)
	require(ok)
	require(bytes.Equal(files[6].data[:16], p.tuple[80:96]) && bytes.Equal(files[6].data[16:48], release[479:511]) && bytes.Equal(files[6].data[48:80], release[447:479]))
	// Diagnostic config cannot consume this ordinary release.
	other := bytes.Clone(release[:])
	other[68] = 2
	require(!grant(p, other, g, id, 1500))
	// A mathematically equivalent high-S signature is noncanonical.
	high := bytes.Clone(x[1])
	v := new(big.Int).SetBytes(high[len(high)-32:])
	v.Sub(p.service.Params().N, v).FillBytes(high[len(high)-32:])
	require(!signed(p.service, 4, high, 642))
	require(!signed(p.station, 4, x[1], 642))
	// Mutate one byte in every position independently. No operational keys.
	for _, buf := range [][]byte{boot, raw, ack} {
		for i := range buf {
			buf[i] ^= 1
			switch len(buf) {
			case 5839:
				require(!p.bootstrap(buf))
			case 2493:
				require(!p.authenticate(buf, files, t0+1))
			default:
				require(!checkedAck(p, boot, buf))
			}
			buf[i] ^= 1
		}
	}
	for i, f := range files {
		for j := 0; j < 7; j++ {
			bad := files
			switch j {
			case 0:
				bad[i].readonly = false
			case 1:
				bad[i].private = false
			case 2:
				bad[i].single = false
			case 3:
				bad[i].regular = false
			case 4:
				bad[i].slot++
			case 5:
				bad[i].object[0] ^= 1
			case 6:
				bad[i].data = append(bytes.Clone(f.data), 0)
			}
			require(!p.authenticate(raw, bad, t0+1))
		}
	}
	for _, n := range []int{0, 1, len(raw) - 1} {
		require(!shape(raw[:n], true))
	}
	require(!shape(append(bytes.Clone(raw), 0), true))
	stale := p
	stale.nonce[0] ^= 1
	require(!stale.authenticate(raw, files, t0+1))
	stale = p
	stale.release[0] ^= 1
	require(!stale.bootstrap(boot) && !stale.authenticate(raw, files, t0+1))
	require(!p.authenticate(raw, files, t0-1) && !p.authenticate(raw, files, t0+216000000))
	require(p.authenticate(raw, files, t0+1))
	fmt.Println("PASSED v2 signed fixture", id, "and mutations")
}
func main() {
	require(len(os.Args) == 3)
	if os.Args[2] == "classify" {
		verify(os.Args[1], "classify", nil)
		os.Exit(1)
	}
	require(os.Args[2] == "offline" && (os.Args[1] == "normal" || os.Args[1] == "cancel"))
	auditV2(os.Args[1])
}
func lane(read func(string, int) []byte, name string, cap int, worker bool, a *attemptCapture) []byte {
	off := cap * 256
	data := read(name, off+3*397+3*98+57+8)
	tail := data[len(data)-8:]
	count := int(binary.BigEndian.Uint32(tail))
	require(count <= cap && tail[4] <= 3 && tail[5] <= 3 && tail[6] <= 1 && tail[7] == 0)
	require(bytes.Equal(data[count*256:off], make([]byte, off-count*256)))
	for i := 0; i < 3; i++ {
		q := data[off+i*397 : off+(i+1)*397]
		r := data[off+1191+i*98 : off+1191+(i+1)*98]
		if i >= int(tail[4]) {
			require(bytes.Equal(q, make([]byte, 397)))
			q = nil
		}
		if i >= int(tail[5]) {
			require(bytes.Equal(r, make([]byte, 98)))
			r = nil
		}
		if q == nil && r == nil {
			continue
		}
		for len(a.Frames) <= i {
			a.Frames = append(a.Frames, attemptFrames{})
		}
		f := &a.Frames[i]
		if worker {
			f.WorkerReceived = q
			f.WorkerSent = r
		} else {
			f.Request = q
			f.Received = r
		}
	}
	cancel := data[off+1485 : off+1542]
	if tail[6] == 1 {
		require(!worker)
		a.Cancel = cancel
	} else {
		require(bytes.Equal(cancel, make([]byte, 57)))
	}
	return data[:count*256]
}
func stall(raw []byte, edge byte, ms uint64, n, d uint32) bool {
	var start, end uint64
	for len(raw) >= 256 {
		kind := binary.BigEndian.Uint16(raw[6:])
		tick := binary.BigEndian.Uint64(raw[16:])
		if edge == 'E' && kind == 8 && binary.BigEndian.Uint64(raw[88:]) == 2 || edge == 'F' && kind == 13 {
			start = tick
		}
		if start != 0 && (edge == 'E' && kind == 2 || edge == 'F' && kind == 14) {
			end = tick
			break
		}
		raw = raw[256:]
	}
	if start == 0 || end < start || n == 0 || d == 0 {
		return false
	}
	hi, lo := bits.Mul64(end-start, uint64(n))
	x, y := bits.Mul64(ms*1000000, uint64(d))
	return hi > x || hi == x && lo >= y
}

// Only the offline replay build substitutes simulated custody assumptions.
// Linked waiter exclusion remains unapproved for both native configurations.
const synthetic = true
const linkedWaiterReviewed = false

func verify(id, state string, files *snapshot) bool {
	read := read
	if files != nil {
		read = func(name string, n int) []byte {
			for i, key := range names {
				if name == key {
					b := files[i].data
					require(len(b) == n)
					return b
				}
			}
			panic("unknown slot")
		}
	}
	c := attemptContext{Fixture: fixture, Supervisor: supervisor}
	require(binary.Read(bytes.NewReader(fixed[:]), binary.BigEndian, &c.Bindings) == nil)
	var edge byte
	var delay uint64
	if id != "normal" && id != "cancel" {
		var k, s byte
		var ms uint64
		n, err := fmt.Sscanf(id, "%d-%c-%d", &k, &s, &ms)
		require(n == 3 && err == nil && id == fmt.Sprintf("%d-%c-%d", k, s, ms))
		if s == 'E' || s == 'F' {
			edge = s
			delay = ms
			require(k == 0 && (ms == 0 || ms == 800 || ms == 1200 || ms == 1600))
		} else {
			require(s >= 'A' && s <= 'D' && k != 0)
			c.Fault = storeFault{k, s - 'A' + 1, ms}
		}
	}
	origin := read("origin", 24)
	u32 := binary.BigEndian.Uint32
	u64 := binary.BigEndian.Uint64
	require(u64(origin[8:]) != 0)
	proof := read("supervision", 48)
	require(bytes.Equal(proof[4:20], origin[:16]))
	c.DefaultDisposition = proof[20] == 15
	c.ExclusiveWaiter = synthetic || linkedWaiterReviewed
	observed := read("observed", 81)
	var name [16]byte
	require(len(id) <= 16)
	copy(name[:], id)
	require(bytes.Equal(name[:], observed[:16]) && observed[80] <= 1)
	a := attemptCapture{Fixture: [32]byte(observed[16:48]), Supervisor: [32]byte(observed[48:80])}
	a.Lanes[0] = lane(read, "control", 32768, false, &a)
	a.Lanes[1] = lane(read, "worker", 1024, true, &a)
	h := read("harness", 256)
	a.Lanes[2] = h
	c.Numer = binary.BigEndian.Uint32(h[32:])
	c.Denom = binary.BigEndian.Uint32(h[36:])
	if edge != 0 {
		require(stall(a.Lanes[0], edge, delay, c.Numer, c.Denom))
	}
	a.Record = read("record", 395)
	v, err := checkAttempt(c, a)
	// Synthetic adverse cases assert the classification independently of admission.
	if synthetic && state == "classify" {
		fmt.Printf("classification=%d error=%v\n", v, err)
		return false
	}
	digest := sha256.Sum256(a.Record)
	require(len(a.Record) == 395 && bytes.Equal(digest[:], read("record.digest", 32)))
	raw := read("custody", 64)
	pid := u32(raw)
	start, last := u64(raw[4:]), u64(raw[12:])
	require(pid > 0 && pid <= 2147483647 && start > 0 && last >= start && last <= u64(h[16:]))
	require(u32(proof) == pid && bytes.Equal(proof[20:24], []byte{15, 1, 1, 1}))
	before, endpoint, shutdown, eof := u64(origin[16:]), u64(proof[24:]), u64(proof[32:]), u64(proof[40:])
	require(before > 0 && before <= start && before <= endpoint && endpoint == u64(a.Lanes[0][16:]))
	require(endpoint <= shutdown && shutdown <= eof && eof <= last && c.Numer > 0 && c.Denom > 0)
	// The terminal request write result must follow absence and precede
	// closing the request endpoint. A reply may still arrive during drain.
	absent, terminal := uint64(0), uint64(0)
	for p := a.Lanes[0]; len(p) >= 256; p = p[256:] {
		if p[7] == 10 {
			require(u32(p[160:]) != pid)
		}
		if p[7] == 25 {
			absent = u64(p[16:])
		}
		if absent != 0 && p[7] == 4 {
			terminal = u64(p[16:])
		}
	}
	require(absent >= endpoint && terminal >= absent && shutdown >= terminal)
	hi, lo := bits.Mul64(eof-shutdown, uint64(c.Numer))
	require(hi == 0 && lo <= 2000000000*uint64(c.Denom))
	for _, p := range a.Lanes[:2] {
		require(len(p) >= 256 && u64(p[len(p)-240:]) <= eof)
	}
	require(u32(raw[20:]) == pid && u32(raw[24:]) == 0 && u32(raw[28:]) == 0)
	require(bytes.Equal(raw[32:48], make([]byte, 16)) && u32(raw[60:]) == 0)
	if id == "cancel" {
		sent := u64(raw[48:])
		require(sent >= start && sent <= last && u32(raw[56:]) == 57)
		ingress := uint64(0)
		for p := a.Lanes[0]; len(p) >= 256; p = p[256:] {
			if p[7] == 12 {
				ingress = u64(p[16:])
			}
		}
		require(ingress >= sent && ingress <= last)
		high, low := bits.Mul64(sent-start, uint64(c.Numer))
		require(high > 0 || low >= 500000000*uint64(c.Denom))
	} else {
		require(bytes.Equal(raw[48:60], make([]byte, 12)))
	}
	return observed[80] == 1 && err == nil && v == absenceRecorded && state == "reaped" && (id == "cancel") == (len(a.Cancel) == 57)
}
GO
gofmt -w "$out/main.go" "$out/oracle.go"
python3 -I - "$out" <<'PY'
import sys,hashlib,re
from pathlib import Path
out=Path(sys.argv[1])
d=Path('deployment')
r=(d/'release.bin').read_bytes()
peer=(d/'peer.bin').read_bytes()
owner=(d/'owner.bin').read_bytes()
H=lambda x:hashlib.sha256(x).digest()
assert H(r[:255]+r[319:]).hex()=='0942f273cb7fb9ee5e66023e601ae70dbc3a1264c4125411e42c3684d69c932d'
assert H(owner[:4]+owner[36:]).hex()=='fba43fce79e2f6089865b13cc579614fb2ac51316a7d1d3b8f6ec60be171109a'
assert len(peer)==1541 and H(peer)==r[-32:] and peer[4:36]==H((d/'login.plist').read_bytes())
for i,f in enumerate(['job.plist','harness.entitlements','child.entitlements','custodian.entitlements']):
 assert H((d/f).read_bytes())==r[575+32*i:607+32*i]
fixed=Path('tests/vectors.bin').read_bytes()
assert fixed==bytes.fromhex(re.search(r'"(43353139[0-9a-f]+)"',Path('source/store/store_test.go').read_text())[1])[8:248]
assert owner[4:36]==H(r) and owner[68:84]==fixed[80:96] and owner[116:148]==H(owner[84:100]+fixed)
def tree(items):
 h=hashlib.sha256()
 for name,v in sorted(items.items()):
  k=name.encode("ascii")
  h.update(len(k).to_bytes(2,"big")+k+len(v).to_bytes(8,"big")+H(v))
 return h.digest()
excluded={"deployment/"+x+".bin" for x in ["release","owner","peer"]}
paths=list(Path(".").rglob("*"))
assert not any(p.is_symlink() for p in paths)
sources={str(p):p.read_bytes() for p in paths if p.is_file() and str(p) not in excluded}
assert len(sources)==35
closure={p.name:p.read_bytes() for p in out.glob("*.o")}
assert len(closure)==7
closure["oracle.go"]=(out/"oracle.go").read_bytes()
closure["main.go"]=(out/"main.go").read_bytes()
closure["flags"]=sources["scripts/build.sh"]
closure["peer.bin"]=peer
closure["vector"]=fixed
import subprocess
closure["tools"]=b"".join(subprocess.check_output(cmd.split()) for cmd in ["go version","clang -dumpversion","sw_vers -buildVersion","xcrun --show-sdk-version","xcodebuild -version"])
for inputs,pin in [(sources,r[255:287]),(closure,r[287:319])]:
 assert tree(inputs)==pin,"changed offline input or closure"
 for name in inputs:
  original=inputs[name]
  inputs[name]=original+b"!"
  assert tree(inputs)!=pin
  inputs[name]=original
  assert tree(inputs)==pin
print("PASSED source and generated closure pins and restoration",file=sys.stderr)
with (out/'fixed.go').open('w') as f:
 print("package main",file=f)
 for name,v in [('release',r),('owner',owner),('fixed',fixed),('policy',owner[148:]),('fixture',r[479:511]),('supervisor',r[447:479])]:
  print('var '+name+'=[...]byte{'+','.join(map(str,v))+'}',file=f)
PY
gofmt -w "$out"/*.go
CGO_ENABLED=1 CGO_CFLAGS="-I$PWD/inputs" CGO_LDFLAGS="$out/effects.a" go build -buildvcs=false -trimpath -o "$out/v2-replay" "$out/main.go" "$out/fixed.go" "$out/oracle.go"
echo "$out"
