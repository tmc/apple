// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PKGSystemStatusIndicatorsShim] class.
var (
	_PKGSystemStatusIndicatorsShimClass     PKGSystemStatusIndicatorsShimClass
	_PKGSystemStatusIndicatorsShimClassOnce sync.Once
)

func getPKGSystemStatusIndicatorsShimClass() PKGSystemStatusIndicatorsShimClass {
	_PKGSystemStatusIndicatorsShimClassOnce.Do(func() {
		_PKGSystemStatusIndicatorsShimClass = PKGSystemStatusIndicatorsShimClass{class: objc.GetClass("PKGSystemStatusIndicatorsShim")}
	})
	return _PKGSystemStatusIndicatorsShimClass
}

// GetPKGSystemStatusIndicatorsShimClass returns the class object for PKGSystemStatusIndicatorsShim.
func GetPKGSystemStatusIndicatorsShimClass() PKGSystemStatusIndicatorsShimClass {
	return getPKGSystemStatusIndicatorsShimClass()
}

type PKGSystemStatusIndicatorsShimClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PKGSystemStatusIndicatorsShimClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PKGSystemStatusIndicatorsShimClass) Alloc() PKGSystemStatusIndicatorsShim {
	rv := objc.SendIfResponds[PKGSystemStatusIndicatorsShim](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PKGSystemStatusIndicatorsShim.GlobalEnableSecureIndicators]
//   - [PKGSystemStatusIndicatorsShim.SetGlobalEnableSecureIndicators]
//   - [PKGSystemStatusIndicatorsShim.HasIndicatorWindows]
//   - [PKGSystemStatusIndicatorsShim.OverrideIndicatorSize]
//   - [PKGSystemStatusIndicatorsShim.RebuildDisplays]
//   - [PKGSystemStatusIndicatorsShim.RebuildIndicators]
//   - [PKGSystemStatusIndicatorsShim.RebuildLayers]
//   - [PKGSystemStatusIndicatorsShim.RebuildOcclusionMetadata]
//   - [PKGSystemStatusIndicatorsShim.SuspendUpdates]
//   - [PKGSystemStatusIndicatorsShim.SetSuspendUpdates]
//   - [PKGSystemStatusIndicatorsShim.InitWithWindowSize]
type PKGSystemStatusIndicatorsShim struct {
	objectivec.Object
}

// PKGSystemStatusIndicatorsShimFromID constructs a [PKGSystemStatusIndicatorsShim] from an objc.ID.
func PKGSystemStatusIndicatorsShimFromID(id objc.ID) PKGSystemStatusIndicatorsShim {
	return PKGSystemStatusIndicatorsShim{objectivec.Object{ID: id}}
}

// Ensure PKGSystemStatusIndicatorsShim implements IPKGSystemStatusIndicatorsShim.
var _ IPKGSystemStatusIndicatorsShim = PKGSystemStatusIndicatorsShim{}

// An interface definition for the [PKGSystemStatusIndicatorsShim] class.
//
// # Methods
//
//   - [IPKGSystemStatusIndicatorsShim.GlobalEnableSecureIndicators]
//   - [IPKGSystemStatusIndicatorsShim.SetGlobalEnableSecureIndicators]
//   - [IPKGSystemStatusIndicatorsShim.HasIndicatorWindows]
//   - [IPKGSystemStatusIndicatorsShim.OverrideIndicatorSize]
//   - [IPKGSystemStatusIndicatorsShim.RebuildDisplays]
//   - [IPKGSystemStatusIndicatorsShim.RebuildIndicators]
//   - [IPKGSystemStatusIndicatorsShim.RebuildLayers]
//   - [IPKGSystemStatusIndicatorsShim.RebuildOcclusionMetadata]
//   - [IPKGSystemStatusIndicatorsShim.SuspendUpdates]
//   - [IPKGSystemStatusIndicatorsShim.SetSuspendUpdates]
//   - [IPKGSystemStatusIndicatorsShim.InitWithWindowSize]
type IPKGSystemStatusIndicatorsShim interface {
	objectivec.IObject

	// Topic: Methods

	GlobalEnableSecureIndicators() bool
	SetGlobalEnableSecureIndicators(value bool)
	HasIndicatorWindows() bool
	OverrideIndicatorSize(size float32)
	RebuildDisplays(displays bool)
	RebuildIndicators(indicators objectivec.IObject)
	RebuildLayers()
	RebuildOcclusionMetadata() uint32
	SuspendUpdates() bool
	SetSuspendUpdates(value bool)
	InitWithWindowSize(size corefoundation.CGSize) PKGSystemStatusIndicatorsShim
}

// Init initializes the instance.
func (p PKGSystemStatusIndicatorsShim) Init() PKGSystemStatusIndicatorsShim {
	rv := objc.SendIfResponds[PKGSystemStatusIndicatorsShim](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PKGSystemStatusIndicatorsShim) Autorelease() PKGSystemStatusIndicatorsShim {
	rv := objc.SendIfResponds[PKGSystemStatusIndicatorsShim](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPKGSystemStatusIndicatorsShim creates a new PKGSystemStatusIndicatorsShim instance.
func NewPKGSystemStatusIndicatorsShim() PKGSystemStatusIndicatorsShim {
	class := getPKGSystemStatusIndicatorsShimClass()
	rv := objc.SendIfResponds[PKGSystemStatusIndicatorsShim](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPKGSystemStatusIndicatorsShimWithWindowSize(size corefoundation.CGSize) PKGSystemStatusIndicatorsShim {
	instance := getPKGSystemStatusIndicatorsShimClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithWindowSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PKGSystemStatusIndicatorsShim{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWindowSize:"), size)
	return PKGSystemStatusIndicatorsShimFromID(rv)
}

func (p PKGSystemStatusIndicatorsShim) HasIndicatorWindows() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("hasIndicatorWindows"))
	return rv
}
func (p PKGSystemStatusIndicatorsShim) OverrideIndicatorSize(size float32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("overrideIndicatorSize:"), size)
}
func (p PKGSystemStatusIndicatorsShim) RebuildDisplays(displays bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("rebuildDisplays:"), displays)
}
func (p PKGSystemStatusIndicatorsShim) RebuildIndicators(indicators objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("rebuildIndicators:"), indicators)
}
func (p PKGSystemStatusIndicatorsShim) RebuildLayers() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("rebuildLayers"))
}
func (p PKGSystemStatusIndicatorsShim) RebuildOcclusionMetadata() uint32 {
	rv := objc.SendIfResponds[uint32](p.ID, objc.Sel("rebuildOcclusionMetadata"))
	return rv
}
func (p PKGSystemStatusIndicatorsShim) InitWithWindowSize(size corefoundation.CGSize) PKGSystemStatusIndicatorsShim {
	rv := objc.SendIfResponds[PKGSystemStatusIndicatorsShim](p.ID, objc.Sel("initWithWindowSize:"), size)
	return rv
}

func (_PKGSystemStatusIndicatorsShimClass PKGSystemStatusIndicatorsShimClass) AdditionalBarInsetForModePixelWidthPixelHeightPointWidthPointHeightScalePhysicalSize(width float64, height float64, width2 float64, height2 float64, scale float64, size corefoundation.CGSize) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PKGSystemStatusIndicatorsShimClass.class), objc.Sel("additionalBarInsetForModePixelWidth:pixelHeight:pointWidth:pointHeight:scale:physicalSize:"), width, height, width2, height2, scale, size)
	return rv
}

func (p PKGSystemStatusIndicatorsShim) GlobalEnableSecureIndicators() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("globalEnableSecureIndicators"))
	return rv
}
func (p PKGSystemStatusIndicatorsShim) SetGlobalEnableSecureIndicators(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setGlobalEnableSecureIndicators:"), value)
}
func (p PKGSystemStatusIndicatorsShim) SuspendUpdates() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("suspendUpdates"))
	return rv
}
func (p PKGSystemStatusIndicatorsShim) SetSuspendUpdates(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSuspendUpdates:"), value)
}
