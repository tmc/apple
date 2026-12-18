// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMAggregation] class.
var (
	_SSPSMAggregationClass     SSPSMAggregationClass
	_SSPSMAggregationClassOnce sync.Once
)

func getSSPSMAggregationClass() SSPSMAggregationClass {
	_SSPSMAggregationClassOnce.Do(func() {
		_SSPSMAggregationClass = SSPSMAggregationClass{class: objc.GetClass("SSPSMAggregation")}
	})
	return _SSPSMAggregationClass
}

// GetSSPSMAggregationClass returns the class object for SSPSMAggregation.
func GetSSPSMAggregationClass() SSPSMAggregationClass {
	return getSSPSMAggregationClass()
}

type SSPSMAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMAggregationClass) Alloc() SSPSMAggregation {
	rv := objc.SendIfResponds[SSPSMAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMAggregation.AddMetrics]
//   - [SSPSMAggregation.DictionaryRepresentation]
//   - [SSPSMAggregation.HighCadenceAggregation]
//   - [SSPSMAggregation.SetHighCadenceAggregation]
//   - [SSPSMAggregation.JsonDescription]
//   - [SSPSMAggregation.MediumCadenceAggregation]
//   - [SSPSMAggregation.SetMediumCadenceAggregation]
//   - [SSPSMAggregation.InitRetainingSlices]
//   - [SSPSMAggregation.DebugDescription]
//   - [SSPSMAggregation.Description]
//   - [SSPSMAggregation.Hash]
//   - [SSPSMAggregation.Superclass]
type SSPSMAggregation struct {
	objectivec.Object
}

// SSPSMAggregationFromID constructs a [SSPSMAggregation] from an objc.ID.
func SSPSMAggregationFromID(id objc.ID) SSPSMAggregation {
	return SSPSMAggregation{objectivec.Object{ID: id}}
}

// Ensure SSPSMAggregation implements ISSPSMAggregation.
var _ ISSPSMAggregation = SSPSMAggregation{}

// An interface definition for the [SSPSMAggregation] class.
//
// # Methods
//
//   - [ISSPSMAggregation.AddMetrics]
//   - [ISSPSMAggregation.DictionaryRepresentation]
//   - [ISSPSMAggregation.HighCadenceAggregation]
//   - [ISSPSMAggregation.SetHighCadenceAggregation]
//   - [ISSPSMAggregation.JsonDescription]
//   - [ISSPSMAggregation.MediumCadenceAggregation]
//   - [ISSPSMAggregation.SetMediumCadenceAggregation]
//   - [ISSPSMAggregation.InitRetainingSlices]
//   - [ISSPSMAggregation.DebugDescription]
//   - [ISSPSMAggregation.Description]
//   - [ISSPSMAggregation.Hash]
//   - [ISSPSMAggregation.Superclass]
type ISSPSMAggregation interface {
	objectivec.IObject

	// Topic: Methods

	AddMetrics(metrics objectivec.IObject)
	DictionaryRepresentation() objectivec.IObject
	HighCadenceAggregation() ISSHighCadenceAggregation
	SetHighCadenceAggregation(value ISSHighCadenceAggregation)
	JsonDescription(description uint64) objectivec.IObject
	MediumCadenceAggregation() ISSMediumCadenceAggregation
	SetMediumCadenceAggregation(value ISSMediumCadenceAggregation)
	InitRetainingSlices(slices bool) SSPSMAggregation
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSPSMAggregation) Init() SSPSMAggregation {
	rv := objc.SendIfResponds[SSPSMAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMAggregation) Autorelease() SSPSMAggregation {
	rv := objc.SendIfResponds[SSPSMAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMAggregation creates a new SSPSMAggregation instance.
func NewSSPSMAggregation() SSPSMAggregation {
	class := getSSPSMAggregationClass()
	rv := objc.SendIfResponds[SSPSMAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMAggregationRetainingSlices(slices bool) SSPSMAggregation {
	instance := getSSPSMAggregationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initRetainingSlices:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMAggregation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initRetainingSlices:"), slices)
	return SSPSMAggregationFromID(rv)
}

func (s SSPSMAggregation) AddMetrics(metrics objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addMetrics:"), metrics)
}
func (s SSPSMAggregation) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMAggregation) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSPSMAggregation) InitRetainingSlices(slices bool) SSPSMAggregation {
	rv := objc.SendIfResponds[SSPSMAggregation](s.ID, objc.Sel("initRetainingSlices:"), slices)
	return rv
}

func (s SSPSMAggregation) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSPSMAggregation) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSPSMAggregation) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSPSMAggregation) HighCadenceAggregation() ISSHighCadenceAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("highCadenceAggregation"))
	return SSHighCadenceAggregationFromID(objc.ID(rv))
}
func (s SSPSMAggregation) SetHighCadenceAggregation(value ISSHighCadenceAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setHighCadenceAggregation:"), value)
}
func (s SSPSMAggregation) MediumCadenceAggregation() ISSMediumCadenceAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mediumCadenceAggregation"))
	return SSMediumCadenceAggregationFromID(objc.ID(rv))
}
func (s SSPSMAggregation) SetMediumCadenceAggregation(value ISSMediumCadenceAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setMediumCadenceAggregation:"), value)
}
func (s SSPSMAggregation) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
