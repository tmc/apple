// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMLTensorData] class.
var (
	_CoreMLMLTensorDataClass     CoreMLMLTensorDataClass
	_CoreMLMLTensorDataClassOnce sync.Once
)

func getCoreMLMLTensorDataClass() CoreMLMLTensorDataClass {
	_CoreMLMLTensorDataClassOnce.Do(func() {
		_CoreMLMLTensorDataClass = CoreMLMLTensorDataClass{class: objc.GetClass("CoreML.MLTensorData")}
	})
	return _CoreMLMLTensorDataClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMLTensorDataClass returns the class object for CoreML.MLTensorData.
func GetCoreMLMLTensorDataClass() CoreMLMLTensorDataClass {
	return getCoreMLMLTensorDataClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLTensorDataClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMLTensorDataClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMLTensorDataClass) Alloc() CoreMLMLTensorData {
	rv := objc.SendIfResponds[CoreMLMLTensorData](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLTensorData struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMLTensorDataFromID constructs a [CoreMLMLTensorData] from an objc.ID.
func CoreMLMLTensorDataFromID(id objc.ID) CoreMLMLTensorData {
	return CoreMLMLTensorData{objectivec.Object{ID: id}}
}

// Ensure CoreMLMLTensorData implements ICoreMLMLTensorData.
var _ ICoreMLMLTensorData = CoreMLMLTensorData{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMLTensorData] class.
type ICoreMLMLTensorData interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMLTensorData) Init() CoreMLMLTensorData {
	rv := objc.SendIfResponds[CoreMLMLTensorData](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMLTensorData) Autorelease() CoreMLMLTensorData {
	rv := objc.SendIfResponds[CoreMLMLTensorData](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMLTensorData creates a new CoreMLMLTensorData instance.
func NewCoreMLMLTensorData() CoreMLMLTensorData {
	class := getCoreMLMLTensorDataClass()
	rv := objc.SendIfResponds[CoreMLMLTensorData](objc.ID(class.class), objc.Sel("new"))
	return rv
}
