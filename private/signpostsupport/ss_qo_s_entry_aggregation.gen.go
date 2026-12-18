// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSQoSEntryAggregation] class.
var (
	_SSQoSEntryAggregationClass     SSQoSEntryAggregationClass
	_SSQoSEntryAggregationClassOnce sync.Once
)

func getSSQoSEntryAggregationClass() SSQoSEntryAggregationClass {
	_SSQoSEntryAggregationClassOnce.Do(func() {
		_SSQoSEntryAggregationClass = SSQoSEntryAggregationClass{class: objc.GetClass("SSQoSEntryAggregation")}
	})
	return _SSQoSEntryAggregationClass
}

// GetSSQoSEntryAggregationClass returns the class object for SSQoSEntryAggregation.
func GetSSQoSEntryAggregationClass() SSQoSEntryAggregationClass {
	return getSSQoSEntryAggregationClass()
}

type SSQoSEntryAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSQoSEntryAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSQoSEntryAggregationClass) Alloc() SSQoSEntryAggregation {
	rv := objc.SendIfResponds[SSQoSEntryAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSQoSEntryAggregation._initWithQoSClass]
//   - [SSQoSEntryAggregation.QosClass]
//   - [SSQoSEntryAggregation.SetQosClass]
//   - [SSQoSEntryAggregation.QosClassName]
//   - [SSQoSEntryAggregation.QosPriority]
type SSQoSEntryAggregation struct {
	SSPSMEntryAggregation
}

// SSQoSEntryAggregationFromID constructs a [SSQoSEntryAggregation] from an objc.ID.
func SSQoSEntryAggregationFromID(id objc.ID) SSQoSEntryAggregation {
	return SSQoSEntryAggregation{SSPSMEntryAggregation: SSPSMEntryAggregationFromID(id)}
}

// Ensure SSQoSEntryAggregation implements ISSQoSEntryAggregation.
var _ ISSQoSEntryAggregation = SSQoSEntryAggregation{}

// An interface definition for the [SSQoSEntryAggregation] class.
//
// # Methods
//
//   - [ISSQoSEntryAggregation._initWithQoSClass]
//   - [ISSQoSEntryAggregation.QosClass]
//   - [ISSQoSEntryAggregation.SetQosClass]
//   - [ISSQoSEntryAggregation.QosClassName]
//   - [ISSQoSEntryAggregation.QosPriority]
type ISSQoSEntryAggregation interface {
	ISSPSMEntryAggregation

	// Topic: Methods

	_initWithQoSClass(sClass byte) objectivec.IObject
	QosClass() byte
	SetQosClass(value byte)
	QosClassName() string
	QosPriority() int32
}

// Init initializes the instance.
func (s SSQoSEntryAggregation) Init() SSQoSEntryAggregation {
	rv := objc.SendIfResponds[SSQoSEntryAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSQoSEntryAggregation) Autorelease() SSQoSEntryAggregation {
	rv := objc.SendIfResponds[SSQoSEntryAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSQoSEntryAggregation creates a new SSQoSEntryAggregation instance.
func NewSSQoSEntryAggregation() SSQoSEntryAggregation {
	class := getSSQoSEntryAggregationClass()
	rv := objc.SendIfResponds[SSQoSEntryAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSQoSEntryAggregation) _initWithQoSClass(sClass byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithQoSClass:"), sClass)
	return objectivec.Object{ID: rv}
}

// InitWithQoSClass is an exported wrapper for the private method _initWithQoSClass.
func (s SSQoSEntryAggregation) InitWithQoSClass(sClass byte) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithQoSClass:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithQoSClass:"}
		return nil, err
	}
	return s._initWithQoSClass(sClass), nil
}

// CanInitWithQoSClass reports whether the receiver responds to the private selector _initWithQoSClass:.
func (s SSQoSEntryAggregation) CanInitWithQoSClass() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithQoSClass:"))
}

func (s SSQoSEntryAggregation) QosClass() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("qosClass"))
	return rv
}
func (s SSQoSEntryAggregation) SetQosClass(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setQosClass:"), value)
}
func (s SSQoSEntryAggregation) QosClassName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("qosClassName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSQoSEntryAggregation) QosPriority() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("qosPriority"))
	return rv
}
