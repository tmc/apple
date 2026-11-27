// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PBRequest] class.
var (
	_PBRequestClass     PBRequestClass
	_PBRequestClassOnce sync.Once
)

func getPBRequestClass() PBRequestClass {
	_PBRequestClassOnce.Do(func() {
		_PBRequestClass = PBRequestClass{class: objc.GetClass("PBRequest")}
	})
	return _PBRequestClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetPBRequestClass returns the class object for PBRequest.
func GetPBRequestClass() PBRequestClass {
	return getPBRequestClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type PBRequestClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (pc PBRequestClass) Class() objc.Class {
	return pc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (pc PBRequestClass) Alloc() PBRequest {
	rv := objc.SendIfResponds[PBRequest](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// A parent class referenced by other CoreML classes. [Full Topic]
type PBRequest struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PBRequestFromID constructs a [PBRequest] from an objc.ID.
//
// A parent class referenced by other CoreML classes.
func PBRequestFromID(id objc.ID) PBRequest {
	return PBRequest{objectivec.Object{ID: id}}
}

// Ensure PBRequest implements IPBRequest.
var _ IPBRequest = PBRequest{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [PBRequest] class.
type IPBRequest interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (p PBRequest) Init() PBRequest {
	rv := objc.SendIfResponds[PBRequest](p.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (p PBRequest) Autorelease() PBRequest {
	rv := objc.SendIfResponds[PBRequest](p.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewPBRequest creates a new PBRequest instance.
func NewPBRequest() PBRequest {
	class := getPBRequestClass()
	rv := objc.SendIfResponds[PBRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}
