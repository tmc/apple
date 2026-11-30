//go:build darwin

package fskitbridge

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/objc"
)

var extensionFrameworks = []string{
	"/System/Library/Frameworks/Foundation.framework/Foundation",
	"/System/Library/Frameworks/ExtensionFoundation.framework/ExtensionFoundation",
	"/System/Library/Frameworks/FSKit.framework/FSKit",
}

// RunExtension loads the FSKit extension frameworks, registers the Server for
// cfg, and hands control to NSExtensionMain on the current OS thread.
//
// RunExtension is intended to be called from main in a pure-Go FSKit
// extension binary (CGO_ENABLED=0). NSExtensionMain normally runs the
// extension run loop and exits the process without returning.
func RunExtension(cfg ServerConfig) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := loadExtensionFrameworks(); err != nil {
		return err
	}

	var (
		srv *Server
		err error
	)
	objc.AutoreleasePool(func() {
		srv, err = NewServer(cfg)
	})
	if err != nil {
		return fmt.Errorf("fskitbridge: new server: %w", err)
	}

	sym, err := lookupNSExtensionMain()
	if err != nil {
		return err
	}

	cargs := marshalArgv(os.Args)
	var nsExtensionMain func(argc int32, argv unsafe.Pointer) int32
	purego.RegisterFunc(&nsExtensionMain, sym)

	code := nsExtensionMain(cargs.argc, cargs.argvPtr())
	runtime.KeepAlive(cargs)
	runtime.KeepAlive(srv)
	if code != 0 {
		return fmt.Errorf("fskitbridge: NSExtensionMain returned %d", code)
	}
	return nil
}

func loadExtensionFrameworks() error {
	for _, path := range extensionFrameworks {
		if _, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return fmt.Errorf("fskitbridge: dlopen %s: %w", path, err)
		}
	}
	return nil
}

func lookupNSExtensionMain() (uintptr, error) {
	sym, err := purego.Dlsym(purego.RTLD_DEFAULT, "NSExtensionMain")
	if err != nil {
		return 0, fmt.Errorf("fskitbridge: dlsym NSExtensionMain: %w", err)
	}
	if sym == 0 {
		return 0, errors.New("fskitbridge: dlsym NSExtensionMain: symbol address is zero")
	}
	return sym, nil
}

// cArgv holds a NUL-terminated C argv array backed by Go memory.
// Callers must pass the *cArgv to runtime.KeepAlive across any foreign call
// that reads argvPtr.
type cArgv struct {
	argc int32
	ptrs []*byte
	bufs [][]byte
}

func marshalArgv(args []string) *cArgv {
	ptrs := make([]*byte, len(args)+1)
	bufs := make([][]byte, len(args))
	for i, arg := range args {
		buf := make([]byte, len(arg)+1)
		copy(buf, arg)
		bufs[i] = buf
		ptrs[i] = &buf[0]
	}
	return &cArgv{
		argc: int32(len(args)),
		ptrs: ptrs,
		bufs: bufs,
	}
}

func (a *cArgv) argvPtr() unsafe.Pointer {
	return unsafe.Pointer(&a.ptrs[0])
}
