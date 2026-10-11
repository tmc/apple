// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphRequest] class.
var (
	_MLOpGraphRequestClass     MLOpGraphRequestClass
	_MLOpGraphRequestClassOnce sync.Once
)

func getMLOpGraphRequestClass() MLOpGraphRequestClass {
	_MLOpGraphRequestClassOnce.Do(func() {
		_MLOpGraphRequestClass = MLOpGraphRequestClass{class: objc.GetClass("_TtC9MLOpGraph16MLOpGraphRequest")}
	})
	return _MLOpGraphRequestClass
}

// GetMLOpGraphRequestClass returns the class object for _TtC9MLOpGraph16MLOpGraphRequest.
func GetMLOpGraphRequestClass() MLOpGraphRequestClass {
	return getMLOpGraphRequestClass()
}

type MLOpGraphRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphRequestClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphRequestClass) Alloc() MLOpGraphRequest {
	rv := objc.SendIfResponds[MLOpGraphRequest](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphRequest struct {
	objectivec.Object
}

// MLOpGraphRequestFromID constructs a [MLOpGraphRequest] from an objc.ID.
func MLOpGraphRequestFromID(id objc.ID) MLOpGraphRequest {
	return MLOpGraphRequest{objectivec.Object{ID: id}}
}

// NOTE: MLOpGraphRequest struct embeds objectivec.Object (parent type unavailable) but
// IMLOpGraphRequest embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpGraphRequest] class.
type IMLOpGraphRequest interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphRequest) Init() MLOpGraphRequest {
	rv := objc.SendIfResponds[MLOpGraphRequest](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphRequest) Autorelease() MLOpGraphRequest {
	rv := objc.SendIfResponds[MLOpGraphRequest](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphRequest creates a new MLOpGraphRequest instance.
func NewMLOpGraphRequest() MLOpGraphRequest {
	class := getMLOpGraphRequestClass()
	rv := objc.SendIfResponds[MLOpGraphRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}
