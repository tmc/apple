//go:build darwin

package audiocodec

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/audiotoolbox"
	"github.com/tmc/apple/coreaudiotypes"
)

const (
	// statusNeedMoreData is a custom OSStatus returned by our input callback
	// when the caller's buffered input is exhausted for the current call.
	// Returning a non-zero status (rather than noErr with 0 packets) tells
	// AudioConverterFillComplexBuffer to pause without entering permanent EOF.
	statusNeedMoreData int32 = 'm'<<24 | 'o'<<16 | 'r'<<8 | 'e'

	maxCallbackSlots = 256
)

type fillComplexBufferFn func(
	converter audiotoolbox.AudioConverterRef,
	inputProc uintptr,
	userData uintptr,
	ioOutputDataPacketSize *uint32,
	outOutputData *coreaudiotypes.AudioBufferList,
	outPacketDescription *coreaudiotypes.AudioStreamPacketDescription,
) int32

type inputFeeder interface {
	supplyInput(
		ioNumberDataPackets *uint32,
		ioData *coreaudiotypes.AudioBufferList,
		outDataPacketDescription **coreaudiotypes.AudioStreamPacketDescription,
	) int32
}

type feederBox struct {
	feeder inputFeeder
}

var (
	converterInitOnce sync.Once
	converterInitErr  error
	fillComplexBuffer fillComplexBufferFn
	inputCallbackPtr  uintptr
	feederSlots       [maxCallbackSlots]atomic.Pointer[feederBox]
)

func initConverterBridge() error {
	converterInitOnce.Do(func() {
		lib, err := purego.Dlopen(
			"/System/Library/Frameworks/AudioToolbox.framework/AudioToolbox",
			purego.RTLD_NOW|purego.RTLD_GLOBAL,
		)
		if err != nil {
			converterInitErr = fmt.Errorf("audiocodec: open AudioToolbox: %w", err)
			return
		}
		purego.RegisterLibFunc(&fillComplexBuffer, lib, "AudioConverterFillComplexBuffer")
		inputCallbackPtr = purego.NewCallback(audioConverterInputCallback)
	})
	return converterInitErr
}

func registerFeeder(f inputFeeder) (uintptr, error) {
	box := &feederBox{feeder: f}
	for i := range feederSlots {
		if feederSlots[i].CompareAndSwap(nil, box) {
			return uintptr(i + 1), nil
		}
	}
	return 0, fmt.Errorf("audiocodec: too many concurrent converters (max %d)", maxCallbackSlots)
}

func unregisterFeeder(handle uintptr) {
	if handle == 0 || int(handle) > maxCallbackSlots {
		return
	}
	feederSlots[handle-1].Store(nil)
}

func lookupFeeder(handle uintptr) inputFeeder {
	if handle == 0 || int(handle) > maxCallbackSlots {
		return nil
	}
	box := feederSlots[handle-1].Load()
	if box == nil {
		return nil
	}
	return box.feeder
}

func audioConverterInputCallback(
	_ audiotoolbox.AudioConverterRef,
	ioNumberDataPackets *uint32,
	ioData unsafe.Pointer,
	outDataPacketDescription unsafe.Pointer,
	inUserData uintptr,
) int32 {
	f := lookupFeeder(inUserData)
	if f == nil || ioNumberDataPackets == nil || ioData == nil {
		if ioNumberDataPackets != nil {
			*ioNumberDataPackets = 0
		}
		return statusNeedMoreData
	}
	var outDesc **coreaudiotypes.AudioStreamPacketDescription
	if outDataPacketDescription != nil {
		outDesc = (**coreaudiotypes.AudioStreamPacketDescription)(outDataPacketDescription)
	}
	return f.supplyInput(ioNumberDataPackets, (*coreaudiotypes.AudioBufferList)(ioData), outDesc)
}

func formatOSStatus(op string, status int32) error {
	u := uint32(status)
	b0, b1, b2, b3 := byte(u>>24), byte(u>>16), byte(u>>8), byte(u)
	if isPrintableASCII(b0) && isPrintableASCII(b1) && isPrintableASCII(b2) && isPrintableASCII(b3) {
		return fmt.Errorf("audiocodec: %s failed: '%c%c%c%c' (%d)", op, b0, b1, b2, b3, status)
	}
	return fmt.Errorf("audiocodec: %s failed: OSStatus %d", op, status)
}

func isPrintableASCII(b byte) bool {
	return b >= 0x20 && b <= 0x7e
}
