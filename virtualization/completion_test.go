//go:build darwin

package virtualization

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
	"weak"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

var completionClassID atomic.Uint64

// The receiver copies each completion block and returns immediately. The
// test then owns the copy and can complete the operation without a guest.
func TestCompletionBlocks(t *testing.T) {
	name := fmt.Sprintf("VZTestCompletion%d", completionClassID.Add(1))
	class, err := objc.RegisterClass(name, objc.GetClass("NSObject"), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	blocks := make(chan objc.Block, 1)
	copyBlock := func(b objc.ID) { blocks <- objc.Block(b).Copy() }
	one := objc.NewIMP(func(_ objc.ID, _ objc.SEL, b objc.ID) { copyBlock(b) })
	two := objc.NewIMP(func(_ objc.ID, _ objc.SEL, _ objc.ID, b objc.ID) { copyBlock(b) })
	port := objc.NewIMP(func(_ objc.ID, _ objc.SEL, _ uint32, b objc.ID) { copyBlock(b) })
	add := func(c objc.Class, sel string, imp objc.IMP, encoding string) {
		t.Helper()
		if !objc.AddMethod(c, objc.Sel(sel), imp, encoding) {
			t.Fatalf("add %s", sel)
		}
	}
	for _, sel := range []string{
		"startWithCompletionHandler:",
		"stopWithCompletionHandler:",
		"pauseWithCompletionHandler:",
		"resumeWithCompletionHandler:",
		"installWithCompletionHandler:",
	} {
		add(class, sel, one, "v@:@?")
	}
	for _, sel := range []string{
		"startWithOptions:completionHandler:",
		"saveMachineStateToURL:completionHandler:",
		"restoreMachineStateFromURL:completionHandler:",
		"attachDevice:completionHandler:",
		"detachDevice:completionHandler:",
	} {
		add(class, sel, two, "v@:@@?")
	}
	add(class, "connectToPort:completionHandler:", port, "v@:I@?")
	meta := objc.ID(class).Class()
	add(meta, "installRosettaWithCompletionHandler:", one, "v@:@?")
	add(meta, "fetchLatestSupportedWithCompletionHandler:", one, "v@:@?")
	add(meta, "loadFileURL:completionHandler:", two, "v@:@@?")

	id := objc.Send[objc.ID](objc.ID(class), objc.Sel("new"))
	if id == 0 {
		t.Fatal("could not create receiver")
	}
	defer objc.Send[struct{}](id, objc.Sel("release"))
	vm := VZVirtualMachineFromID(id)
	usb := VZUSBControllerFromID(id)
	sock := VZVirtioSocketDeviceFromID(id)
	images := VZMacOSRestoreImageClass{class: class}
	rosetta := VZLinuxRosettaDirectoryShareClass{class: class}
	for _, tt := range []struct {
		name   string
		call   func(ErrorHandler)
		result bool
	}{
		{"start", vm.StartWithCompletionHandler, false},
		{"startWithOptions", func(h ErrorHandler) {
			vm.StartWithOptionsCompletionHandler(&VZVirtualMachineStartOptions{}, h)
		}, false},
		{"stop", vm.StopWithCompletionHandler, false},
		{"pause", vm.PauseWithCompletionHandler, false},
		{"resume", vm.ResumeWithCompletionHandler, false},
		{"save", func(h ErrorHandler) { vm.SaveMachineStateToURLCompletionHandler(foundation.NSURL{}, h) }, false},
		{"restore", func(h ErrorHandler) { vm.RestoreMachineStateFromURLCompletionHandler(foundation.NSURL{}, h) }, false},
		{"attach", func(h ErrorHandler) { usb.AttachDeviceCompletionHandler(VZUSBDeviceObject{}, h) }, false},
		{"detach", func(h ErrorHandler) { usb.DetachDeviceCompletionHandler(VZUSBDeviceObject{}, h) }, false},
		{"install", VZMacOSInstallerFromID(id).InstallWithCompletionHandler, false},
		{"rosetta", rosetta.InstallRosettaWithCompletionHandler, false},
		{"fetchImage", func(h ErrorHandler) {
			images.FetchLatestSupportedWithCompletionHandler(func(_ *VZMacOSRestoreImage, err error) { h(err) })
		}, true},
		{"loadImage", func(h ErrorHandler) {
			images.LoadFileURLCompletionHandler(foundation.NSURL{}, func(_ *VZMacOSRestoreImage, err error) { h(err) })
		}, true},
		{"connect", func(h ErrorHandler) {
			sock.ConnectToPortCompletionHandler(2, func(_ *VZVirtioSocketConnection, err error) { h(err) })
		}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			called := make(chan error, 1)
			capture := submitCompletion(tt.call, called)
			select {
			case b := <-blocks:
				if tt.result {
					b.Invoke(objc.ID(0), objc.ID(0))
				} else {
					b.Invoke(objc.ID(0))
				}
				b.Release()
			default:
				t.Fatal("missing copied block")
			}
			select {
			case err := <-called:
				if err != nil {
					t.Fatal(err)
				}
			default:
				t.Fatal("completion did not run")
			}
			for range 3 {
				runtime.GC()
			}
			if capture.Value() != nil {
				t.Error("completion still reachable after releasing the copy")
			}
		})
	}

	// Cancel only after the receiver has copied the completion. Deliver
	// the result after the synchronous wrapper has returned.
	cancelCall := func(t *testing.T, call func(context.Context) error) objc.Block {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- call(ctx) }()
		select {
		case b := <-blocks:
			t.Cleanup(b.Release)
			cancel()
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("call returned %v, want context.Canceled", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("call did not return after cancellation")
			}
			return b
		case <-ctx.Done():
			t.Fatalf("waiting for copied block: %v", ctx.Err())
			return 0
		}
	}
	refs := func(id objc.ID) int { return objc.Send[int](id, objc.Sel("retainCount")) }
	t.Run("lateResult", func(t *testing.T) {
		b := cancelCall(t, func(ctx context.Context) error {
			_, err := sock.ConnectToPort(ctx, 2)
			return err
		})
		before := refs(id)
		b.Invoke(id, objc.ID(0))
		if n := refs(id) - before; n != 0 {
			t.Errorf("late connection gained %d references, want 0", n)
		}
	})
	t.Run("lateError", func(t *testing.T) {
		b := cancelCall(t, vm.Start)
		late := foundation.NewNSErrorWithDomainCodeUserInfo("virtualization.test", 1, foundation.NSDictionary{})
		defer late.Release()
		before := refs(late.ID)
		b.Invoke(late.ID)
		if n := refs(late.ID) - before; n != 0 {
			t.Errorf("late error gained %d references, want 0", n)
		}
	})
}

// Use a separate allocation large enough to avoid the tiny allocator.
func submitCompletion(call func(ErrorHandler), called chan error) weak.Pointer[[64]byte] {
	p := new([64]byte)
	call(func(err error) {
		called <- err
		runtime.KeepAlive(p)
	})
	return weak.Make(p)
}
