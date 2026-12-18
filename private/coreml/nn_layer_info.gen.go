// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NNLayerInfo] class.
var (
	_NNLayerInfoClass     NNLayerInfoClass
	_NNLayerInfoClassOnce sync.Once
)

func getNNLayerInfoClass() NNLayerInfoClass {
	_NNLayerInfoClassOnce.Do(func() {
		_NNLayerInfoClass = NNLayerInfoClass{class: objc.GetClass("_NNLayerInfo")}
	})
	return _NNLayerInfoClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetNNLayerInfoClass returns the class object for _NNLayerInfo.
func GetNNLayerInfoClass() NNLayerInfoClass {
	return getNNLayerInfoClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type NNLayerInfoClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (nc NNLayerInfoClass) Class() objc.Class {
	return nc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (nc NNLayerInfoClass) Alloc() NNLayerInfo {
	rv := objc.SendIfResponds[NNLayerInfo](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [NNLayerInfo.Bidirectional]
//   - [NNLayerInfo.ConcatenatedInputNames]
//   - [NNLayerInfo.Type]
//   - [NNLayerInfo.InitWithTypeConcatenatedInputNamesBidirectional]
type NNLayerInfo struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NNLayerInfoFromID constructs a [NNLayerInfo] from an objc.ID.
func NNLayerInfoFromID(id objc.ID) NNLayerInfo {
	return NNLayerInfo{objectivec.Object{ID: id}}
}

// Ensure NNLayerInfo implements INNLayerInfo.
var _ INNLayerInfo = NNLayerInfo{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [NNLayerInfo] class.
//
// # Methods
//
//   - [INNLayerInfo.Bidirectional]
//   - [INNLayerInfo.ConcatenatedInputNames]
//   - [INNLayerInfo.Type]
//   - [INNLayerInfo.InitWithTypeConcatenatedInputNamesBidirectional]
type INNLayerInfo interface {
	objectivec.IObject

	// Topic: Methods

	Bidirectional() bool
	ConcatenatedInputNames() string
	Type() string
	InitWithTypeConcatenatedInputNamesBidirectional(type_ objectivec.IObject, names objectivec.IObject, bidirectional bool) NNLayerInfo
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (n NNLayerInfo) Init() NNLayerInfo {
	rv := objc.SendIfResponds[NNLayerInfo](n.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (n NNLayerInfo) Autorelease() NNLayerInfo {
	rv := objc.SendIfResponds[NNLayerInfo](n.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewNNLayerInfo creates a new NNLayerInfo instance.
func NewNNLayerInfo() NNLayerInfo {
	class := getNNLayerInfoClass()
	rv := objc.SendIfResponds[NNLayerInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNNLayerInfoWithTypeConcatenatedInputNamesBidirectional(type_ objectivec.IObject, names objectivec.IObject, bidirectional bool) NNLayerInfo {
	instance := getNNLayerInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithType:concatenatedInputNames:bidirectional:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NNLayerInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithType:concatenatedInputNames:bidirectional:"), type_, names, bidirectional)
	return NNLayerInfoFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NNLayerInfo) InitWithTypeConcatenatedInputNamesBidirectional(type_ objectivec.IObject, names objectivec.IObject, bidirectional bool) NNLayerInfo {
	rv := objc.SendIfResponds[NNLayerInfo](n.ID, objc.Sel("initWithType:concatenatedInputNames:bidirectional:"), type_, names, bidirectional)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NNLayerInfo) Bidirectional() bool {
	rv := objc.SendIfResponds[bool](n.ID, objc.Sel("bidirectional"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NNLayerInfo) ConcatenatedInputNames() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("concatenatedInputNames"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NNLayerInfo) Type() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("type"))
	return foundation.NSStringFromID(rv).String()
}
