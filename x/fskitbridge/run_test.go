//go:build darwin

package fskitbridge

import (
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/objc"
)

func TestMarshalArgv(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"nil", nil},
		{"empty", []string{}},
		{"single", []string{"/usr/local/bin/ext"}},
		{"multiple with empty string", []string{"ext", "", "--flag", "value with spaces"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cargs := marshalArgv(tt.args)
			if int(cargs.argc) != len(tt.args) {
				t.Fatalf("argc = %d, want %d", cargs.argc, len(tt.args))
			}
			if len(cargs.ptrs) != len(tt.args)+1 {
				t.Fatalf("len(ptrs) = %d, want %d", len(cargs.ptrs), len(tt.args)+1)
			}
			if cargs.argvPtr() == nil {
				t.Fatal("argvPtr() = nil, want non-nil")
			}
			if cargs.ptrs[len(tt.args)] != nil {
				t.Fatal("argv[argc] != nil, want NULL terminator")
			}

			rawPtrs := unsafe.Slice((**byte)(cargs.argvPtr()), len(tt.args)+1)
			for i, want := range tt.args {
				if rawPtrs[i] == nil {
					t.Fatalf("argv[%d] = nil, want non-nil", i)
				}
				if got := objc.GoString(rawPtrs[i]); got != want {
					t.Errorf("argv[%d] = %q, want %q", i, got, want)
				}
				buf := cargs.bufs[i]
				if len(buf) != len(want)+1 || buf[len(want)] != 0 {
					t.Errorf("bufs[%d] not NUL-terminated: %q", i, buf)
				}
			}
			if rawPtrs[len(tt.args)] != nil {
				t.Fatal("raw argv[argc] != nil, want NULL terminator")
			}
			runtime.KeepAlive(cargs)
		})
	}
}

func TestLookupNSExtensionMain(t *testing.T) {
	if err := loadExtensionFrameworks(); err != nil {
		t.Fatalf("loadExtensionFrameworks() error = %v", err)
	}
	sym, err := lookupNSExtensionMain()
	if err != nil {
		t.Fatalf("lookupNSExtensionMain() error = %v", err)
	}
	if sym == 0 {
		t.Fatal("lookupNSExtensionMain() = 0, want non-zero symbol address")
	}
}

// TestForeignCallGCSafety verifies that a blocking C call invoked through
// purego.RegisterFunc enters runtime.cgocall so a concurrent GC stop-the-world
// completes without deadlocking on the blocked OS thread.
func TestForeignCallGCSafety(t *testing.T) {
	sym, err := purego.Dlsym(purego.RTLD_DEFAULT, "usleep")
	if err != nil {
		t.Fatalf("dlsym usleep: %v", err)
	}
	var usleep func(uint32) int32
	purego.RegisterFunc(&usleep, sym)

	started := make(chan struct{})
	done := make(chan int32, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		close(started)
		done <- usleep(150_000) // 150ms
	}()

	<-started
	time.Sleep(15 * time.Millisecond)

	gcDone := make(chan struct{})
	go func() {
		for range 3 {
			runtime.GC()
		}
		close(gcDone)
	}()

	select {
	case <-gcDone:
	case <-time.After(3 * time.Second):
		t.Fatal("runtime.GC() deadlocked while foreign call was blocked in C")
	}

	select {
	case ret := <-done:
		if ret != 0 {
			t.Fatalf("usleep returned %d, want 0", ret)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("foreign call did not complete")
	}
}
