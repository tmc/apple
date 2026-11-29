// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLCloudDeploymentUtils] class.
var (
	_MLCloudDeploymentUtilsClass     MLCloudDeploymentUtilsClass
	_MLCloudDeploymentUtilsClassOnce sync.Once
)

func getMLCloudDeploymentUtilsClass() MLCloudDeploymentUtilsClass {
	_MLCloudDeploymentUtilsClassOnce.Do(func() {
		_MLCloudDeploymentUtilsClass = MLCloudDeploymentUtilsClass{class: objc.GetClass("MLCloudDeploymentUtils")}
	})
	return _MLCloudDeploymentUtilsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCloudDeploymentUtilsClass returns the class object for MLCloudDeploymentUtils.
func GetMLCloudDeploymentUtilsClass() MLCloudDeploymentUtilsClass {
	return getMLCloudDeploymentUtilsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCloudDeploymentUtilsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCloudDeploymentUtilsClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLCloudDeploymentUtilsClass) Alloc() MLCloudDeploymentUtils {
	rv := objc.SendIfResponds[MLCloudDeploymentUtils](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCloudDeploymentUtils struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCloudDeploymentUtilsFromID constructs a [MLCloudDeploymentUtils] from an objc.ID.
func MLCloudDeploymentUtilsFromID(id objc.ID) MLCloudDeploymentUtils {
	return MLCloudDeploymentUtils{objectivec.Object{ID: id}}
}

// Ensure MLCloudDeploymentUtils implements IMLCloudDeploymentUtils.
var _ IMLCloudDeploymentUtils = MLCloudDeploymentUtils{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLCloudDeploymentUtils] class.
type IMLCloudDeploymentUtils interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLCloudDeploymentUtils) Init() MLCloudDeploymentUtils {
	rv := objc.SendIfResponds[MLCloudDeploymentUtils](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLCloudDeploymentUtils) Autorelease() MLCloudDeploymentUtils {
	rv := objc.SendIfResponds[MLCloudDeploymentUtils](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLCloudDeploymentUtils creates a new MLCloudDeploymentUtils instance.
func NewMLCloudDeploymentUtils() MLCloudDeploymentUtils {
	class := getMLCloudDeploymentUtilsClass()
	rv := objc.SendIfResponds[MLCloudDeploymentUtils](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCloudDeploymentUtilsClass MLCloudDeploymentUtilsClass) ExtractTeamIdentifierAndReturnError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCloudDeploymentUtilsClass.class), objc.Sel("extractTeamIdentifierAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
