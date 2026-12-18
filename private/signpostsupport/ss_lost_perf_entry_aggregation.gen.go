// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSLostPerfEntryAggregation] class.
var (
	_SSLostPerfEntryAggregationClass     SSLostPerfEntryAggregationClass
	_SSLostPerfEntryAggregationClassOnce sync.Once
)

func getSSLostPerfEntryAggregationClass() SSLostPerfEntryAggregationClass {
	_SSLostPerfEntryAggregationClassOnce.Do(func() {
		_SSLostPerfEntryAggregationClass = SSLostPerfEntryAggregationClass{class: objc.GetClass("SSLostPerfEntryAggregation")}
	})
	return _SSLostPerfEntryAggregationClass
}

// GetSSLostPerfEntryAggregationClass returns the class object for SSLostPerfEntryAggregation.
func GetSSLostPerfEntryAggregationClass() SSLostPerfEntryAggregationClass {
	return getSSLostPerfEntryAggregationClass()
}

type SSLostPerfEntryAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSLostPerfEntryAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSLostPerfEntryAggregationClass) Alloc() SSLostPerfEntryAggregation {
	rv := objc.SendIfResponds[SSLostPerfEntryAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSLostPerfEntryAggregation._initWithReason]
//   - [SSLostPerfEntryAggregation.Reason]
//   - [SSLostPerfEntryAggregation.SetReason]
//   - [SSLostPerfEntryAggregation.ReasonName]
type SSLostPerfEntryAggregation struct {
	SSPSMEntryAggregation
}

// SSLostPerfEntryAggregationFromID constructs a [SSLostPerfEntryAggregation] from an objc.ID.
func SSLostPerfEntryAggregationFromID(id objc.ID) SSLostPerfEntryAggregation {
	return SSLostPerfEntryAggregation{SSPSMEntryAggregation: SSPSMEntryAggregationFromID(id)}
}

// Ensure SSLostPerfEntryAggregation implements ISSLostPerfEntryAggregation.
var _ ISSLostPerfEntryAggregation = SSLostPerfEntryAggregation{}

// An interface definition for the [SSLostPerfEntryAggregation] class.
//
// # Methods
//
//   - [ISSLostPerfEntryAggregation._initWithReason]
//   - [ISSLostPerfEntryAggregation.Reason]
//   - [ISSLostPerfEntryAggregation.SetReason]
//   - [ISSLostPerfEntryAggregation.ReasonName]
type ISSLostPerfEntryAggregation interface {
	ISSPSMEntryAggregation

	// Topic: Methods

	_initWithReason(reason byte) objectivec.IObject
	Reason() byte
	SetReason(value byte)
	ReasonName() string
}

// Init initializes the instance.
func (s SSLostPerfEntryAggregation) Init() SSLostPerfEntryAggregation {
	rv := objc.SendIfResponds[SSLostPerfEntryAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSLostPerfEntryAggregation) Autorelease() SSLostPerfEntryAggregation {
	rv := objc.SendIfResponds[SSLostPerfEntryAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSLostPerfEntryAggregation creates a new SSLostPerfEntryAggregation instance.
func NewSSLostPerfEntryAggregation() SSLostPerfEntryAggregation {
	class := getSSLostPerfEntryAggregationClass()
	rv := objc.SendIfResponds[SSLostPerfEntryAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSLostPerfEntryAggregation) _initWithReason(reason byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithReason:"), reason)
	return objectivec.Object{ID: rv}
}

// InitWithReason is an exported wrapper for the private method _initWithReason.
func (s SSLostPerfEntryAggregation) InitWithReason(reason byte) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithReason:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithReason:"}
		return nil, err
	}
	return s._initWithReason(reason), nil
}

// CanInitWithReason reports whether the receiver responds to the private selector _initWithReason:.
func (s SSLostPerfEntryAggregation) CanInitWithReason() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithReason:"))
}

func (s SSLostPerfEntryAggregation) Reason() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("reason"))
	return rv
}
func (s SSLostPerfEntryAggregation) SetReason(value byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setReason:"), value)
}
func (s SSLostPerfEntryAggregation) ReasonName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("reasonName"))
	return foundation.NSStringFromID(rv).String()
}
