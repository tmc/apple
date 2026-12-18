// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSSignpostServiceRequest] class.
var (
	_PPSSignpostServiceRequestClass     PPSSignpostServiceRequestClass
	_PPSSignpostServiceRequestClassOnce sync.Once
)

func getPPSSignpostServiceRequestClass() PPSSignpostServiceRequestClass {
	_PPSSignpostServiceRequestClassOnce.Do(func() {
		_PPSSignpostServiceRequestClass = PPSSignpostServiceRequestClass{class: objc.GetClass("PPSSignpostServiceRequest")}
	})
	return _PPSSignpostServiceRequestClass
}

// GetPPSSignpostServiceRequestClass returns the class object for PPSSignpostServiceRequest.
func GetPPSSignpostServiceRequestClass() PPSSignpostServiceRequestClass {
	return getPPSSignpostServiceRequestClass()
}

type PPSSignpostServiceRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSSignpostServiceRequestClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSSignpostServiceRequestClass) Alloc() PPSSignpostServiceRequest {
	rv := objc.SendIfResponds[PPSSignpostServiceRequest](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PPSSignpostServiceRequest.EncodeWithCoder]
//   - [PPSSignpostServiceRequest.EndDate]
//   - [PPSSignpostServiceRequest.SetEndDate]
//   - [PPSSignpostServiceRequest.SourceURL]
//   - [PPSSignpostServiceRequest.SetSourceURL]
//   - [PPSSignpostServiceRequest.StartDate]
//   - [PPSSignpostServiceRequest.SetStartDate]
//   - [PPSSignpostServiceRequest.Type]
//   - [PPSSignpostServiceRequest.SetType]
//   - [PPSSignpostServiceRequest.Uuid]
//   - [PPSSignpostServiceRequest.InitWithCoder]
type PPSSignpostServiceRequest struct {
	objectivec.Object
}

// PPSSignpostServiceRequestFromID constructs a [PPSSignpostServiceRequest] from an objc.ID.
func PPSSignpostServiceRequestFromID(id objc.ID) PPSSignpostServiceRequest {
	return PPSSignpostServiceRequest{objectivec.Object{ID: id}}
}

// Ensure PPSSignpostServiceRequest implements IPPSSignpostServiceRequest.
var _ IPPSSignpostServiceRequest = PPSSignpostServiceRequest{}

// An interface definition for the [PPSSignpostServiceRequest] class.
//
// # Methods
//
//   - [IPPSSignpostServiceRequest.EncodeWithCoder]
//   - [IPPSSignpostServiceRequest.EndDate]
//   - [IPPSSignpostServiceRequest.SetEndDate]
//   - [IPPSSignpostServiceRequest.SourceURL]
//   - [IPPSSignpostServiceRequest.SetSourceURL]
//   - [IPPSSignpostServiceRequest.StartDate]
//   - [IPPSSignpostServiceRequest.SetStartDate]
//   - [IPPSSignpostServiceRequest.Type]
//   - [IPPSSignpostServiceRequest.SetType]
//   - [IPPSSignpostServiceRequest.Uuid]
//   - [IPPSSignpostServiceRequest.InitWithCoder]
type IPPSSignpostServiceRequest interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	EndDate() foundation.NSDate
	SetEndDate(value foundation.NSDate)
	SourceURL() foundation.NSURL
	SetSourceURL(value foundation.NSURL)
	StartDate() foundation.NSDate
	SetStartDate(value foundation.NSDate)
	Type() int32
	SetType(value int32)
	Uuid() foundation.NSUUID
	InitWithCoder(coder foundation.INSCoder) PPSSignpostServiceRequest
}

// Init initializes the instance.
func (p PPSSignpostServiceRequest) Init() PPSSignpostServiceRequest {
	rv := objc.SendIfResponds[PPSSignpostServiceRequest](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSSignpostServiceRequest) Autorelease() PPSSignpostServiceRequest {
	rv := objc.SendIfResponds[PPSSignpostServiceRequest](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSSignpostServiceRequest creates a new PPSSignpostServiceRequest instance.
func NewPPSSignpostServiceRequest() PPSSignpostServiceRequest {
	class := getPPSSignpostServiceRequestClass()
	rv := objc.SendIfResponds[PPSSignpostServiceRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPPSSignpostServiceRequestWithCoder(coder objectivec.IObject) PPSSignpostServiceRequest {
	instance := getPPSSignpostServiceRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PPSSignpostServiceRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PPSSignpostServiceRequestFromID(rv)
}

func (p PPSSignpostServiceRequest) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (p PPSSignpostServiceRequest) InitWithCoder(coder foundation.INSCoder) PPSSignpostServiceRequest {
	rv := objc.SendIfResponds[PPSSignpostServiceRequest](p.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_PPSSignpostServiceRequestClass PPSSignpostServiceRequestClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PPSSignpostServiceRequestClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (p PPSSignpostServiceRequest) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PPSSignpostServiceRequest) SetEndDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEndDate:"), value)
}
func (p PPSSignpostServiceRequest) SourceURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("sourceURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (p PPSSignpostServiceRequest) SetSourceURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSourceURL:"), value)
}
func (p PPSSignpostServiceRequest) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PPSSignpostServiceRequest) SetStartDate(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setStartDate:"), value)
}
func (p PPSSignpostServiceRequest) Type() int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("type"))
	return rv
}
func (p PPSSignpostServiceRequest) SetType(value int32) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setType:"), value)
}
func (p PPSSignpostServiceRequest) Uuid() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("uuid"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
