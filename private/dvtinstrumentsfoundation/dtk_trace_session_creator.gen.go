// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKTraceSessionCreator] class.
var (
	_DTKTraceSessionCreatorClass     DTKTraceSessionCreatorClass
	_DTKTraceSessionCreatorClassOnce sync.Once
)

func getDTKTraceSessionCreatorClass() DTKTraceSessionCreatorClass {
	_DTKTraceSessionCreatorClassOnce.Do(func() {
		_DTKTraceSessionCreatorClass = DTKTraceSessionCreatorClass{class: objc.GetClass("DTKTraceSessionCreator")}
	})
	return _DTKTraceSessionCreatorClass
}

// GetDTKTraceSessionCreatorClass returns the class object for DTKTraceSessionCreator.
func GetDTKTraceSessionCreatorClass() DTKTraceSessionCreatorClass {
	return getDTKTraceSessionCreatorClass()
}

type DTKTraceSessionCreatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKTraceSessionCreatorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKTraceSessionCreatorClass) Alloc() DTKTraceSessionCreator {
	rv := objc.SendIfResponds[DTKTraceSessionCreator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKTraceSessionCreator._providerTopErrors]
//   - [DTKTraceSessionCreator.StopWithError]
//   - [DTKTraceSessionCreator.InitWithFDConfigurationError]
type DTKTraceSessionCreator struct {
	objectivec.Object
}

// DTKTraceSessionCreatorFromID constructs a [DTKTraceSessionCreator] from an objc.ID.
func DTKTraceSessionCreatorFromID(id objc.ID) DTKTraceSessionCreator {
	return DTKTraceSessionCreator{objectivec.Object{ID: id}}
}

// Ensure DTKTraceSessionCreator implements IDTKTraceSessionCreator.
var _ IDTKTraceSessionCreator = DTKTraceSessionCreator{}

// An interface definition for the [DTKTraceSessionCreator] class.
//
// # Methods
//
//   - [IDTKTraceSessionCreator._providerTopErrors]
//   - [IDTKTraceSessionCreator.StopWithError]
//   - [IDTKTraceSessionCreator.InitWithFDConfigurationError]
type IDTKTraceSessionCreator interface {
	objectivec.IObject

	// Topic: Methods

	_providerTopErrors() objectivec.IObject
	StopWithError() (bool, error)
	InitWithFDConfigurationError(fd int32, configuration objectivec.IObject) (DTKTraceSessionCreator, error)
}

// Init initializes the instance.
func (d DTKTraceSessionCreator) Init() DTKTraceSessionCreator {
	rv := objc.SendIfResponds[DTKTraceSessionCreator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKTraceSessionCreator) Autorelease() DTKTraceSessionCreator {
	rv := objc.SendIfResponds[DTKTraceSessionCreator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKTraceSessionCreator creates a new DTKTraceSessionCreator instance.
func NewDTKTraceSessionCreator() DTKTraceSessionCreator {
	class := getDTKTraceSessionCreatorClass()
	rv := objc.SendIfResponds[DTKTraceSessionCreator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKTraceSessionCreatorWithFDConfigurationError(fd int32, configuration objectivec.IObject) (DTKTraceSessionCreator, error) {
	var errorPtr objc.ID
	instance := getDTKTraceSessionCreatorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFD:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKTraceSessionCreator{}, &objc.UnrecognizedSelectorError{Selector: "initWithFD:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFD:configuration:error:"), fd, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DTKTraceSessionCreator{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DTKTraceSessionCreator{}, objc.ErrInitFailed
	}
	return DTKTraceSessionCreatorFromID(rv), nil
}

func (d DTKTraceSessionCreator) _providerTopErrors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_providerTopErrors"))
	return objectivec.Object{ID: rv}
}

// ProviderTopErrors is an exported wrapper for the private method _providerTopErrors.
func (d DTKTraceSessionCreator) ProviderTopErrors() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_providerTopErrors")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_providerTopErrors"}
		return nil, err
	}
	return d._providerTopErrors(), nil
}

// CanProviderTopErrors reports whether the receiver responds to the private selector _providerTopErrors.
func (d DTKTraceSessionCreator) CanProviderTopErrors() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_providerTopErrors"))
}
func (d DTKTraceSessionCreator) StopWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("stopWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("stopWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DTKTraceSessionCreator) InitWithFDConfigurationError(fd int32, configuration objectivec.IObject) (DTKTraceSessionCreator, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("initWithFD:configuration:error:"), fd, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DTKTraceSessionCreator{}, foundation.NSErrorFrom(errorPtr)
	}
	return DTKTraceSessionCreatorFromID(rv), nil

}

func (_DTKTraceSessionCreatorClass DTKTraceSessionCreatorClass) GetDefaultedRemotePath(path *int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTKTraceSessionCreatorClass.class), objc.Sel("getDefaultedRemotePath:"), path)
	return objectivec.Object{ID: rv}
}
