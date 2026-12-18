// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureArchiveFilenameOverride] class.
var (
	_GTCaptureArchiveFilenameOverrideClass     GTCaptureArchiveFilenameOverrideClass
	_GTCaptureArchiveFilenameOverrideClassOnce sync.Once
)

func getGTCaptureArchiveFilenameOverrideClass() GTCaptureArchiveFilenameOverrideClass {
	_GTCaptureArchiveFilenameOverrideClassOnce.Do(func() {
		_GTCaptureArchiveFilenameOverrideClass = GTCaptureArchiveFilenameOverrideClass{class: objc.GetClass("GTCaptureArchiveFilenameOverride")}
	})
	return _GTCaptureArchiveFilenameOverrideClass
}

// GetGTCaptureArchiveFilenameOverrideClass returns the class object for GTCaptureArchiveFilenameOverride.
func GetGTCaptureArchiveFilenameOverrideClass() GTCaptureArchiveFilenameOverrideClass {
	return getGTCaptureArchiveFilenameOverrideClass()
}

type GTCaptureArchiveFilenameOverrideClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureArchiveFilenameOverrideClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureArchiveFilenameOverrideClass) Alloc() GTCaptureArchiveFilenameOverride {
	rv := objc.SendIfResponds[GTCaptureArchiveFilenameOverride](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureArchiveFilenameOverride.EncodeWithCoder]
//   - [GTCaptureArchiveFilenameOverride.ExportToolVersion]
//   - [GTCaptureArchiveFilenameOverride.SetExportToolVersion]
//   - [GTCaptureArchiveFilenameOverride.OriginalFilename]
//   - [GTCaptureArchiveFilenameOverride.SetOriginalFilename]
//   - [GTCaptureArchiveFilenameOverride.OverrideFilename]
//   - [GTCaptureArchiveFilenameOverride.SetOverrideFilename]
//   - [GTCaptureArchiveFilenameOverride.InitWithCoder]
type GTCaptureArchiveFilenameOverride struct {
	objectivec.Object
}

// GTCaptureArchiveFilenameOverrideFromID constructs a [GTCaptureArchiveFilenameOverride] from an objc.ID.
func GTCaptureArchiveFilenameOverrideFromID(id objc.ID) GTCaptureArchiveFilenameOverride {
	return GTCaptureArchiveFilenameOverride{objectivec.Object{ID: id}}
}

// Ensure GTCaptureArchiveFilenameOverride implements IGTCaptureArchiveFilenameOverride.
var _ IGTCaptureArchiveFilenameOverride = GTCaptureArchiveFilenameOverride{}

// An interface definition for the [GTCaptureArchiveFilenameOverride] class.
//
// # Methods
//
//   - [IGTCaptureArchiveFilenameOverride.EncodeWithCoder]
//   - [IGTCaptureArchiveFilenameOverride.ExportToolVersion]
//   - [IGTCaptureArchiveFilenameOverride.SetExportToolVersion]
//   - [IGTCaptureArchiveFilenameOverride.OriginalFilename]
//   - [IGTCaptureArchiveFilenameOverride.SetOriginalFilename]
//   - [IGTCaptureArchiveFilenameOverride.OverrideFilename]
//   - [IGTCaptureArchiveFilenameOverride.SetOverrideFilename]
//   - [IGTCaptureArchiveFilenameOverride.InitWithCoder]
type IGTCaptureArchiveFilenameOverride interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	ExportToolVersion() uint64
	SetExportToolVersion(value uint64)
	OriginalFilename() string
	SetOriginalFilename(value string)
	OverrideFilename() string
	SetOverrideFilename(value string)
	InitWithCoder(coder foundation.INSCoder) GTCaptureArchiveFilenameOverride
}

// Init initializes the instance.
func (g GTCaptureArchiveFilenameOverride) Init() GTCaptureArchiveFilenameOverride {
	rv := objc.SendIfResponds[GTCaptureArchiveFilenameOverride](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureArchiveFilenameOverride) Autorelease() GTCaptureArchiveFilenameOverride {
	rv := objc.SendIfResponds[GTCaptureArchiveFilenameOverride](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureArchiveFilenameOverride creates a new GTCaptureArchiveFilenameOverride instance.
func NewGTCaptureArchiveFilenameOverride() GTCaptureArchiveFilenameOverride {
	class := getGTCaptureArchiveFilenameOverrideClass()
	rv := objc.SendIfResponds[GTCaptureArchiveFilenameOverride](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureArchiveFilenameOverrideWithCoder(coder objectivec.IObject) GTCaptureArchiveFilenameOverride {
	instance := getGTCaptureArchiveFilenameOverrideClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureArchiveFilenameOverride{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureArchiveFilenameOverrideFromID(rv)
}

func (g GTCaptureArchiveFilenameOverride) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureArchiveFilenameOverride) InitWithCoder(coder foundation.INSCoder) GTCaptureArchiveFilenameOverride {
	rv := objc.SendIfResponds[GTCaptureArchiveFilenameOverride](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCaptureArchiveFilenameOverrideClass GTCaptureArchiveFilenameOverrideClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureArchiveFilenameOverrideClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureArchiveFilenameOverride) ExportToolVersion() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("exportToolVersion"))
	return rv
}
func (g GTCaptureArchiveFilenameOverride) SetExportToolVersion(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExportToolVersion:"), value)
}
func (g GTCaptureArchiveFilenameOverride) OriginalFilename() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("originalFilename"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTCaptureArchiveFilenameOverride) SetOriginalFilename(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOriginalFilename:"), objc.String(value))
}
func (g GTCaptureArchiveFilenameOverride) OverrideFilename() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("overrideFilename"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTCaptureArchiveFilenameOverride) SetOverrideFilename(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOverrideFilename:"), objc.String(value))
}
