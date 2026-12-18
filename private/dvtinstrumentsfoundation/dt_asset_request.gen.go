// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssetRequest] class.
var (
	_DTAssetRequestClass     DTAssetRequestClass
	_DTAssetRequestClassOnce sync.Once
)

func getDTAssetRequestClass() DTAssetRequestClass {
	_DTAssetRequestClassOnce.Do(func() {
		_DTAssetRequestClass = DTAssetRequestClass{class: objc.GetClass("DTAssetRequest")}
	})
	return _DTAssetRequestClass
}

// GetDTAssetRequestClass returns the class object for DTAssetRequest.
func GetDTAssetRequestClass() DTAssetRequestClass {
	return getDTAssetRequestClass()
}

type DTAssetRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssetRequestClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssetRequestClass) Alloc() DTAssetRequest {
	rv := objc.SendIfResponds[DTAssetRequest](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssetRequest.AssetPath]
//   - [DTAssetRequest.EncodeWithCoder]
//   - [DTAssetRequest.Identifier]
//   - [DTAssetRequest.Message]
//   - [DTAssetRequest.InitWithCoder]
//   - [DTAssetRequest.InitWithIdentifierPath]
type DTAssetRequest struct {
	objectivec.Object
}

// DTAssetRequestFromID constructs a [DTAssetRequest] from an objc.ID.
func DTAssetRequestFromID(id objc.ID) DTAssetRequest {
	return DTAssetRequest{objectivec.Object{ID: id}}
}

// Ensure DTAssetRequest implements IDTAssetRequest.
var _ IDTAssetRequest = DTAssetRequest{}

// An interface definition for the [DTAssetRequest] class.
//
// # Methods
//
//   - [IDTAssetRequest.AssetPath]
//   - [IDTAssetRequest.EncodeWithCoder]
//   - [IDTAssetRequest.Identifier]
//   - [IDTAssetRequest.Message]
//   - [IDTAssetRequest.InitWithCoder]
//   - [IDTAssetRequest.InitWithIdentifierPath]
type IDTAssetRequest interface {
	objectivec.IObject

	// Topic: Methods

	AssetPath() string
	EncodeWithCoder(coder foundation.INSCoder)
	Identifier() string
	Message() unsafe.Pointer
	InitWithCoder(coder foundation.INSCoder) DTAssetRequest
	InitWithIdentifierPath(identifier objectivec.IObject, path objectivec.IObject) DTAssetRequest
}

// Init initializes the instance.
func (d DTAssetRequest) Init() DTAssetRequest {
	rv := objc.SendIfResponds[DTAssetRequest](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssetRequest) Autorelease() DTAssetRequest {
	rv := objc.SendIfResponds[DTAssetRequest](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssetRequest creates a new DTAssetRequest instance.
func NewDTAssetRequest() DTAssetRequest {
	class := getDTAssetRequestClass()
	rv := objc.SendIfResponds[DTAssetRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTAssetRequestWithCoder(coder objectivec.IObject) DTAssetRequest {
	instance := getDTAssetRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTAssetRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTAssetRequestFromID(rv)
}

func NewDTAssetRequestWithIdentifierPath(identifier objectivec.IObject, path objectivec.IObject) DTAssetRequest {
	instance := getDTAssetRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIdentifier:path:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTAssetRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIdentifier:path:"), identifier, path)
	return DTAssetRequestFromID(rv)
}

func (d DTAssetRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DTAssetRequest) InitWithCoder(coder foundation.INSCoder) DTAssetRequest {
	rv := objc.SendIfResponds[DTAssetRequest](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (d DTAssetRequest) InitWithIdentifierPath(identifier objectivec.IObject, path objectivec.IObject) DTAssetRequest {
	rv := objc.SendIfResponds[DTAssetRequest](d.ID, objc.Sel("initWithIdentifier:path:"), identifier, path)
	return rv
}

func (_DTAssetRequestClass DTAssetRequestClass) RequestWithIdentifierPath(identifier objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTAssetRequestClass.class), objc.Sel("requestWithIdentifier:path:"), identifier, path)
	return objectivec.Object{ID: rv}
}
func (_DTAssetRequestClass DTAssetRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DTAssetRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DTAssetRequest) AssetPath() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("assetPath"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetRequest) Identifier() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("identifier"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetRequest) Message() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("message"))
	return rv
}
