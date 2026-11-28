// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTScreenshotRequestService] class.
var (
	_DTScreenshotRequestServiceClass     DTScreenshotRequestServiceClass
	_DTScreenshotRequestServiceClassOnce sync.Once
)

func getDTScreenshotRequestServiceClass() DTScreenshotRequestServiceClass {
	_DTScreenshotRequestServiceClassOnce.Do(func() {
		_DTScreenshotRequestServiceClass = DTScreenshotRequestServiceClass{class: objc.GetClass("DTScreenshotRequestService")}
	})
	return _DTScreenshotRequestServiceClass
}

// GetDTScreenshotRequestServiceClass returns the class object for DTScreenshotRequestService.
func GetDTScreenshotRequestServiceClass() DTScreenshotRequestServiceClass {
	return getDTScreenshotRequestServiceClass()
}

type DTScreenshotRequestServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTScreenshotRequestServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTScreenshotRequestServiceClass) Alloc() DTScreenshotRequestService {
	rv := objc.SendIfResponds[DTScreenshotRequestService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTScreenshotRequestService._screenshotServiceRequestWithError]
//   - [DTScreenshotRequestService._screenshotWithError]
//   - [DTScreenshotRequestService.TakeScreenshot]
//   - [DTScreenshotRequestService.DebugDescription]
//   - [DTScreenshotRequestService.Description]
//   - [DTScreenshotRequestService.Hash]
//   - [DTScreenshotRequestService.Superclass]
type DTScreenshotRequestService struct {
	objectivec.Object
}

// DTScreenshotRequestServiceFromID constructs a [DTScreenshotRequestService] from an objc.ID.
func DTScreenshotRequestServiceFromID(id objc.ID) DTScreenshotRequestService {
	return DTScreenshotRequestService{objectivec.Object{ID: id}}
}

// NOTE: DTScreenshotRequestService embeds objectivec.Object because the parent type is
// unavailable, but IDTScreenshotRequestService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTScreenshotRequestService] class.
//
// # Methods
//
//   - [IDTScreenshotRequestService._screenshotServiceRequestWithError]
//   - [IDTScreenshotRequestService._screenshotWithError]
//   - [IDTScreenshotRequestService.TakeScreenshot]
//   - [IDTScreenshotRequestService.DebugDescription]
//   - [IDTScreenshotRequestService.Description]
//   - [IDTScreenshotRequestService.Hash]
//   - [IDTScreenshotRequestService.Superclass]
type IDTScreenshotRequestService interface {
	IDTXService

	// Topic: Methods

	_screenshotServiceRequestWithError() (objectivec.IObject, error)
	_screenshotWithError() (objectivec.IObject, error)
	TakeScreenshot() objectivec.IObject
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTScreenshotRequestService) Init() DTScreenshotRequestService {
	rv := objc.SendIfResponds[DTScreenshotRequestService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTScreenshotRequestService) Autorelease() DTScreenshotRequestService {
	rv := objc.SendIfResponds[DTScreenshotRequestService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTScreenshotRequestService creates a new DTScreenshotRequestService instance.
func NewDTScreenshotRequestService() DTScreenshotRequestService {
	class := getDTScreenshotRequestServiceClass()
	rv := objc.SendIfResponds[DTScreenshotRequestService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTScreenshotRequestService) _screenshotServiceRequestWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_screenshotServiceRequestWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// ScreenshotServiceRequestWithError is an exported wrapper for the private method _screenshotServiceRequestWithError.
func (d DTScreenshotRequestService) ScreenshotServiceRequestWithError() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_screenshotServiceRequestWithError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_screenshotServiceRequestWithError:"}
		return nil, err
	}
	return d._screenshotServiceRequestWithError()
}

// CanScreenshotServiceRequestWithError reports whether the receiver responds to the private selector _screenshotServiceRequestWithError:.
func (d DTScreenshotRequestService) CanScreenshotServiceRequestWithError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_screenshotServiceRequestWithError:"))
}
func (d DTScreenshotRequestService) _screenshotWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_screenshotWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// ScreenshotWithError is an exported wrapper for the private method _screenshotWithError.
func (d DTScreenshotRequestService) ScreenshotWithError() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_screenshotWithError:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_screenshotWithError:"}
		return nil, err
	}
	return d._screenshotWithError()
}

// CanScreenshotWithError reports whether the receiver responds to the private selector _screenshotWithError:.
func (d DTScreenshotRequestService) CanScreenshotWithError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_screenshotWithError:"))
}
func (d DTScreenshotRequestService) TakeScreenshot() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("takeScreenshot"))
	return objectivec.Object{ID: rv}
}

func (_DTScreenshotRequestServiceClass DTScreenshotRequestServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTScreenshotRequestServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTScreenshotRequestService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTScreenshotRequestService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTScreenshotRequestService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTScreenshotRequestService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
