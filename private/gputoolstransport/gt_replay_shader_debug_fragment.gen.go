// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayShaderDebugFragment] class.
var (
	_GTReplayShaderDebugFragmentClass     GTReplayShaderDebugFragmentClass
	_GTReplayShaderDebugFragmentClassOnce sync.Once
)

func getGTReplayShaderDebugFragmentClass() GTReplayShaderDebugFragmentClass {
	_GTReplayShaderDebugFragmentClassOnce.Do(func() {
		_GTReplayShaderDebugFragmentClass = GTReplayShaderDebugFragmentClass{class: objc.GetClass("GTReplayShaderDebugFragment")}
	})
	return _GTReplayShaderDebugFragmentClass
}

// GetGTReplayShaderDebugFragmentClass returns the class object for GTReplayShaderDebugFragment.
func GetGTReplayShaderDebugFragmentClass() GTReplayShaderDebugFragmentClass {
	return getGTReplayShaderDebugFragmentClass()
}

type GTReplayShaderDebugFragmentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayShaderDebugFragmentClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayShaderDebugFragmentClass) Alloc() GTReplayShaderDebugFragment {
	rv := objc.SendIfResponds[GTReplayShaderDebugFragment](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayShaderDebugFragment.MinPixelPosition]
//   - [GTReplayShaderDebugFragment.SetMinPixelPosition]
//   - [GTReplayShaderDebugFragment.MaxPixelPosition]
//   - [GTReplayShaderDebugFragment.SetMaxPixelPosition]
//   - [GTReplayShaderDebugFragment.MinSampleID]
//   - [GTReplayShaderDebugFragment.SetMinSampleID]
//   - [GTReplayShaderDebugFragment.MaxSampleID]
//   - [GTReplayShaderDebugFragment.SetMaxSampleID]
//   - [GTReplayShaderDebugFragment.RenderTargetArrayIndex]
//   - [GTReplayShaderDebugFragment.SetRenderTargetArrayIndex]
type GTReplayShaderDebugFragment struct {
	GTReplayShaderDebugRequest
}

// GTReplayShaderDebugFragmentFromID constructs a [GTReplayShaderDebugFragment] from an objc.ID.
func GTReplayShaderDebugFragmentFromID(id objc.ID) GTReplayShaderDebugFragment {
	return GTReplayShaderDebugFragment{GTReplayShaderDebugRequest: GTReplayShaderDebugRequestFromID(id)}
}

// Ensure GTReplayShaderDebugFragment implements IGTReplayShaderDebugFragment.
var _ IGTReplayShaderDebugFragment = GTReplayShaderDebugFragment{}

// An interface definition for the [GTReplayShaderDebugFragment] class.
//
// # Methods
//
//   - [IGTReplayShaderDebugFragment.MinPixelPosition]
//   - [IGTReplayShaderDebugFragment.SetMinPixelPosition]
//   - [IGTReplayShaderDebugFragment.MaxPixelPosition]
//   - [IGTReplayShaderDebugFragment.SetMaxPixelPosition]
//   - [IGTReplayShaderDebugFragment.MinSampleID]
//   - [IGTReplayShaderDebugFragment.SetMinSampleID]
//   - [IGTReplayShaderDebugFragment.MaxSampleID]
//   - [IGTReplayShaderDebugFragment.SetMaxSampleID]
//   - [IGTReplayShaderDebugFragment.RenderTargetArrayIndex]
//   - [IGTReplayShaderDebugFragment.SetRenderTargetArrayIndex]
type IGTReplayShaderDebugFragment interface {
	IGTReplayShaderDebugRequest

	// Topic: Methods

	MinPixelPosition() unsafe.Pointer
	SetMinPixelPosition(value unsafe.Pointer)
	MaxPixelPosition() unsafe.Pointer
	SetMaxPixelPosition(value unsafe.Pointer)
	MinSampleID() uint32
	SetMinSampleID(value uint32)
	MaxSampleID() uint32
	SetMaxSampleID(value uint32)
	RenderTargetArrayIndex() uint32
	SetRenderTargetArrayIndex(value uint32)
}

// Init initializes the instance.
func (g GTReplayShaderDebugFragment) Init() GTReplayShaderDebugFragment {
	rv := objc.SendIfResponds[GTReplayShaderDebugFragment](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayShaderDebugFragment) Autorelease() GTReplayShaderDebugFragment {
	rv := objc.SendIfResponds[GTReplayShaderDebugFragment](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayShaderDebugFragment creates a new GTReplayShaderDebugFragment instance.
func NewGTReplayShaderDebugFragment() GTReplayShaderDebugFragment {
	class := getGTReplayShaderDebugFragmentClass()
	rv := objc.SendIfResponds[GTReplayShaderDebugFragment](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayShaderDebugFragmentNoRequestID() GTReplayShaderDebugFragment {
	instance := getGTReplayShaderDebugFragmentClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayShaderDebugFragmentFromID(rv)
}

func NewGTReplayShaderDebugFragmentWithCoder(coder objectivec.IObject) GTReplayShaderDebugFragment {
	instance := getGTReplayShaderDebugFragmentClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayShaderDebugFragmentFromID(rv)
}

func (g GTReplayShaderDebugFragment) MinPixelPosition() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("minPixelPosition"))
	return rv
}
func (g GTReplayShaderDebugFragment) SetMinPixelPosition(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMinPixelPosition:"), value)
}
func (g GTReplayShaderDebugFragment) MaxPixelPosition() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("maxPixelPosition"))
	return rv
}
func (g GTReplayShaderDebugFragment) SetMaxPixelPosition(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxPixelPosition:"), value)
}
func (g GTReplayShaderDebugFragment) MinSampleID() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("minSampleID"))
	return rv
}
func (g GTReplayShaderDebugFragment) SetMinSampleID(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMinSampleID:"), value)
}
func (g GTReplayShaderDebugFragment) MaxSampleID() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("maxSampleID"))
	return rv
}
func (g GTReplayShaderDebugFragment) SetMaxSampleID(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxSampleID:"), value)
}
func (g GTReplayShaderDebugFragment) RenderTargetArrayIndex() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("renderTargetArrayIndex"))
	return rv
}
func (g GTReplayShaderDebugFragment) SetRenderTargetArrayIndex(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRenderTargetArrayIndex:"), value)
}
