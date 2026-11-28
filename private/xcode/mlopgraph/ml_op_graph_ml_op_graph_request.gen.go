// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphMLOpGraphRequest] class.
var (
	_MLOpGraphMLOpGraphRequestClass     MLOpGraphMLOpGraphRequestClass
	_MLOpGraphMLOpGraphRequestClassOnce sync.Once
)

func getMLOpGraphMLOpGraphRequestClass() MLOpGraphMLOpGraphRequestClass {
	_MLOpGraphMLOpGraphRequestClassOnce.Do(func() {
		_MLOpGraphMLOpGraphRequestClass = MLOpGraphMLOpGraphRequestClass{class: objc.GetClass("MLOpGraph.MLOpGraphRequest")}
	})
	return _MLOpGraphMLOpGraphRequestClass
}

// GetMLOpGraphMLOpGraphRequestClass returns the class object for MLOpGraph.MLOpGraphRequest.
func GetMLOpGraphMLOpGraphRequestClass() MLOpGraphMLOpGraphRequestClass {
	return getMLOpGraphMLOpGraphRequestClass()
}

type MLOpGraphMLOpGraphRequestClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphMLOpGraphRequestClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphMLOpGraphRequestClass) Alloc() MLOpGraphMLOpGraphRequest {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphRequest](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphMLOpGraphRequest struct {
	objectivec.Object
}

// MLOpGraphMLOpGraphRequestFromID constructs a [MLOpGraphMLOpGraphRequest] from an objc.ID.
func MLOpGraphMLOpGraphRequestFromID(id objc.ID) MLOpGraphMLOpGraphRequest {
	return MLOpGraphMLOpGraphRequest{objectivec.Object{ID: id}}
}

// Ensure MLOpGraphMLOpGraphRequest implements IMLOpGraphMLOpGraphRequest.
var _ IMLOpGraphMLOpGraphRequest = MLOpGraphMLOpGraphRequest{}

// An interface definition for the [MLOpGraphMLOpGraphRequest] class.
type IMLOpGraphMLOpGraphRequest interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphMLOpGraphRequest) Autorelease() MLOpGraphMLOpGraphRequest {
	rv := objc.SendIfResponds[MLOpGraphMLOpGraphRequest](m.ID, objc.Sel("autorelease"))
	return rv
}
