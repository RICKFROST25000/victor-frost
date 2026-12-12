// Place this file at <MasterDnsVPN source>/cmd/masterlib/main.go
// It must live inside the module because it imports internal/ packages.
//
// C API (arg shapes confirmed from the v7a libsixbridge.so disassembly;
// the meaning of each argument and the return codes are inferred):
//
//	int   MasterStart(int id, const char *configJSONBase64);
//	void  MasterStop(int id);
//	int   MasterRunning(int id);
//	int   MasterResponding(int id);
//	char *MasterError(int id);   // free with MasterFree
//	void  MasterFree(char *p);
package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"context"
	"fmt"
	"sync"
	"unsafe"

	"masterdnsvpn-go/internal/client"
	"masterdnsvpn-go/internal/config"
)

type instance struct {
	app     *client.Client
	cancel  context.CancelFunc
	done    chan struct{}
	mu      sync.Mutex
	lastErr string
}

func (i *instance) setErr(s string) { i.mu.Lock(); i.lastErr = s; i.mu.Unlock() }
func (i *instance) getErr() string  { i.mu.Lock(); defer i.mu.Unlock(); return i.lastErr }

var (
	regMu     sync.Mutex
	instances = map[int32]*instance{}
)

func get(id int32) *instance {
	regMu.Lock()
	defer regMu.Unlock()
	return instances[id]
}

func alive(i *instance) bool {
	if i == nil {
		return false
	}
	select {
	case <-i.done:
		return false
	default:
		return true
	}
}

//export MasterStart
func MasterStart(id C.int, cfg *C.char) C.int {
	if cfg == nil {
		return -2
	}
	key := int32(id)

	regMu.Lock()
	if old := instances[key]; alive(old) {
		regMu.Unlock()
		return -3 // already running
	}
	regMu.Unlock()

	parsed, err := config.LoadClientConfigFromJSONBase64(C.GoString(cfg))
	if err != nil {
		rememberFailure(key, fmt.Sprintf("config: %v", err))
		return -4
	}
	app, err := client.BootstrapLoadedConfig(parsed, "")
	if err != nil {
		rememberFailure(key, fmt.Sprintf("bootstrap: %v", err))
		return -5
	}

	ctx, cancel := context.WithCancel(context.Background())
	inst := &instance{app: app, cancel: cancel, done: make(chan struct{})}
	regMu.Lock()
	instances[key] = inst
	regMu.Unlock()

	go func() {
		defer close(inst.done)
		defer func() {
			if r := recover(); r != nil {
				inst.setErr(fmt.Sprintf("panic: %v", r))
			}
		}()
		if err := app.Run(ctx); err != nil {
			inst.setErr(err.Error())
		}
	}()
	return 0
}

func rememberFailure(key int32, msg string) {
	inst := &instance{done: make(chan struct{}), lastErr: msg}
	close(inst.done)
	regMu.Lock()
	instances[key] = inst
	regMu.Unlock()
}

//export MasterStop
func MasterStop(id C.int) {
	if inst := get(int32(id)); inst != nil && inst.cancel != nil {
		inst.cancel()
	}
}

//export MasterRunning
func MasterRunning(id C.int) C.int {
	if alive(get(int32(id))) {
		return 1
	}
	return 0
}

//export MasterResponding
func MasterResponding(id C.int) C.int {
	inst := get(int32(id))
	if alive(inst) && inst.app != nil && inst.app.SessionReady() {
		return 1
	}
	return 0
}

//export MasterError
func MasterError(id C.int) *C.char {
	inst := get(int32(id))
	if inst == nil {
		return nil
	}
	return C.CString(inst.getErr())
}

//export MasterFree
func MasterFree(p *C.char) {
	if p != nil {
		C.free(unsafe.Pointer(p))
	}
}

func main() {}
