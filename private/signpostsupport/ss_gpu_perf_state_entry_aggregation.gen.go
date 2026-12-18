// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSGpuPerfStateEntryAggregation] class.
var (
	_SSGpuPerfStateEntryAggregationClass     SSGpuPerfStateEntryAggregationClass
	_SSGpuPerfStateEntryAggregationClassOnce sync.Once
)

func getSSGpuPerfStateEntryAggregationClass() SSGpuPerfStateEntryAggregationClass {
	_SSGpuPerfStateEntryAggregationClassOnce.Do(func() {
		_SSGpuPerfStateEntryAggregationClass = SSGpuPerfStateEntryAggregationClass{class: objc.GetClass("SSGpuPerfStateEntryAggregation")}
	})
	return _SSGpuPerfStateEntryAggregationClass
}

// GetSSGpuPerfStateEntryAggregationClass returns the class object for SSGpuPerfStateEntryAggregation.
func GetSSGpuPerfStateEntryAggregationClass() SSGpuPerfStateEntryAggregationClass {
	return getSSGpuPerfStateEntryAggregationClass()
}

type SSGpuPerfStateEntryAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSGpuPerfStateEntryAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSGpuPerfStateEntryAggregationClass) Alloc() SSGpuPerfStateEntryAggregation {
	rv := objc.SendIfResponds[SSGpuPerfStateEntryAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSGpuPerfStateEntryAggregation._initWithState]
//   - [SSGpuPerfStateEntryAggregation.State]
//   - [SSGpuPerfStateEntryAggregation.SetState]
//   - [SSGpuPerfStateEntryAggregation.StateName]
type SSGpuPerfStateEntryAggregation struct {
	SSPSMEntryAggregation
}

// SSGpuPerfStateEntryAggregationFromID constructs a [SSGpuPerfStateEntryAggregation] from an objc.ID.
func SSGpuPerfStateEntryAggregationFromID(id objc.ID) SSGpuPerfStateEntryAggregation {
	return SSGpuPerfStateEntryAggregation{SSPSMEntryAggregation: SSPSMEntryAggregationFromID(id)}
}

// Ensure SSGpuPerfStateEntryAggregation implements ISSGpuPerfStateEntryAggregation.
var _ ISSGpuPerfStateEntryAggregation = SSGpuPerfStateEntryAggregation{}

// An interface definition for the [SSGpuPerfStateEntryAggregation] class.
//
// # Methods
//
//   - [ISSGpuPerfStateEntryAggregation._initWithState]
//   - [ISSGpuPerfStateEntryAggregation.State]
//   - [ISSGpuPerfStateEntryAggregation.SetState]
//   - [ISSGpuPerfStateEntryAggregation.StateName]
type ISSGpuPerfStateEntryAggregation interface {
	ISSPSMEntryAggregation

	// Topic: Methods

	_initWithState(state byte) objectivec.IObject
	State() byte
	SetState(value byte)
	StateName() string
}

// Init initializes the instance.
func (s SSGpuPerfStateEntryAggregation) Init() SSGpuPerfStateEntryAggregation {
	rv := objc.SendIfResponds[SSGpuPerfStateEntryAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSGpuPerfStateEntryAggregation) Autorelease() SSGpuPerfStateEntryAggregation {
	rv := objc.SendIfResponds[SSGpuPerfStateEntryAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSGpuPerfStateEntryAggregation creates a new SSGpuPerfStateEntryAggregation instance.
func NewSSGpuPerfStateEntryAggregation() SSGpuPerfStateEntryAggregation {
	class := getSSGpuPerfStateEntryAggregationClass()
	rv := objc.SendIfResponds[SSGpuPerfStateEntryAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSGpuPerfStateEntryAggregation) _initWithState(state byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithState:"), state)
	return objectivec.Object{ID: rv}
}

// InitWithState is an exported wrapper for the private method _initWithState.
func (s SSGpuPerfStateEntryAggregation) InitWithState(state byte) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithState:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithState:"}
		return nil, err
	}
	return s._initWithState(state), nil
}

// CanInitWithState reports whether the receiver responds to the private selector _initWithState:.
func (s SSGpuPerfStateEntryAggregation) CanInitWithState() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithState:"))
}

func (s SSGpuPerfStateEntryAggregation) State() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("state"))
	return rv
}
func (s SSGpuPerfStateEntryAggregation) SetState(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setState:"), value)
}
func (s SSGpuPerfStateEntryAggregation) StateName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stateName"))
	return foundation.NSStringFromID(rv).String()
}
