//go:build darwin

package ocr

import (
	"os"
	"os/exec"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/vision"
)

// TestRecognitionRetryUsesFreshObjects forces a failed first attempt and checks
// the native objects used by the retry. Run the method replacement in a child
// process so other tests cannot observe it.
func TestRecognitionRetryUsesFreshObjects(t *testing.T) {
	if os.Getenv("APPLE_OCR_RETRY_TEST") != "1" {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestRecognitionRetryUsesFreshObjects$", "-test.v")
		cmd.Env = append(os.Environ(), "APPLE_OCR_RETRY_TEST=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("retry subprocess: %v\n%s", err, out)
		}
		return
	}
	var getMethod func(uintptr, uintptr) uintptr
	var getImplementation func(uintptr) uintptr
	var setImplementation func(uintptr, uintptr) uintptr
	for _, sym := range []struct {
		name string
		fn   any
	}{
		{"class_getInstanceMethod", &getMethod}, {"method_getImplementation", &getImplementation}, {"method_setImplementation", &setImplementation},
	} {
		addr, err := purego.Dlsym(purego.RTLD_DEFAULT, sym.name)
		if err != nil {
			t.Fatal(err)
		}
		purego.RegisterFunc(sym.fn, addr)
	}
	method := getMethod(uintptr(objc.GetClass("VNImageRequestHandler")), uintptr(objc.Sel("performRequests:error:")))
	if method == 0 {
		t.Fatal("Vision request method unavailable")
	}
	type attempt struct {
		handler, request objc.ID
		level            vision.VNRequestTextRecognitionLevel
	}
	var attempts []attempt
	defer func() {
		for _, a := range attempts {
			objc.Send[objc.ID](a.request, objc.Sel("release"))
			objc.Send[objc.ID](a.handler, objc.Sel("release"))
		}
	}()
	callback := purego.NewCallback(func(handler, selector, requests uintptr, errorOut unsafe.Pointer) bool {
		request := objc.Send[objc.ID](objc.ID(requests), objc.Sel("objectAtIndex:"), uintptr(0))
		// Retain both attempts until comparison so allocator address reuse cannot
		// make distinct objects look identical.
		objc.Send[objc.ID](objc.ID(handler), objc.Sel("retain"))
		objc.Send[objc.ID](request, objc.Sel("retain"))
		attempts = append(attempts, attempt{objc.ID(handler), request, vision.VNRequestTextRecognitionLevel(objc.Send[int64](request, objc.Sel("recognitionLevel")))})
		if errorOut != nil {
			*(*uintptr)(errorOut) = 0
		}
		return len(attempts) > 1
	})
	original := getImplementation(method)
	setImplementation(method, callback)
	defer setImplementation(method, original)
	if _, err := NewService(false).RecognizeText(renderText(t, "Retry")); err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 2 {
		t.Fatalf("attempts = %d, want 2", len(attempts))
	}
	if attempts[0].level != vision.VNRequestTextRecognitionLevelAccurate || attempts[1].level != vision.VNRequestTextRecognitionLevelFast {
		t.Fatalf("recognition levels = %v, %v", attempts[0].level, attempts[1].level)
	}
	if attempts[0].handler == attempts[1].handler {
		t.Error("retry reused the failed handler")
	}
	if attempts[0].request == attempts[1].request {
		t.Error("retry reused the failed request")
	}
}
