//go:build darwin

package speech

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type darwinNativeBackend struct {
	mu          sync.Mutex
	isAvailable uintptr
	startSym    uintptr
	stopSym     uintptr
	cancelSym   uintptr
	pollSym     uintptr
	pollBuf     []byte
}

var (
	nativeOnce    sync.Once
	nativeBackend Backend
)

func loadNativeBackend() Backend {
	nativeOnce.Do(func() {
		nativeBackend = tryOpenDarwinBackend()
	})
	return nativeBackend
}

func candidateDylibPaths() []string {
	var paths []string
	if env := strings.TrimSpace(os.Getenv("PORTFOLIX_SPEECH_DYLIB")); env != "" {
		paths = append(paths, env)
	}
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		dir := filepath.Dir(exe)
		paths = append(paths,
			filepath.Join(dir, "..", "Frameworks", "libPortfolixSpeech.dylib"),
			filepath.Join(dir, "libPortfolixSpeech.dylib"),
		)
	}
	return paths
}

func tryOpenDarwinBackend() Backend {
	for _, p := range candidateDylibPaths() {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if b, err := openDarwinDylib(p); err == nil {
			return b
		}
	}
	return nil
}

func openDarwinDylib(path string) (Backend, error) {
	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	isAvail, err := purego.Dlsym(handle, "portfolix_speech_is_available")
	if err != nil {
		return nil, err
	}
	startSym, err := purego.Dlsym(handle, "portfolix_speech_start")
	if err != nil {
		return nil, err
	}
	stopSym, err := purego.Dlsym(handle, "portfolix_speech_stop")
	if err != nil {
		return nil, err
	}
	cancelSym, err := purego.Dlsym(handle, "portfolix_speech_cancel")
	if err != nil {
		return nil, err
	}
	pollSym, err := purego.Dlsym(handle, "portfolix_speech_poll")
	if err != nil {
		return nil, err
	}
	r, _, _ := purego.SyscallN(isAvail)
	if int32(r) == 0 {
		return nil, errors.New("speech dylib reported unavailable")
	}
	return &darwinNativeBackend{
		isAvailable: isAvail,
		startSym:    startSym,
		stopSym:     stopSym,
		cancelSym:   cancelSym,
		pollSym:     pollSym,
		pollBuf:     make([]byte, 4096),
	}, nil
}

func cStringBytes(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

func (b *darwinNativeBackend) Start(locale string, contextTerms []string) error {
	if strings.TrimSpace(locale) == "" {
		locale = "zh-CN"
	}
	locBytes := cStringBytes(locale)
	ctxBytes := cStringBytes(strings.Join(contextTerms, "\n"))
	b.mu.Lock()
	defer b.mu.Unlock()
	r, _, _ := purego.SyscallN(
		b.startSym,
		uintptr(unsafe.Pointer(&locBytes[0])),
		uintptr(unsafe.Pointer(&ctxBytes[0])),
	)
	runtime.KeepAlive(locBytes)
	runtime.KeepAlive(ctxBytes)
	if int32(r) == 0 {
		return errors.New("native speech start failed")
	}
	return nil
}

func (b *darwinNativeBackend) Stop() {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, _, _ = purego.SyscallN(b.stopSym)
}

func (b *darwinNativeBackend) Cancel() {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, _, _ = purego.SyscallN(b.cancelSym)
}

func (b *darwinNativeBackend) Poll() (Snapshot, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for attempt := 0; attempt < 2; attempt++ {
		if len(b.pollBuf) == 0 {
			b.pollBuf = make([]byte, 4096)
		}
		r, _, _ := purego.SyscallN(
			b.pollSym,
			uintptr(unsafe.Pointer(&b.pollBuf[0])),
			uintptr(int32(len(b.pollBuf))),
		)
		runtime.KeepAlive(b.pollBuf)
		n := int32(r)
		if n < 0 {
			need := int(-n) + 256
			if need > 1<<20 {
				return Snapshot{}, false
			}
			b.pollBuf = make([]byte, need)
			continue
		}
		if n == 0 {
			return Snapshot{}, false
		}
		var snap Snapshot
		if err := json.Unmarshal(b.pollBuf[:n], &snap); err != nil {
			return Snapshot{}, false
		}
		return snap, true
	}
	return Snapshot{}, false
}
