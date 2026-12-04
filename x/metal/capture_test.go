//go:build darwin

package metal_test

import (
	"os"
	"path/filepath"
	"testing"

	apple "github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal"
)

func TestStartCaptureValidation(t *testing.T) {
	if _, err := metal.StartCapture(nil, "/tmp/test.gputrace"); err == nil {
		t.Fatal("StartCapture(nil, ...) succeeded")
	}
	if _, err := metal.StartCapture(apple.MTLDeviceObject{}, "/tmp/test.gputrace"); err == nil {
		t.Fatal("StartCapture(zero ID, ...) succeeded")
	}

	var nilSession *metal.CaptureSession
	if err := nilSession.Close(); err != nil {
		t.Fatalf("nil CaptureSession.Close: %v", err)
	}

	dev, err := metal.NewDevice()
	if err != nil {
		t.Skipf("Metal device unavailable: %v", err)
	}
	defer dev.Close()

	if _, err := metal.StartCapture(dev.Raw(), ""); err == nil {
		t.Fatal("StartCapture with empty outputPath succeeded")
	}

	outPath := filepath.Join(t.TempDir(), "test.gputrace")
	session, err := metal.StartCapture(dev.Raw(), outPath)
	if os.Getenv("MTL_CAPTURE_ENABLED") != "1" {
		if err == nil {
			_ = session.Close()
			t.Fatal("StartCapture succeeded without MTL_CAPTURE_ENABLED=1")
		}
		return
	}
	if err != nil {
		t.Fatalf("StartCapture with MTL_CAPTURE_ENABLED=1: %v", err)
	}
	if err := session.Close(); err != nil {
		t.Fatalf("CaptureSession.Close: %v", err)
	}
	if err := session.Close(); err != nil {
		t.Fatalf("second CaptureSession.Close: %v", err)
	}
}
