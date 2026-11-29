//go:build darwin

package bnnsgraph

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	acceleratePath = "/System/Library/Frameworks/Accelerate.framework/Accelerate"
	libSystemPath  = "/usr/lib/libSystem.B.dylib"
)

type abiSyms struct {
	compileOptionsMakeDefault           uintptr
	compileOptionsDestroy               uintptr
	compileOptionsSetTargetSingleThread uintptr
	compileOptionsSetGenerateDebugInfo  uintptr
	compileOptionsSetOptimizationPref   uintptr
	compileOptionsSetOutputPath         uintptr

	compileFromFile  uintptr
	getFunctionCount uintptr
	getFunctionNames uintptr
	getInputCount    uintptr
	getOutputCount   uintptr
	getArgumentCount uintptr
	getInputNames    uintptr
	getOutputNames   uintptr
	getArgumentNames uintptr
	getArgumentPos   uintptr

	contextMake             uintptr
	contextDestroy          uintptr
	contextGetWorkspaceSize uintptr
	contextSetArgumentType  uintptr
	contextSetBatchSize     uintptr
	contextGetTensor        uintptr
	contextExecute          uintptr

	cFree   uintptr
	cMunmap uintptr
}

var (
	abiOnce sync.Once
	abi     abiSyms
	abiErr  error
)

func loadABI() (*abiSyms, error) {
	abiOnce.Do(func() {
		accel, err := purego.Dlopen(acceleratePath, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			abiErr = fmt.Errorf("bnnsgraph: dlopen Accelerate: %w", err)
			return
		}
		libSys, err := purego.Dlopen(libSystemPath, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			abiErr = fmt.Errorf("bnnsgraph: dlopen libSystem: %w", err)
			return
		}

		resolve := func(lib uintptr, names ...string) (uintptr, error) {
			var lastErr error
			for _, name := range names {
				sym, err := purego.Dlsym(lib, name)
				if err == nil {
					return sym, nil
				}
				lastErr = err
			}
			return 0, fmt.Errorf("bnnsgraph: resolve %v: %w", names, lastErr)
		}

		type entry struct {
			dst   *uintptr
			lib   uintptr
			names []string
		}
		entries := []entry{
			{&abi.compileOptionsMakeDefault, accel, []string{"BNNSGraphCompileOptionsMakeDefault"}},
			{&abi.compileOptionsDestroy, accel, []string{"BNNSGraphCompileOptionsDestroy"}},
			{&abi.compileOptionsSetTargetSingleThread, accel, []string{"BNNSGraphCompileOptionsSetTargetSingleThread"}},
			{&abi.compileOptionsSetGenerateDebugInfo, accel, []string{"BNNSGraphCompileOptionsSetGenerateDebugInfo"}},
			{&abi.compileOptionsSetOptimizationPref, accel, []string{"BNNSGraphCompileOptionsSetOptimizationPreference"}},
			{&abi.compileOptionsSetOutputPath, accel, []string{"BNNSGraphCompileOptionsSetOutputPath"}},

			// Headers redirect these via __asm__("_..._v2"); prefer _v2 with fallback.
			{&abi.compileFromFile, accel, []string{"BNNSGraphCompileFromFile_v2", "BNNSGraphCompileFromFile"}},
			{&abi.getFunctionCount, accel, []string{"BNNSGraphGetFunctionCount"}},
			{&abi.getFunctionNames, accel, []string{"BNNSGraphGetFunctionNames"}},
			{&abi.getInputCount, accel, []string{"BNNSGraphGetInputCount"}},
			{&abi.getOutputCount, accel, []string{"BNNSGraphGetOutputCount"}},
			{&abi.getArgumentCount, accel, []string{"BNNSGraphGetArgumentCount"}},
			{&abi.getInputNames, accel, []string{"BNNSGraphGetInputNames_v2", "BNNSGraphGetInputNames"}},
			{&abi.getOutputNames, accel, []string{"BNNSGraphGetOutputNames_v2", "BNNSGraphGetOutputNames"}},
			{&abi.getArgumentNames, accel, []string{"BNNSGraphGetArgumentNames"}},
			{&abi.getArgumentPos, accel, []string{"BNNSGraphGetArgumentPosition"}},

			{&abi.contextMake, accel, []string{"BNNSGraphContextMake"}},
			{&abi.contextDestroy, accel, []string{"BNNSGraphContextDestroy_v2", "BNNSGraphContextDestroy"}},
			{&abi.contextGetWorkspaceSize, accel, []string{"BNNSGraphContextGetWorkspaceSize_v2", "BNNSGraphContextGetWorkspaceSize"}},
			{&abi.contextSetArgumentType, accel, []string{"BNNSGraphContextSetArgumentType"}},
			{&abi.contextSetBatchSize, accel, []string{"BNNSGraphContextSetBatchSize_v2", "BNNSGraphContextSetBatchSize"}},
			{&abi.contextGetTensor, accel, []string{"BNNSGraphContextGetTensor"}},
			{&abi.contextExecute, accel, []string{"BNNSGraphContextExecute_v2", "BNNSGraphContextExecute"}},

			{&abi.cFree, libSys, []string{"free"}},
			{&abi.cMunmap, libSys, []string{"munmap"}},
		}

		for _, e := range entries {
			sym, err := resolve(e.lib, e.names...)
			if err != nil {
				abiErr = err
				return
			}
			*e.dst = sym
		}
	})
	if abiErr != nil {
		return nil, abiErr
	}
	return &abi, nil
}

// cStringBytes returns a NUL-terminated byte slice for s.
// If s is empty, it returns nil so callers pass NULL (0) to C.
func cStringBytes(s string) []byte {
	if s == "" {
		return nil
	}
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

func cStringPtr(b []byte) uintptr {
	if len(b) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&b[0]))
}

// goString copies a NUL-terminated C string at p into a Go string.
func goString(p *byte) string {
	if p == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}
