// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSGpuPowerControllerStateEntryAggregation] class.
var (
	_SSGpuPowerControllerStateEntryAggregationClass     SSGpuPowerControllerStateEntryAggregationClass
	_SSGpuPowerControllerStateEntryAggregationClassOnce sync.Once
)

func getSSGpuPowerControllerStateEntryAggregationClass() SSGpuPowerControllerStateEntryAggregationClass {
	_SSGpuPowerControllerStateEntryAggregationClassOnce.Do(func() {
		_SSGpuPowerControllerStateEntryAggregationClass = SSGpuPowerControllerStateEntryAggregationClass{class: objc.GetClass("SSGpuPowerControllerStateEntryAggregation")}
	})
	return _SSGpuPowerControllerStateEntryAggregationClass
}

// GetSSGpuPowerControllerStateEntryAggregationClass returns the class object for SSGpuPowerControllerStateEntryAggregation.
func GetSSGpuPowerControllerStateEntryAggregationClass() SSGpuPowerControllerStateEntryAggregationClass {
	return getSSGpuPowerControllerStateEntryAggregationClass()
}

type SSGpuPowerControllerStateEntryAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSGpuPowerControllerStateEntryAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSGpuPowerControllerStateEntryAggregationClass) Alloc() SSGpuPowerControllerStateEntryAggregation {
	rv := objc.SendIfResponds[SSGpuPowerControllerStateEntryAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSGpuPowerControllerStateEntryAggregation._initWithState]
//   - [SSGpuPowerControllerStateEntryAggregation.State]
//   - [SSGpuPowerControllerStateEntryAggregation.SetState]
//   - [SSGpuPowerControllerStateEntryAggregation.StateName]
type SSGpuPowerControllerStateEntryAggregation struct {
	SSPSMEntryAggregation
}

// SSGpuPowerControllerStateEntryAggregationFromID constructs a [SSGpuPowerControllerStateEntryAggregation] from an objc.ID.
func SSGpuPowerControllerStateEntryAggregationFromID(id objc.ID) SSGpuPowerControllerStateEntryAggregation {
	return SSGpuPowerControllerStateEntryAggregation{SSPSMEntryAggregation: SSPSMEntryAggregationFromID(id)}
}

// Ensure SSGpuPowerControllerStateEntryAggregation implements ISSGpuPowerControllerStateEntryAggregation.
var _ ISSGpuPowerControllerStateEntryAggregation = SSGpuPowerControllerStateEntryAggregation{}

// An interface definition for the [SSGpuPowerControllerStateEntryAggregation] class.
//
// # Methods
//
//   - [ISSGpuPowerControllerStateEntryAggregation._initWithState]
//   - [ISSGpuPowerControllerStateEntryAggregation.State]
//   - [ISSGpuPowerControllerStateEntryAggregation.SetState]
//   - [ISSGpuPowerControllerStateEntryAggregation.StateName]
type ISSGpuPowerControllerStateEntryAggregation interface {
	ISSPSMEntryAggregation

	// Topic: Methods

	_initWithState(state byte) objectivec.IObject
	State() byte
	SetState(value byte)
	StateName() string
}

// Init initializes the instance.
func (s SSGpuPowerControllerStateEntryAggregation) Init() SSGpuPowerControllerStateEntryAggregation {
	rv := objc.SendIfResponds[SSGpuPowerControllerStateEntryAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSGpuPowerControllerStateEntryAggregation) Autorelease() SSGpuPowerControllerStateEntryAggregation {
	rv := objc.SendIfResponds[SSGpuPowerControllerStateEntryAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSGpuPowerControllerStateEntryAggregation creates a new SSGpuPowerControllerStateEntryAggregation instance.
func NewSSGpuPowerControllerStateEntryAggregation() SSGpuPowerControllerStateEntryAggregation {
	class := getSSGpuPowerControllerStateEntryAggregationClass()
	rv := objc.SendIfResponds[SSGpuPowerControllerStateEntryAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSGpuPowerControllerStateEntryAggregation) _initWithState(state byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithState:"), state)
	return objectivec.Object{ID: rv}
}

// InitWithState is an exported wrapper for the private method _initWithState.
func (s SSGpuPowerControllerStateEntryAggregation) InitWithState(state byte) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithState:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithState:"}
		return nil, err
	}
	return s._initWithState(state), nil
}

// CanInitWithState reports whether the receiver responds to the private selector _initWithState:.
func (s SSGpuPowerControllerStateEntryAggregation) CanInitWithState() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithState:"))
}

func (s SSGpuPowerControllerStateEntryAggregation) State() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("state"))
	return rv
}
func (s SSGpuPowerControllerStateEntryAggregation) SetState(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setState:"), value)
}
func (s SSGpuPowerControllerStateEntryAggregation) StateName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stateName"))
	return foundation.NSStringFromID(rv).String()
}
