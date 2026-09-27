//go:build darwin

package corevideo

import (
	"errors"
	"strings"
	"testing"
)

// TestTryMissingSymbol resolves a symbol that does not exist through the
// package's own registerFunc, as init does for an older macOS, and checks
// that the Try wrapper reports it as an error and the plain wrapper panics.
func TestTryMissingSymbol(t *testing.T) {
	fn, fnErr := _cVPixelBufferGetWidth, _cVPixelBufferGetWidthErr
	defer func() { _cVPixelBufferGetWidth, _cVPixelBufferGetWidthErr = fn, fnErr }()

	const missing = "CVPixelBufferGetWidthDoesNotExist"
	_cVPixelBufferGetWidth = nil
	registerFunc(&_cVPixelBufferGetWidth, &_cVPixelBufferGetWidthErr, frameworkHandle, missing, "99.0")
	if _cVPixelBufferGetWidth != nil {
		t.Fatalf("registerFunc resolved %s", missing)
	}

	width, err := TryCVPixelBufferGetWidth(0)
	var unavailable *unavailableSymbolError
	if width != 0 || !errors.As(err, &unavailable) || !strings.Contains(err.Error(), missing) {
		t.Fatalf("TryCVPixelBufferGetWidth = %d, %v; want 0 and an unavailable-symbol error", width, err)
	}

	defer func() {
		if r := recover(); r != err {
			t.Fatalf("CVPixelBufferGetWidth panicked with %v, want %v", r, err)
		}
	}()
	CVPixelBufferGetWidth(0)
	t.Fatal("CVPixelBufferGetWidth did not panic")
}
