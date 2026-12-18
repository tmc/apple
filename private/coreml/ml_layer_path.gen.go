// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLLayerPath] class.
var (
	_MLLayerPathClass     MLLayerPathClass
	_MLLayerPathClassOnce sync.Once
)

func getMLLayerPathClass() MLLayerPathClass {
	_MLLayerPathClassOnce.Do(func() {
		_MLLayerPathClass = MLLayerPathClass{class: objc.GetClass("MLLayerPath")}
	})
	return _MLLayerPathClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLLayerPathClass returns the class object for MLLayerPath.
func GetMLLayerPathClass() MLLayerPathClass {
	return getMLLayerPathClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLLayerPathClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLLayerPathClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLLayerPathClass) Alloc() MLLayerPath {
	rv := objc.SendIfResponds[MLLayerPath](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLLayerPath.AppendPathComponent]
//   - [MLLayerPath.IsEqualToMLLayerPath]
//   - [MLLayerPath.LayerName]
//   - [MLLayerPath.SetLayerName]
//   - [MLLayerPath.ScopedModelNames]
//   - [MLLayerPath.SetScopedModelNames]
//   - [MLLayerPath.InitWithScopedModelAndLayerNameLayerName]
type MLLayerPath struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLLayerPathFromID constructs a [MLLayerPath] from an objc.ID.
func MLLayerPathFromID(id objc.ID) MLLayerPath {
	return MLLayerPath{objectivec.Object{ID: id}}
}

// Ensure MLLayerPath implements IMLLayerPath.
var _ IMLLayerPath = MLLayerPath{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLLayerPath] class.
//
// # Methods
//
//   - [IMLLayerPath.AppendPathComponent]
//   - [IMLLayerPath.IsEqualToMLLayerPath]
//   - [IMLLayerPath.LayerName]
//   - [IMLLayerPath.SetLayerName]
//   - [IMLLayerPath.ScopedModelNames]
//   - [IMLLayerPath.SetScopedModelNames]
//   - [IMLLayerPath.InitWithScopedModelAndLayerNameLayerName]
type IMLLayerPath interface {
	objectivec.IObject

	// Topic: Methods

	AppendPathComponent(component objectivec.IObject)
	IsEqualToMLLayerPath(path objectivec.IObject) bool
	LayerName() string
	SetLayerName(value string)
	ScopedModelNames() foundation.INSArray
	SetScopedModelNames(value foundation.INSArray)
	InitWithScopedModelAndLayerNameLayerName(name objectivec.IObject, name2 objectivec.IObject) MLLayerPath
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLLayerPath) Init() MLLayerPath {
	rv := objc.SendIfResponds[MLLayerPath](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLLayerPath) Autorelease() MLLayerPath {
	rv := objc.SendIfResponds[MLLayerPath](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLLayerPath creates a new MLLayerPath instance.
func NewMLLayerPath() MLLayerPath {
	class := getMLLayerPathClass()
	rv := objc.SendIfResponds[MLLayerPath](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLayerPathWithScopedModelAndLayerNameLayerName(name objectivec.IObject, name2 objectivec.IObject) MLLayerPath {
	instance := getMLLayerPathClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithScopedModelAndLayerName:layerName:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLayerPath{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithScopedModelAndLayerName:layerName:"), name, name2)
	return MLLayerPathFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerPath) AppendPathComponent(component objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("appendPathComponent:"), component)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerPath) IsEqualToMLLayerPath(path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isEqualToMLLayerPath:"), path)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerPath) InitWithScopedModelAndLayerNameLayerName(name objectivec.IObject, name2 objectivec.IObject) MLLayerPath {
	rv := objc.SendIfResponds[MLLayerPath](m.ID, objc.Sel("initWithScopedModelAndLayerName:layerName:"), name, name2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerPath) LayerName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("layerName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerPath) SetLayerName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLayerName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerPath) ScopedModelNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("scopedModelNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLayerPath) SetScopedModelNames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setScopedModelNames:"), value)
}
