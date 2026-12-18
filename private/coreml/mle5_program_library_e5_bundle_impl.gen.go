// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLE5ProgramLibraryE5BundleImpl] class.
var (
	_MLE5ProgramLibraryE5BundleImplClass     MLE5ProgramLibraryE5BundleImplClass
	_MLE5ProgramLibraryE5BundleImplClassOnce sync.Once
)

func getMLE5ProgramLibraryE5BundleImplClass() MLE5ProgramLibraryE5BundleImplClass {
	_MLE5ProgramLibraryE5BundleImplClassOnce.Do(func() {
		_MLE5ProgramLibraryE5BundleImplClass = MLE5ProgramLibraryE5BundleImplClass{class: objc.GetClass("MLE5ProgramLibraryE5BundleImpl")}
	})
	return _MLE5ProgramLibraryE5BundleImplClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLE5ProgramLibraryE5BundleImplClass returns the class object for MLE5ProgramLibraryE5BundleImpl.
func GetMLE5ProgramLibraryE5BundleImplClass() MLE5ProgramLibraryE5BundleImplClass {
	return getMLE5ProgramLibraryE5BundleImplClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLE5ProgramLibraryE5BundleImplClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLE5ProgramLibraryE5BundleImplClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLE5ProgramLibraryE5BundleImplClass) Alloc() MLE5ProgramLibraryE5BundleImpl {
	rv := objc.SendIfResponds[MLE5ProgramLibraryE5BundleImpl](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLE5ProgramLibraryE5BundleImpl.Configuration]
//   - [MLE5ProgramLibraryE5BundleImpl.CreateProgramLibraryHandleWithRespecializationError]
//   - [MLE5ProgramLibraryE5BundleImpl.E5BundleURL]
//   - [MLE5ProgramLibraryE5BundleImpl.ModelDisplayName]
//   - [MLE5ProgramLibraryE5BundleImpl.SerializedMILText]
//   - [MLE5ProgramLibraryE5BundleImpl.InitWithE5BundleAtURLConfiguration]
type MLE5ProgramLibraryE5BundleImpl struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLE5ProgramLibraryE5BundleImplFromID constructs a [MLE5ProgramLibraryE5BundleImpl] from an objc.ID.
func MLE5ProgramLibraryE5BundleImplFromID(id objc.ID) MLE5ProgramLibraryE5BundleImpl {
	return MLE5ProgramLibraryE5BundleImpl{objectivec.Object{ID: id}}
}

// Ensure MLE5ProgramLibraryE5BundleImpl implements IMLE5ProgramLibraryE5BundleImpl.
var _ IMLE5ProgramLibraryE5BundleImpl = MLE5ProgramLibraryE5BundleImpl{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLE5ProgramLibraryE5BundleImpl] class.
//
// # Methods
//
//   - [IMLE5ProgramLibraryE5BundleImpl.Configuration]
//   - [IMLE5ProgramLibraryE5BundleImpl.CreateProgramLibraryHandleWithRespecializationError]
//   - [IMLE5ProgramLibraryE5BundleImpl.E5BundleURL]
//   - [IMLE5ProgramLibraryE5BundleImpl.ModelDisplayName]
//   - [IMLE5ProgramLibraryE5BundleImpl.SerializedMILText]
//   - [IMLE5ProgramLibraryE5BundleImpl.InitWithE5BundleAtURLConfiguration]
type IMLE5ProgramLibraryE5BundleImpl interface {
	objectivec.IObject

	// Topic: Methods

	Configuration() publicapi.IMLModelConfiguration
	CreateProgramLibraryHandleWithRespecializationError(respecialization bool) (E5rtProgramLibraryRef, error)
	E5BundleURL() foundation.NSURL
	ModelDisplayName() string
	SerializedMILText() string
	InitWithE5BundleAtURLConfiguration(url foundation.NSURL, configuration objectivec.IObject) MLE5ProgramLibraryE5BundleImpl
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLE5ProgramLibraryE5BundleImpl) Init() MLE5ProgramLibraryE5BundleImpl {
	rv := objc.SendIfResponds[MLE5ProgramLibraryE5BundleImpl](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLE5ProgramLibraryE5BundleImpl) Autorelease() MLE5ProgramLibraryE5BundleImpl {
	rv := objc.SendIfResponds[MLE5ProgramLibraryE5BundleImpl](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLE5ProgramLibraryE5BundleImpl creates a new MLE5ProgramLibraryE5BundleImpl instance.
func NewMLE5ProgramLibraryE5BundleImpl() MLE5ProgramLibraryE5BundleImpl {
	class := getMLE5ProgramLibraryE5BundleImplClass()
	rv := objc.SendIfResponds[MLE5ProgramLibraryE5BundleImpl](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLE5ProgramLibraryE5BundleImplWithE5BundleAtURLConfiguration(url foundation.NSURL, configuration objectivec.IObject) MLE5ProgramLibraryE5BundleImpl {
	instance := getMLE5ProgramLibraryE5BundleImplClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithE5BundleAtURL:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLE5ProgramLibraryE5BundleImpl{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithE5BundleAtURL:configuration:"), url, configuration)
	return MLE5ProgramLibraryE5BundleImplFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5ProgramLibraryE5BundleImpl) CreateProgramLibraryHandleWithRespecializationError(respecialization bool) (E5rtProgramLibraryRef, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("createProgramLibraryHandleWithRespecialization:error:"), respecialization, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return *new(E5rtProgramLibraryRef), foundation.NSErrorFrom(errorPtr)
	}
	return E5rtProgramLibraryRef(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5ProgramLibraryE5BundleImpl) InitWithE5BundleAtURLConfiguration(url foundation.NSURL, configuration objectivec.IObject) MLE5ProgramLibraryE5BundleImpl {
	rv := objc.SendIfResponds[MLE5ProgramLibraryE5BundleImpl](m.ID, objc.Sel("initWithE5BundleAtURL:configuration:"), url, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5ProgramLibraryE5BundleImpl) Configuration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("configuration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5ProgramLibraryE5BundleImpl) E5BundleURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("e5BundleURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5ProgramLibraryE5BundleImpl) ModelDisplayName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDisplayName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLE5ProgramLibraryE5BundleImpl) SerializedMILText() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("serializedMILText"))
	return foundation.NSStringFromID(rv).String()
}
