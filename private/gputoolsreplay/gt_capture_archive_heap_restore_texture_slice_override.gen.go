// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureArchiveHeapRestoreTextureSliceOverride] class.
var (
	_GTCaptureArchiveHeapRestoreTextureSliceOverrideClass     GTCaptureArchiveHeapRestoreTextureSliceOverrideClass
	_GTCaptureArchiveHeapRestoreTextureSliceOverrideClassOnce sync.Once
)

func getGTCaptureArchiveHeapRestoreTextureSliceOverrideClass() GTCaptureArchiveHeapRestoreTextureSliceOverrideClass {
	_GTCaptureArchiveHeapRestoreTextureSliceOverrideClassOnce.Do(func() {
		_GTCaptureArchiveHeapRestoreTextureSliceOverrideClass = GTCaptureArchiveHeapRestoreTextureSliceOverrideClass{class: objc.GetClass("GTCaptureArchiveHeapRestoreTextureSliceOverride")}
	})
	return _GTCaptureArchiveHeapRestoreTextureSliceOverrideClass
}

// GetGTCaptureArchiveHeapRestoreTextureSliceOverrideClass returns the class object for GTCaptureArchiveHeapRestoreTextureSliceOverride.
func GetGTCaptureArchiveHeapRestoreTextureSliceOverrideClass() GTCaptureArchiveHeapRestoreTextureSliceOverrideClass {
	return getGTCaptureArchiveHeapRestoreTextureSliceOverrideClass()
}

type GTCaptureArchiveHeapRestoreTextureSliceOverrideClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureArchiveHeapRestoreTextureSliceOverrideClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureArchiveHeapRestoreTextureSliceOverrideClass) Alloc() GTCaptureArchiveHeapRestoreTextureSliceOverride {
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverride](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.BytesPerImage]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.SetBytesPerImage]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.BytesPerRow]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.SetBytesPerRow]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.EncodeWithCoder]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.FileSize]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.SetFileSize]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.Filename]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.SetFilename]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.Height]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.SetHeight]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.Width]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.SetWidth]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.InitWithCoder]
//   - [GTCaptureArchiveHeapRestoreTextureSliceOverride.InitWithFilenameFileSizeWidthHeightBytesPerRowBytesPerImage]
type GTCaptureArchiveHeapRestoreTextureSliceOverride struct {
	objectivec.Object
}

// GTCaptureArchiveHeapRestoreTextureSliceOverrideFromID constructs a [GTCaptureArchiveHeapRestoreTextureSliceOverride] from an objc.ID.
func GTCaptureArchiveHeapRestoreTextureSliceOverrideFromID(id objc.ID) GTCaptureArchiveHeapRestoreTextureSliceOverride {
	return GTCaptureArchiveHeapRestoreTextureSliceOverride{objectivec.Object{ID: id}}
}

// Ensure GTCaptureArchiveHeapRestoreTextureSliceOverride implements IGTCaptureArchiveHeapRestoreTextureSliceOverride.
var _ IGTCaptureArchiveHeapRestoreTextureSliceOverride = GTCaptureArchiveHeapRestoreTextureSliceOverride{}

// An interface definition for the [GTCaptureArchiveHeapRestoreTextureSliceOverride] class.
//
// # Methods
//
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.BytesPerImage]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.SetBytesPerImage]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.BytesPerRow]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.SetBytesPerRow]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.EncodeWithCoder]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.FileSize]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.SetFileSize]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.Filename]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.SetFilename]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.Height]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.SetHeight]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.Width]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.SetWidth]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.InitWithCoder]
//   - [IGTCaptureArchiveHeapRestoreTextureSliceOverride.InitWithFilenameFileSizeWidthHeightBytesPerRowBytesPerImage]
type IGTCaptureArchiveHeapRestoreTextureSliceOverride interface {
	objectivec.IObject

	// Topic: Methods

	BytesPerImage() uint64
	SetBytesPerImage(value uint64)
	BytesPerRow() uint64
	SetBytesPerRow(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	FileSize() uint64
	SetFileSize(value uint64)
	Filename() string
	SetFilename(value string)
	Height() uint64
	SetHeight(value uint64)
	Width() uint64
	SetWidth(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTCaptureArchiveHeapRestoreTextureSliceOverride
	InitWithFilenameFileSizeWidthHeightBytesPerRowBytesPerImage(filename objectivec.IObject, size uint64, width uint64, height uint64, row uint64, image uint64) GTCaptureArchiveHeapRestoreTextureSliceOverride
}

// Init initializes the instance.
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) Init() GTCaptureArchiveHeapRestoreTextureSliceOverride {
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverride](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) Autorelease() GTCaptureArchiveHeapRestoreTextureSliceOverride {
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverride](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureArchiveHeapRestoreTextureSliceOverride creates a new GTCaptureArchiveHeapRestoreTextureSliceOverride instance.
func NewGTCaptureArchiveHeapRestoreTextureSliceOverride() GTCaptureArchiveHeapRestoreTextureSliceOverride {
	class := getGTCaptureArchiveHeapRestoreTextureSliceOverrideClass()
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverride](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureArchiveHeapRestoreTextureSliceOverrideWithCoder(coder objectivec.IObject) GTCaptureArchiveHeapRestoreTextureSliceOverride {
	instance := getGTCaptureArchiveHeapRestoreTextureSliceOverrideClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureArchiveHeapRestoreTextureSliceOverride{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureArchiveHeapRestoreTextureSliceOverrideFromID(rv)
}

func NewGTCaptureArchiveHeapRestoreTextureSliceOverrideWithFilenameFileSizeWidthHeightBytesPerRowBytesPerImage(filename objectivec.IObject, size uint64, width uint64, height uint64, row uint64, image uint64) GTCaptureArchiveHeapRestoreTextureSliceOverride {
	instance := getGTCaptureArchiveHeapRestoreTextureSliceOverrideClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFilename:fileSize:width:height:bytesPerRow:bytesPerImage:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureArchiveHeapRestoreTextureSliceOverride{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilename:fileSize:width:height:bytesPerRow:bytesPerImage:"), filename, size, width, height, row, image)
	return GTCaptureArchiveHeapRestoreTextureSliceOverrideFromID(rv)
}

func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) InitWithCoder(coder foundation.INSCoder) GTCaptureArchiveHeapRestoreTextureSliceOverride {
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverride](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) InitWithFilenameFileSizeWidthHeightBytesPerRowBytesPerImage(filename objectivec.IObject, size uint64, width uint64, height uint64, row uint64, image uint64) GTCaptureArchiveHeapRestoreTextureSliceOverride {
	rv := objc.SendIfResponds[GTCaptureArchiveHeapRestoreTextureSliceOverride](g.ID, objc.Sel("initWithFilename:fileSize:width:height:bytesPerRow:bytesPerImage:"), filename, size, width, height, row, image)
	return rv
}

func (_GTCaptureArchiveHeapRestoreTextureSliceOverrideClass GTCaptureArchiveHeapRestoreTextureSliceOverrideClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureArchiveHeapRestoreTextureSliceOverrideClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) BytesPerImage() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("bytesPerImage"))
	return rv
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) SetBytesPerImage(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBytesPerImage:"), value)
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) BytesPerRow() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("bytesPerRow"))
	return rv
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) SetBytesPerRow(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBytesPerRow:"), value)
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) FileSize() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("fileSize"))
	return rv
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) SetFileSize(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFileSize:"), value)
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) Filename() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("filename"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) SetFilename(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFilename:"), objc.String(value))
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) Height() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("height"))
	return rv
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) SetHeight(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHeight:"), value)
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) Width() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("width"))
	return rv
}
func (g GTCaptureArchiveHeapRestoreTextureSliceOverride) SetWidth(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWidth:"), value)
}
