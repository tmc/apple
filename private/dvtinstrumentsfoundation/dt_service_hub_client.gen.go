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

// The class instance for the [DTServiceHubClient] class.
var (
	_DTServiceHubClientClass     DTServiceHubClientClass
	_DTServiceHubClientClassOnce sync.Once
)

func getDTServiceHubClientClass() DTServiceHubClientClass {
	_DTServiceHubClientClassOnce.Do(func() {
		_DTServiceHubClientClass = DTServiceHubClientClass{class: objc.GetClass("DTServiceHubClient")}
	})
	return _DTServiceHubClientClass
}

// GetDTServiceHubClientClass returns the class object for DTServiceHubClient.
func GetDTServiceHubClientClass() DTServiceHubClientClass {
	return getDTServiceHubClientClass()
}

type DTServiceHubClientClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTServiceHubClientClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTServiceHubClientClass) Alloc() DTServiceHubClient {
	rv := objc.SendIfResponds[DTServiceHubClient](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTServiceHubClient struct {
	objectivec.Object
}

// DTServiceHubClientFromID constructs a [DTServiceHubClient] from an objc.ID.
func DTServiceHubClientFromID(id objc.ID) DTServiceHubClient {
	return DTServiceHubClient{objectivec.Object{ID: id}}
}

// Ensure DTServiceHubClient implements IDTServiceHubClient.
var _ IDTServiceHubClient = DTServiceHubClient{}

// An interface definition for the [DTServiceHubClient] class.
type IDTServiceHubClient interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DTServiceHubClient) Init() DTServiceHubClient {
	rv := objc.SendIfResponds[DTServiceHubClient](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTServiceHubClient) Autorelease() DTServiceHubClient {
	rv := objc.SendIfResponds[DTServiceHubClient](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTServiceHubClient creates a new DTServiceHubClient instance.
func NewDTServiceHubClient() DTServiceHubClient {
	class := getDTServiceHubClientClass()
	rv := objc.SendIfResponds[DTServiceHubClient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_DTServiceHubClientClass DTServiceHubClientClass) BlessSimulatorServiceHubError(hub objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_DTServiceHubClientClass.class), objc.Sel("blessSimulatorServiceHub:error:"), hub, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("blessSimulatorServiceHub:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (_DTServiceHubClientClass DTServiceHubClientClass) LocalConnectionWithAuthorization(authorization AuthorizationOpaqueRefRef) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTServiceHubClientClass.class), objc.Sel("localConnectionWithAuthorization:"), authorization)
	return objectivec.Object{ID: rv}
}
func (_DTServiceHubClientClass DTServiceHubClientClass) LocalConnectionWithAuthorizationReturningServerPid(authorization AuthorizationOpaqueRefRef, pid *int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTServiceHubClientClass.class), objc.Sel("localConnectionWithAuthorization:returningServerPid:"), authorization, pid)
	return objectivec.Object{ID: rv}
}
func (_DTServiceHubClientClass DTServiceHubClientClass) LocalConnectionWithAuthorizationReturningServerPidError(authorization AuthorizationOpaqueRefRef, pid *int32) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTServiceHubClientClass.class), objc.Sel("localConnectionWithAuthorization:returningServerPid:error:"), authorization, pid, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_DTServiceHubClientClass DTServiceHubClientClass) LocalDeviceConnectionWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTServiceHubClientClass.class), objc.Sel("localDeviceConnectionWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_DTServiceHubClientClass DTServiceHubClientClass) LocalDeviceConnectionWithErrorReturningServerPid(error_ []objectivec.IObject, pid *int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTServiceHubClientClass.class), objc.Sel("localDeviceConnectionWithError:returningServerPid:"), objectivec.IObjectSliceToNSArray(error_), pid)
	return objectivec.Object{ID: rv}
}
func (_DTServiceHubClientClass DTServiceHubClientClass) ServiceHubBinaryPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTServiceHubClientClass.class), objc.Sel("serviceHubBinaryPath"))
	return objectivec.Object{ID: rv}
}
