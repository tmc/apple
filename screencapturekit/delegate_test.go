//go:build darwin

package screencapturekit

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/coremedia"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

var objcGetClassList func(buffer uintptr, count int32) int32

func runtimeClassCount(t *testing.T) int {
	t.Helper()
	if objcGetClassList == nil {
		lib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_GLOBAL)
		if err != nil {
			t.Fatal(err)
		}
		purego.RegisterLibFunc(&objcGetClassList, lib, "objc_getClassList")
	}
	return int(objcGetClassList(0, 0))
}

var outputSel = objc.Sel("stream:didOutputSampleBuffer:ofType:")

// TestNewSCStreamOutputMany constructs more delegates than purego has
// callback slots. A constructor that registers a class and callbacks per call
// panics partway through; one that shares them registers nothing after the
// first call.
func TestNewSCStreamOutputMany(t *testing.T) {
	const count = 10000
	var got atomic.Int64
	first := NewSCStreamOutput(SCStreamOutputConfig{
		StreamDidOutputSampleBufferOfType: func(SCStream, coremedia.CMSampleBufferRef, SCStreamOutputType) {},
	})
	defer first.Release()
	classes := runtimeClassCount(t)

	for i := range count {
		out := NewSCStreamOutput(SCStreamOutputConfig{
			StreamDidOutputSampleBufferOfType: func(_ SCStream, _ coremedia.CMSampleBufferRef, typ SCStreamOutputType) {
				got.Store(int64(i)<<8 | int64(typ))
			},
		})
		objc.Send[struct{}](out.ID, outputSel, objc.ID(0), coremedia.CMSampleBufferRef(0), SCStreamOutputTypeAudio)
		if want := int64(i)<<8 | int64(SCStreamOutputTypeAudio); got.Load() != want {
			t.Fatalf("delegate #%d delivered %#x, want %#x", i, got.Load(), want)
		}
		out.Release()
	}

	if got := runtimeClassCount(t); got != classes {
		t.Errorf("runtime classes = %d after %d delegates, want %d", got, count, classes)
	}
}

// TestNewSCStreamOutputRouting checks that two delegates sharing a class each
// call their own config.
func TestNewSCStreamOutputRouting(t *testing.T) {
	var a, b []SCStreamOutputType
	outA := NewSCStreamOutput(SCStreamOutputConfig{
		StreamDidOutputSampleBufferOfType: func(_ SCStream, _ coremedia.CMSampleBufferRef, typ SCStreamOutputType) {
			a = append(a, typ)
		},
	})
	defer outA.Release()
	outB := NewSCStreamOutput(SCStreamOutputConfig{
		StreamDidOutputSampleBufferOfType: func(_ SCStream, _ coremedia.CMSampleBufferRef, typ SCStreamOutputType) {
			b = append(b, typ)
		},
	})
	defer outB.Release()

	objc.Send[struct{}](outA.ID, outputSel, objc.ID(0), coremedia.CMSampleBufferRef(0), SCStreamOutputTypeScreen)
	objc.Send[struct{}](outB.ID, outputSel, objc.ID(0), coremedia.CMSampleBufferRef(0), SCStreamOutputTypeAudio)
	objc.Send[struct{}](outB.ID, outputSel, objc.ID(0), coremedia.CMSampleBufferRef(0), SCStreamOutputTypeMicrophone)

	if len(a) != 1 || a[0] != SCStreamOutputTypeScreen {
		t.Errorf("a received %v, want [%v]", a, SCStreamOutputTypeScreen)
	}
	if len(b) != 2 || b[0] != SCStreamOutputTypeAudio || b[1] != SCStreamOutputTypeMicrophone {
		t.Errorf("b received %v, want [%v %v]", b, SCStreamOutputTypeAudio, SCStreamOutputTypeMicrophone)
	}
}

// TestNewSCStreamDelegateMethodSet checks that a delegate responds only to the
// methods its config sets.
func TestNewSCStreamDelegateMethodSet(t *testing.T) {
	d := NewSCStreamDelegate(SCStreamDelegateConfig{
		StreamDidStopWithError: func(SCStream, foundation.NSError) {},
	})
	defer d.Release()
	if !objc.RespondsToSelector(d.ID, objc.Sel("stream:didStopWithError:")) {
		t.Error("delegate does not respond to the method its config sets")
	}
	if objc.RespondsToSelector(d.ID, objc.Sel("outputVideoEffectDidStartForStream:")) {
		t.Error("delegate responds to a method its config leaves nil")
	}
}

// TestNewSCStreamOutputReleasesConfig checks that deallocating a delegate
// drops its config, and with it everything the callbacks captured.
func TestNewSCStreamOutputReleasesConfig(t *testing.T) {
	var collected atomic.Bool
	func() {
		captured := new([16]int)
		runtime.AddCleanup(captured, func(struct{}) { collected.Store(true) }, struct{}{})
		out := NewSCStreamOutput(SCStreamOutputConfig{
			StreamDidOutputSampleBufferOfType: func(SCStream, coremedia.CMSampleBufferRef, SCStreamOutputType) {
				captured[0]++
			},
		})
		objc.Send[struct{}](out.ID, outputSel, objc.ID(0), coremedia.CMSampleBufferRef(0), SCStreamOutputTypeScreen)
		out.Release()
	}()

	deadline := time.Now().Add(5 * time.Second)
	for !collected.Load() && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	if !collected.Load() {
		t.Fatal("config of a deallocated delegate was never collected")
	}
}
