// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssetResponse] class.
var (
	_DTAssetResponseClass     DTAssetResponseClass
	_DTAssetResponseClassOnce sync.Once
)

func getDTAssetResponseClass() DTAssetResponseClass {
	_DTAssetResponseClassOnce.Do(func() {
		_DTAssetResponseClass = DTAssetResponseClass{class: objc.GetClass("DTAssetResponse")}
	})
	return _DTAssetResponseClass
}

// GetDTAssetResponseClass returns the class object for DTAssetResponse.
func GetDTAssetResponseClass() DTAssetResponseClass {
	return getDTAssetResponseClass()
}

type DTAssetResponseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssetResponseClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssetResponseClass) Alloc() DTAssetResponse {
	rv := objc.SendIfResponds[DTAssetResponse](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssetResponse.Data]
//   - [DTAssetResponse.EncodeWithCoder]
//   - [DTAssetResponse.Identifier]
//   - [DTAssetResponse.Message]
//   - [DTAssetResponse.InitWithCoder]
//   - [DTAssetResponse.InitWithIdentifierDataCompleted]
//   - [DTAssetResponse.IsCompleted]
type DTAssetResponse struct {
	objectivec.Object
}

// DTAssetResponseFromID constructs a [DTAssetResponse] from an objc.ID.
func DTAssetResponseFromID(id objc.ID) DTAssetResponse {
	return DTAssetResponse{objectivec.Object{ID: id}}
}

// Ensure DTAssetResponse implements IDTAssetResponse.
var _ IDTAssetResponse = DTAssetResponse{}

// An interface definition for the [DTAssetResponse] class.
//
// # Methods
//
//   - [IDTAssetResponse.Data]
//   - [IDTAssetResponse.EncodeWithCoder]
//   - [IDTAssetResponse.Identifier]
//   - [IDTAssetResponse.Message]
//   - [IDTAssetResponse.InitWithCoder]
//   - [IDTAssetResponse.InitWithIdentifierDataCompleted]
//   - [IDTAssetResponse.IsCompleted]
type IDTAssetResponse interface {
	objectivec.IObject

	// Topic: Methods

	Data() foundation.NSData
	EncodeWithCoder(coder foundation.INSCoder)
	Identifier() string
	Message() unsafe.Pointer
	InitWithCoder(coder foundation.INSCoder) DTAssetResponse
	InitWithIdentifierDataCompleted(identifier objectivec.IObject, data objectivec.IObject, completed bool) DTAssetResponse
	IsCompleted() bool
}

// Init initializes the instance.
func (d DTAssetResponse) Init() DTAssetResponse {
	rv := objc.SendIfResponds[DTAssetResponse](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssetResponse) Autorelease() DTAssetResponse {
	rv := objc.SendIfResponds[DTAssetResponse](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssetResponse creates a new DTAssetResponse instance.
func NewDTAssetResponse() DTAssetResponse {
	class := getDTAssetResponseClass()
	rv := objc.SendIfResponds[DTAssetResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTAssetResponseWithCoder(coder objectivec.IObject) DTAssetResponse {
	instance := getDTAssetResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTAssetResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTAssetResponseFromID(rv)
}

func NewDTAssetResponseWithIdentifierDataCompleted(identifier objectivec.IObject, data objectivec.IObject, completed bool) DTAssetResponse {
	instance := getDTAssetResponseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIdentifier:data:completed:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTAssetResponse{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIdentifier:data:completed:"), identifier, data, completed)
	return DTAssetResponseFromID(rv)
}

func (d DTAssetResponse) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DTAssetResponse) InitWithCoder(coder foundation.INSCoder) DTAssetResponse {
	rv := objc.SendIfResponds[DTAssetResponse](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (d DTAssetResponse) InitWithIdentifierDataCompleted(identifier objectivec.IObject, data objectivec.IObject, completed bool) DTAssetResponse {
	rv := objc.SendIfResponds[DTAssetResponse](d.ID, objc.Sel("initWithIdentifier:data:completed:"), identifier, data, completed)
	return rv
}

func (_DTAssetResponseClass DTAssetResponseClass) CompletedResponseWithIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTAssetResponseClass.class), objc.Sel("completedResponseWithIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}
func (_DTAssetResponseClass DTAssetResponseClass) ResponseWithIdentifierData(identifier objectivec.IObject, data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTAssetResponseClass.class), objc.Sel("responseWithIdentifier:data:"), identifier, data)
	return objectivec.Object{ID: rv}
}
func (_DTAssetResponseClass DTAssetResponseClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTAssetResponseClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DTAssetResponse) IsCompleted() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isCompleted"))
	return rv
}
func (d DTAssetResponse) Data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (d DTAssetResponse) Identifier() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("identifier"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetResponse) Message() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("message"))
	return rv
}
