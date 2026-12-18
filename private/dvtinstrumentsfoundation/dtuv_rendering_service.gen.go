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

// The class instance for the [DTUVRenderingService] class.
var (
	_DTUVRenderingServiceClass     DTUVRenderingServiceClass
	_DTUVRenderingServiceClassOnce sync.Once
)

func getDTUVRenderingServiceClass() DTUVRenderingServiceClass {
	_DTUVRenderingServiceClassOnce.Do(func() {
		_DTUVRenderingServiceClass = DTUVRenderingServiceClass{class: objc.GetClass("DTUVRenderingService")}
	})
	return _DTUVRenderingServiceClass
}

// GetDTUVRenderingServiceClass returns the class object for DTUVRenderingService.
func GetDTUVRenderingServiceClass() DTUVRenderingServiceClass {
	return getDTUVRenderingServiceClass()
}

type DTUVRenderingServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTUVRenderingServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTUVRenderingServiceClass) Alloc() DTUVRenderingService {
	rv := objc.SendIfResponds[DTUVRenderingService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTUVRenderingService._launchCLIFromPathMessageArgumentsEnvironmentError]
//   - [DTUVRenderingService.MessageReceived]
//   - [DTUVRenderingService.ProcessCommandFromMessageError]
//   - [DTUVRenderingService.ProcessConnectToPreviewHostFromMessageError]
//   - [DTUVRenderingService.ProcessForwardMessageFromMessageError]
//   - [DTUVRenderingService.ProcessMessageError]
//   - [DTUVRenderingService.ProcessStartCLIFromMessageError]
//   - [DTUVRenderingService.InitWithChannel]
type DTUVRenderingService struct {
	objectivec.Object
}

// DTUVRenderingServiceFromID constructs a [DTUVRenderingService] from an objc.ID.
func DTUVRenderingServiceFromID(id objc.ID) DTUVRenderingService {
	return DTUVRenderingService{objectivec.Object{ID: id}}
}

// NOTE: DTUVRenderingService embeds objectivec.Object because the parent type is
// unavailable, but IDTUVRenderingService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTUVRenderingService] class.
//
// # Methods
//
//   - [IDTUVRenderingService._launchCLIFromPathMessageArgumentsEnvironmentError]
//   - [IDTUVRenderingService.MessageReceived]
//   - [IDTUVRenderingService.ProcessCommandFromMessageError]
//   - [IDTUVRenderingService.ProcessConnectToPreviewHostFromMessageError]
//   - [IDTUVRenderingService.ProcessForwardMessageFromMessageError]
//   - [IDTUVRenderingService.ProcessMessageError]
//   - [IDTUVRenderingService.ProcessStartCLIFromMessageError]
//   - [IDTUVRenderingService.InitWithChannel]
type IDTUVRenderingService interface {
	IDTXService

	// Topic: Methods

	_launchCLIFromPathMessageArgumentsEnvironmentError(path objectivec.IObject, message objectivec.IObject, arguments objectivec.IObject, environment objectivec.IObject) (bool, error)
	MessageReceived(received objectivec.IObject)
	ProcessCommandFromMessageError(command objectivec.IObject, message objectivec.IObject) (bool, error)
	ProcessConnectToPreviewHostFromMessageError(message objectivec.IObject) (bool, error)
	ProcessForwardMessageFromMessageError(message objectivec.IObject) (bool, error)
	ProcessMessageError(message objectivec.IObject) (bool, error)
	ProcessStartCLIFromMessageError(message objectivec.IObject) (bool, error)
	InitWithChannel(channel objectivec.IObject) DTUVRenderingService
}

// Init initializes the instance.
func (d DTUVRenderingService) Init() DTUVRenderingService {
	rv := objc.SendIfResponds[DTUVRenderingService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTUVRenderingService) Autorelease() DTUVRenderingService {
	rv := objc.SendIfResponds[DTUVRenderingService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTUVRenderingService creates a new DTUVRenderingService instance.
func NewDTUVRenderingService() DTUVRenderingService {
	class := getDTUVRenderingServiceClass()
	rv := objc.SendIfResponds[DTUVRenderingService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTUVRenderingServiceWithChannel(channel objectivec.IObject) DTUVRenderingService {
	instance := getDTUVRenderingServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTUVRenderingService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTUVRenderingServiceFromID(rv)
}

func (d DTUVRenderingService) _launchCLIFromPathMessageArgumentsEnvironmentError(path objectivec.IObject, message objectivec.IObject, arguments objectivec.IObject, environment objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_launchCLIFromPath:message:arguments:environment:error:"), path, message, arguments, environment, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_launchCLIFromPath:message:arguments:environment:error: returned NO with nil NSError")
	}
	return rv, nil

}

// LaunchCLIFromPathMessageArgumentsEnvironmentError is an exported wrapper for the private method _launchCLIFromPathMessageArgumentsEnvironmentError.
func (d DTUVRenderingService) LaunchCLIFromPathMessageArgumentsEnvironmentError(path objectivec.IObject, message objectivec.IObject, arguments objectivec.IObject, environment objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_launchCLIFromPath:message:arguments:environment:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_launchCLIFromPath:message:arguments:environment:error:"}
		return false, err
	}
	return d._launchCLIFromPathMessageArgumentsEnvironmentError(path, message, arguments, environment)
}

// CanLaunchCLIFromPathMessageArgumentsEnvironmentError reports whether the receiver responds to the private selector _launchCLIFromPath:message:arguments:environment:error:.
func (d DTUVRenderingService) CanLaunchCLIFromPathMessageArgumentsEnvironmentError() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_launchCLIFromPath:message:arguments:environment:error:"))
}
func (d DTUVRenderingService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTUVRenderingService) ProcessCommandFromMessageError(command objectivec.IObject, message objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("processCommand:fromMessage:error:"), command, message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("processCommand:fromMessage:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DTUVRenderingService) ProcessConnectToPreviewHostFromMessageError(message objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("processConnectToPreviewHostFromMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("processConnectToPreviewHostFromMessage:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DTUVRenderingService) ProcessForwardMessageFromMessageError(message objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("processForwardMessageFromMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("processForwardMessageFromMessage:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DTUVRenderingService) ProcessMessageError(message objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("processMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("processMessage:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DTUVRenderingService) ProcessStartCLIFromMessageError(message objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("processStartCLIFromMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("processStartCLIFromMessage:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DTUVRenderingService) InitWithChannel(channel objectivec.IObject) DTUVRenderingService {
	rv := objc.SendIfResponds[DTUVRenderingService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTUVRenderingServiceClass DTUVRenderingServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTUVRenderingServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
