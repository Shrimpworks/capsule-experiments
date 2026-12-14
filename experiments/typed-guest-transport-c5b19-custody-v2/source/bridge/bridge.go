//go:build c519archive

// Build with -buildmode=c-archive. Link exactly once with protocol.c.
package main

/*
#cgo CFLAGS: -I${SRCDIR}/../../inputs
#include "bridge.h"
*/
import "C"
import (
	"capsule.experiments/c5b19/source/store"
	"sync"
	"unsafe"
)

type effects struct{}

func (effects) Lock() bool             { return C.c519_owner() == 1 }
func (effects) Create() bool           { return C.c519_create() == 1 }
func (effects) Write(r [395]byte) bool { return C.c519_put((*C.uint8_t)(unsafe.Pointer(&r[0]))) == 1 }
func (effects) Sync() bool             { return C.c519_sync() == 1 }
func (effects) Close() bool            { return C.c519_close() == 1 }
func (effects) Rename() bool           { return C.c519_rename() == 1 }
func (effects) SyncDir() bool          { return C.c519_syncdir() == 1 }
func (effects) Edge(k, s byte) bool    { return C.c519_edge(C.uint8_t(k), C.uint8_t(s)) == 1 }

var once sync.Once
var worker *store.Worker

//export BridgeApply
func BridgeApply(in *C.Request, out *C.Reply) C.int {
	if in == nil || out == nil {
		return 0
	}
	b := C.c519_context()
	if b == nil {
		return 0
	}
	once.Do(func() { worker = store.New(*(*[240]byte)(unsafe.Pointer(b)), effects{}) })
	frame := *(*[397]byte)(unsafe.Pointer(in))
	reply, ok := worker.Apply(frame[:])
	*(*[98]byte)(unsafe.Pointer(out)) = reply
	if !ok {
		return 0
	}
	return 1
}
func main() {}
