// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLFXTracingDelegate] class.
var (
	_GTMTLFXTracingDelegateClass     GTMTLFXTracingDelegateClass
	_GTMTLFXTracingDelegateClassOnce sync.Once
)

func getGTMTLFXTracingDelegateClass() GTMTLFXTracingDelegateClass {
	_GTMTLFXTracingDelegateClassOnce.Do(func() {
		_GTMTLFXTracingDelegateClass = GTMTLFXTracingDelegateClass{class: objc.GetClass("GTMTLFXTracingDelegate")}
	})
	return _GTMTLFXTracingDelegateClass
}

// GetGTMTLFXTracingDelegateClass returns the class object for GTMTLFXTracingDelegate.
func GetGTMTLFXTracingDelegateClass() GTMTLFXTracingDelegateClass {
	return getGTMTLFXTracingDelegateClass()
}

type GTMTLFXTracingDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLFXTracingDelegateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLFXTracingDelegateClass) Alloc() GTMTLFXTracingDelegate {
	rv := objc.SendIfResponds[GTMTLFXTracingDelegate](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLFXTracingDelegate._addEncoderInfo]
//   - [GTMTLFXTracingDelegate.FunctionIndex]
//   - [GTMTLFXTracingDelegate.SetFunctionIndex]
//   - [GTMTLFXTracingDelegate.MtlfxTracingInfo]
//   - [GTMTLFXTracingDelegate.ScalerDidCreateBlitCommandEncoderForEncode]
//   - [GTMTLFXTracingDelegate.ScalerDidCreateComputeCommandEncoderForEncode]
//   - [GTMTLFXTracingDelegate.ScalerDidCreateRenderCommandEncoderForEncode]
type GTMTLFXTracingDelegate struct {
	objectivec.Object
}

// GTMTLFXTracingDelegateFromID constructs a [GTMTLFXTracingDelegate] from an objc.ID.
func GTMTLFXTracingDelegateFromID(id objc.ID) GTMTLFXTracingDelegate {
	return GTMTLFXTracingDelegate{objectivec.Object{ID: id}}
}

// Ensure GTMTLFXTracingDelegate implements IGTMTLFXTracingDelegate.
var _ IGTMTLFXTracingDelegate = GTMTLFXTracingDelegate{}

// An interface definition for the [GTMTLFXTracingDelegate] class.
//
// # Methods
//
//   - [IGTMTLFXTracingDelegate._addEncoderInfo]
//   - [IGTMTLFXTracingDelegate.FunctionIndex]
//   - [IGTMTLFXTracingDelegate.SetFunctionIndex]
//   - [IGTMTLFXTracingDelegate.MtlfxTracingInfo]
//   - [IGTMTLFXTracingDelegate.ScalerDidCreateBlitCommandEncoderForEncode]
//   - [IGTMTLFXTracingDelegate.ScalerDidCreateComputeCommandEncoderForEncode]
//   - [IGTMTLFXTracingDelegate.ScalerDidCreateRenderCommandEncoderForEncode]
type IGTMTLFXTracingDelegate interface {
	objectivec.IObject

	// Topic: Methods

	_addEncoderInfo(info uint32)
	FunctionIndex() uint64
	SetFunctionIndex(value uint64)
	MtlfxTracingInfo() foundation.NSData
	ScalerDidCreateBlitCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64)
	ScalerDidCreateComputeCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64)
	ScalerDidCreateRenderCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64)
}

// Init initializes the instance.
func (g GTMTLFXTracingDelegate) Init() GTMTLFXTracingDelegate {
	rv := objc.SendIfResponds[GTMTLFXTracingDelegate](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLFXTracingDelegate) Autorelease() GTMTLFXTracingDelegate {
	rv := objc.SendIfResponds[GTMTLFXTracingDelegate](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLFXTracingDelegate creates a new GTMTLFXTracingDelegate instance.
func NewGTMTLFXTracingDelegate() GTMTLFXTracingDelegate {
	class := getGTMTLFXTracingDelegateClass()
	rv := objc.SendIfResponds[GTMTLFXTracingDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMTLFXTracingDelegate) _addEncoderInfo(info uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_addEncoderInfo:"), info)
}

// AddEncoderInfo is an exported wrapper for the private method _addEncoderInfo.
func (g GTMTLFXTracingDelegate) AddEncoderInfo(info uint32) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_addEncoderInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addEncoderInfo:"}
		return err
	}
	g._addEncoderInfo(info)
	return nil
}

// CanAddEncoderInfo reports whether the receiver responds to the private selector _addEncoderInfo:.
func (g GTMTLFXTracingDelegate) CanAddEncoderInfo() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_addEncoderInfo:"))
}
func (g GTMTLFXTracingDelegate) ScalerDidCreateBlitCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("scaler:didCreateBlitCommandEncoder:forEncode:"), scaler, encoder, encode)
}
func (g GTMTLFXTracingDelegate) ScalerDidCreateComputeCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("scaler:didCreateComputeCommandEncoder:forEncode:"), scaler, encoder, encode)
}
func (g GTMTLFXTracingDelegate) ScalerDidCreateRenderCommandEncoderForEncode(scaler objectivec.IObject, encoder objectivec.IObject, encode uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("scaler:didCreateRenderCommandEncoder:forEncode:"), scaler, encoder, encode)
}

func (g GTMTLFXTracingDelegate) FunctionIndex() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("functionIndex"))
	return rv
}
func (g GTMTLFXTracingDelegate) SetFunctionIndex(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFunctionIndex:"), value)
}
func (g GTMTLFXTracingDelegate) MtlfxTracingInfo() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mtlfxTracingInfo"))
	return foundation.NSDataFromID(objc.ID(rv))
}
