//go:build darwin

package metal

import (
	"errors"
	"fmt"
	"sync"

	"github.com/tmc/apple/foundation"
	apple "github.com/tmc/apple/metal"
)

var captureMu sync.Mutex

// CaptureSession tracks an active programmatic Metal GPU trace capture.
// The zero value is not usable; start a session with [StartCapture] and stop
// it with [CaptureSession.Close].
type CaptureSession struct {
	mgr        apple.MTLCaptureManager
	outputPath string
	closeOnce  sync.Once
}

// StartCapture initiates programmatic capture of Metal GPU workloads on dev to
// a .gputrace directory at outputPath.
//
// Metal only inserts the capture layer when the process starts with
// MTL_CAPTURE_ENABLED=1 in its environment; without it StartCapture reports
// that the capture layer is not enabled. Only one capture session may be active
// per process at a time.
func StartCapture(dev apple.MTLDevice, outputPath string) (*CaptureSession, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, errors.New("metal: nil or uninitialized Metal device")
	}
	if outputPath == "" {
		return nil, errors.New("metal: empty capture output path")
	}

	captureMu.Lock()
	defer captureMu.Unlock()

	mgr := apple.GetMTLCaptureManagerClass().SharedCaptureManager()
	if mgr.GetID() == 0 {
		return nil, errors.New("metal: MTLCaptureManager unavailable")
	}
	if mgr.IsCapturing() {
		return nil, errors.New("metal: capture already in progress")
	}

	desc := apple.NewMTLCaptureDescriptor()
	if desc.GetID() == 0 {
		return nil, errors.New("metal: allocate MTLCaptureDescriptor failed")
	}
	defer desc.Release()

	desc.SetCaptureObject(dev)
	desc.SetDestination(apple.MTLCaptureDestinationGPUTraceDocument)

	nsURL := foundation.NewURLFileURLWithPath(outputPath)
	if nsURL.GetID() == 0 {
		return nil, fmt.Errorf("metal: create NSURL for %q failed", outputPath)
	}
	defer nsURL.Release()
	desc.SetOutputURL(nsURL)

	ok, err := mgr.StartCaptureWithDescriptorError(desc)
	if err != nil {
		return nil, fmt.Errorf("metal: start capture: %w", err)
	}
	if !ok {
		return nil, errors.New("metal: start capture failed")
	}

	return &CaptureSession{
		mgr:        mgr,
		outputPath: outputPath,
	}, nil
}

// Close terminates the active GPU capture session and flushes the .gputrace
// archive to disk. It is idempotent and safe to call on a nil receiver.
func (cs *CaptureSession) Close() error {
	if cs == nil {
		return nil
	}
	cs.closeOnce.Do(func() {
		captureMu.Lock()
		defer captureMu.Unlock()
		if cs.mgr.GetID() != 0 && cs.mgr.IsCapturing() {
			cs.mgr.StopCapture()
		}
	})
	return nil
}
