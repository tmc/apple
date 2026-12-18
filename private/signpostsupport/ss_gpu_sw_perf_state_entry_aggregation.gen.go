// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSGpuSwPerfStateEntryAggregation] class.
var (
	_SSGpuSwPerfStateEntryAggregationClass     SSGpuSwPerfStateEntryAggregationClass
	_SSGpuSwPerfStateEntryAggregationClassOnce sync.Once
)

func getSSGpuSwPerfStateEntryAggregationClass() SSGpuSwPerfStateEntryAggregationClass {
	_SSGpuSwPerfStateEntryAggregationClassOnce.Do(func() {
		_SSGpuSwPerfStateEntryAggregationClass = SSGpuSwPerfStateEntryAggregationClass{class: objc.GetClass("SSGpuSwPerfStateEntryAggregation")}
	})
	return _SSGpuSwPerfStateEntryAggregationClass
}

// GetSSGpuSwPerfStateEntryAggregationClass returns the class object for SSGpuSwPerfStateEntryAggregation.
func GetSSGpuSwPerfStateEntryAggregationClass() SSGpuSwPerfStateEntryAggregationClass {
	return getSSGpuSwPerfStateEntryAggregationClass()
}

type SSGpuSwPerfStateEntryAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSGpuSwPerfStateEntryAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSGpuSwPerfStateEntryAggregationClass) Alloc() SSGpuSwPerfStateEntryAggregation {
	rv := objc.SendIfResponds[SSGpuSwPerfStateEntryAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSGpuSwPerfStateEntryAggregation._initWithState]
//   - [SSGpuSwPerfStateEntryAggregation.State]
//   - [SSGpuSwPerfStateEntryAggregation.SetState]
//   - [SSGpuSwPerfStateEntryAggregation.StateName]
type SSGpuSwPerfStateEntryAggregation struct {
	SSPSMEntryAggregation
}

// SSGpuSwPerfStateEntryAggregationFromID constructs a [SSGpuSwPerfStateEntryAggregation] from an objc.ID.
func SSGpuSwPerfStateEntryAggregationFromID(id objc.ID) SSGpuSwPerfStateEntryAggregation {
	return SSGpuSwPerfStateEntryAggregation{SSPSMEntryAggregation: SSPSMEntryAggregationFromID(id)}
}

// Ensure SSGpuSwPerfStateEntryAggregation implements ISSGpuSwPerfStateEntryAggregation.
var _ ISSGpuSwPerfStateEntryAggregation = SSGpuSwPerfStateEntryAggregation{}

// An interface definition for the [SSGpuSwPerfStateEntryAggregation] class.
//
// # Methods
//
//   - [ISSGpuSwPerfStateEntryAggregation._initWithState]
//   - [ISSGpuSwPerfStateEntryAggregation.State]
//   - [ISSGpuSwPerfStateEntryAggregation.SetState]
//   - [ISSGpuSwPerfStateEntryAggregation.StateName]
type ISSGpuSwPerfStateEntryAggregation interface {
	ISSPSMEntryAggregation

	// Topic: Methods

	_initWithState(state byte) objectivec.IObject
	State() byte
	SetState(value byte)
	StateName() string
}

// Init initializes the instance.
func (s SSGpuSwPerfStateEntryAggregation) Init() SSGpuSwPerfStateEntryAggregation {
	rv := objc.SendIfResponds[SSGpuSwPerfStateEntryAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSGpuSwPerfStateEntryAggregation) Autorelease() SSGpuSwPerfStateEntryAggregation {
	rv := objc.SendIfResponds[SSGpuSwPerfStateEntryAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSGpuSwPerfStateEntryAggregation creates a new SSGpuSwPerfStateEntryAggregation instance.
func NewSSGpuSwPerfStateEntryAggregation() SSGpuSwPerfStateEntryAggregation {
	class := getSSGpuSwPerfStateEntryAggregationClass()
	rv := objc.SendIfResponds[SSGpuSwPerfStateEntryAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSGpuSwPerfStateEntryAggregation) _initWithState(state byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithState:"), state)
	return objectivec.Object{ID: rv}
}

// InitWithState is an exported wrapper for the private method _initWithState.
func (s SSGpuSwPerfStateEntryAggregation) InitWithState(state byte) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithState:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithState:"}
		return nil, err
	}
	return s._initWithState(state), nil
}

// CanInitWithState reports whether the receiver responds to the private selector _initWithState:.
func (s SSGpuSwPerfStateEntryAggregation) CanInitWithState() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithState:"))
}

func (s SSGpuSwPerfStateEntryAggregation) State() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("state"))
	return rv
}
func (s SSGpuSwPerfStateEntryAggregation) SetState(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setState:"), value)
}
func (s SSGpuSwPerfStateEntryAggregation) StateName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stateName"))
	return foundation.NSStringFromID(rv).String()
}
