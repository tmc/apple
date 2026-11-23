package espresso

import (
	"unsafe"

	"github.com/tmc/apple/objc"
)

// EspressoBuffer mirrors the 168-byte C struct espresso_buffer_t used by
// Espresso C APIs (espresso_network_bind_buffer, espresso_buffer_get_size,
// etc.) and EspressoDataFrameTensorAttachment.
type EspressoBuffer struct {
	Data                 unsafe.Pointer
	Reserved             unsafe.Pointer
	Dim                  [4]uint64
	Stride               [4]uint64
	Width                uint64
	Height               uint64
	Channels             uint64
	BatchNumber          uint64
	SequenceLength       uint64
	StrideWidth          uint64
	StrideHeight         uint64
	StrideChannels       uint64
	StrideBatchNumber    uint64
	StrideSequenceLength uint64
	StorageType          int32
}

// Espresso_buffer_t is a type alias for [EspressoBuffer].
type Espresso_buffer_t = EspressoBuffer

// Storage type constants for [EspressoBuffer.StorageType] and
// [EspressoPlanAddNetwork] storage flags, matching _espresso_buffer_get_size.
const (
	EspressoStorageFP16  int32 = 0x10010 // 65552
	EspressoStorageFP32  int32 = 0x10020 // 65568
	EspressoStorageINT8  int32 = 0x20008 // 131080
	EspressoStorageINT32 int32 = 0x20020 // 131104
	EspressoStorageUINT8 int32 = 0x40008 // 262152
)

// EspressoErrorInfo mirrors the 16-byte C struct espresso_error_info_t
// returned by [EspressoPlanGetErrorInfo] in (x0, x1) on arm64.
type EspressoErrorInfo struct {
	PlanPhase   int32
	Status      int32
	Description *byte
}

// DescriptionString returns Description as a Go string, or "" if nil.
func (e EspressoErrorInfo) DescriptionString() string {
	if e.Description == nil {
		return ""
	}
	return objc.GoString(e.Description)
}

// Espresso::platform values defined by Espresso.framework on macOS arm64.
// On macOS 26.6.2 arm64, [EspressoCreateContext] returns a non-NULL context for
// [EspressoPlatformCPU] (0), [EspressoPlatformANE] (10007), and
// [EspressoPlatformGPU] / [EspressoPlatformMPSGraph] (50002), while
// [EspressoPlatformBNNS] (100), [EspressoPlatformMPS] (50000), and
// [EspressoPlatformE5RT] (90000) return a NULL context.
// [NewEspressoContextWithPlatform] additionally accepts 50000 on macOS 26.6.2.
const (
	EspressoPlatformCPU      int32 = 0
	EspressoPlatformBNNS     int32 = 100
	EspressoPlatformANE      int32 = 10007
	EspressoPlatformMPS      int32 = 50000
	EspressoPlatformGPU      int32 = 50002
	EspressoPlatformMPSGraph int32 = 50002
	EspressoPlatformE5RT     int32 = 90000
)
