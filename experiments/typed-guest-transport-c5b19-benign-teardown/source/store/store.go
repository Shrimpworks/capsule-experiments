// Package store owns one cleanup-only history. It cannot apply a reply to
// control state. A worker result alone never authorizes a lifecycle action.
package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"sync"
)

var clocks = [24]byte{6: 3, 7: 232, 14: 3, 15: 232, 22: 4, 23: 176}

func validBindings(b [240]byte) bool {
	for _, group := range []struct {
		size    int
		offsets [5]int
	}{{16, [5]int{0, 80, 96, 112, 224}}, {32, [5]int{16, 48, 128, 160, 192}}} {
		for i, o := range group.offsets {
			v := b[o : o+group.size]
			if bytes.Equal(v, make([]byte, group.size)) {
				return false
			}
			for _, p := range group.offsets[:i] {
				if bytes.Equal(v, b[p:p+group.size]) {
					return false
				}
			}
		}
	}
	return true
}

func Cancel(raw []byte, b [240]byte) bool {
	return len(raw) == 57 && validBindings(b) && string(raw[:8]) == "C5CN\x01\x01\x009" && bytes.Equal(raw[8:56], b[80:128]) && raw[56] == 1
}

func obligation(b [240]byte) [32]byte {
	p := append([]byte("capsule.c5b19.obligation/v1\x00\x00\x01"), b[:]...)
	p = append(p, clocks[:]...)
	return sha256.Sum256(append(p, 7))
}

// Backend is private to the sole worker's publication path. Edge reports
// whether the preconfigured fault fired. Only site D suppresses delivery.
type Backend interface {
	Lock() bool
	Create() bool
	Write([395]byte) bool
	Sync() bool
	Close() bool
	Rename() bool
	SyncDir() bool
	Edge(kind, site byte) bool
}

type Worker struct {
	gate              sync.Mutex
	bindings          [240]byte
	disk              Backend
	generation        uint64
	runner            [32]byte
	operation         [16]byte
	confirmed, closed bool
}

func New(b [240]byte, d Backend) *Worker {
	return &Worker{bindings: b, disk: d, closed: !validBindings(b) || d == nil}
}

func (w *Worker) accepts(r [397]byte) bool {
	if string(r[:8]) != "C519\x01\x01\x01\x8d" || [240]byte(r[8:248]) != w.bindings || [32]byte(r[248:280]) != obligation(w.bindings) || [24]byte(r[373:]) != clocks || binary.BigEndian.Uint64(r[296:304]) != w.generation+1 {
		return false
	}
	id := [16]byte(r[280:296])
	prep := [16]byte(w.bindings[224:])
	if id == [16]byte{} || id == w.operation || r[305] != 1 {
		return false
	}
	if w.generation == 0 {
		return r[304] == 1 && id == prep && [68]byte(r[305:373]) == [68]byte{1}
	}
	if id == prep {
		return false
	}
	runner, absence := [32]byte(r[307:339]), [32]byte(r[339:371])
	switch r[304] {
	case 2:
		return w.generation == 1 && r[306] == 1 && runner != [32]byte{} && [34]byte(r[339:373]) == [34]byte{}
	case 3:
		if r[371] != 1 || r[372] < 1 || r[372] > 2 || absence == [32]byte{} || w.generation == 2 && absence != w.runner {
			return false
		}
		if w.confirmed {
			return r[306] == 1 && runner == w.runner
		}
		return r[306] == 0 && runner == [32]byte{}
	}
	return false
}

func record(r [397]byte) (a [395]byte) {
	copy(a[:], "C5R1\x00\x01")
	copy(a[6:], r[8:280])
	copy(a[278:], r[373:])
	copy(a[302:], r[296:304])
	copy(a[310:], r[280:296])
	copy(a[326:], r[304:373])
	return
}

const (
	confirmed     byte = 1
	failed        byte = 2
	indeterminate byte = 3
)

func (w *Worker) publish(k byte, a [395]byte) byte {
	d := w.disk
	if k == 1 && !d.Lock() {
		return failed
	}
	d.Edge(k, 1)
	if !d.Create() {
		return failed
	}
	ok := d.Write(a) && d.Sync()
	if !d.Close() || !ok || !d.Rename() {
		return failed
	}
	d.Edge(k, 2)
	if !d.SyncDir() {
		return indeterminate
	}
	d.Edge(k, 3)
	return confirmed
}

// Apply copies the entire submission before any storage effect. The worker
// rejects overlap rather than queueing, never retries and cannot reset.
func (w *Worker) Apply(raw []byte) (out [98]byte, send bool) {
	if !w.gate.TryLock() {
		return
	}
	defer w.gate.Unlock()
	if w.closed {
		return
	}
	w.closed = true
	if len(raw) != 397 {
		return
	}
	r := [397]byte(raw)
	if !w.accepts(r) {
		return
	}
	k := r[304]
	a := record(r)
	result := w.publish(k, a)
	if w.disk.Edge(k, 4) {
		return
	}
	w.generation++
	w.operation = [16]byte(r[280:296])
	if k == 2 {
		w.runner = [32]byte(r[307:339])
		w.confirmed = result == confirmed
	}
	w.closed = k == 3 || k == 1 && result != confirmed
	copy(out[:], "C519\x01\x02\x00\x62")
	copy(out[8:], r[280:305])
	digest := sha256.Sum256(r[8:])
	copy(out[33:], digest[:])
	out[65] = result
	if result == confirmed {
		digest = sha256.Sum256(a[:])
		copy(out[66:], digest[:])
	}
	return out, true
}
