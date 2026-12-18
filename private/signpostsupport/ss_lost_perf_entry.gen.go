// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSLostPerfEntry] class.
var (
	_SSLostPerfEntryClass     SSLostPerfEntryClass
	_SSLostPerfEntryClassOnce sync.Once
)

func getSSLostPerfEntryClass() SSLostPerfEntryClass {
	_SSLostPerfEntryClassOnce.Do(func() {
		_SSLostPerfEntryClass = SSLostPerfEntryClass{class: objc.GetClass("SSLostPerfEntry")}
	})
	return _SSLostPerfEntryClass
}

// GetSSLostPerfEntryClass returns the class object for SSLostPerfEntry.
func GetSSLostPerfEntryClass() SSLostPerfEntryClass {
	return getSSLostPerfEntryClass()
}

type SSLostPerfEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSLostPerfEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSLostPerfEntryClass) Alloc() SSLostPerfEntry {
	rv := objc.SendIfResponds[SSLostPerfEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSLostPerfEntry._initWithFBParent]
//   - [SSLostPerfEntry.Reason]
//   - [SSLostPerfEntry.ReasonName]
type SSLostPerfEntry struct {
	SSPSMEntry
}

// SSLostPerfEntryFromID constructs a [SSLostPerfEntry] from an objc.ID.
func SSLostPerfEntryFromID(id objc.ID) SSLostPerfEntry {
	return SSLostPerfEntry{SSPSMEntry: SSPSMEntryFromID(id)}
}

// Ensure SSLostPerfEntry implements ISSLostPerfEntry.
var _ ISSLostPerfEntry = SSLostPerfEntry{}

// An interface definition for the [SSLostPerfEntry] class.
//
// # Methods
//
//   - [ISSLostPerfEntry._initWithFBParent]
//   - [ISSLostPerfEntry.Reason]
//   - [ISSLostPerfEntry.ReasonName]
type ISSLostPerfEntry interface {
	ISSPSMEntry

	// Topic: Methods

	_initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject
	Reason() byte
	ReasonName() string
}

// Init initializes the instance.
func (s SSLostPerfEntry) Init() SSLostPerfEntry {
	rv := objc.SendIfResponds[SSLostPerfEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSLostPerfEntry) Autorelease() SSLostPerfEntry {
	rv := objc.SendIfResponds[SSLostPerfEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSLostPerfEntry creates a new SSLostPerfEntry instance.
func NewSSLostPerfEntry() SSLostPerfEntry {
	class := getSSLostPerfEntryClass()
	rv := objc.SendIfResponds[SSLostPerfEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSLostPerfEntry) _initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithFB:parent:"), fb, parent)
	return objectivec.Object{ID: rv}
}

// InitWithFBParent is an exported wrapper for the private method _initWithFBParent.
func (s SSLostPerfEntry) InitWithFBParent(fb objectivec.IObject, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithFB:parent:"}
		return nil, err
	}
	return s._initWithFBParent(fb, parent), nil
}

// CanInitWithFBParent reports whether the receiver responds to the private selector _initWithFB:parent:.
func (s SSLostPerfEntry) CanInitWithFBParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:"))
}

func (s SSLostPerfEntry) Reason() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("reason"))
	return rv
}
func (s SSLostPerfEntry) ReasonName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("reasonName"))
	return foundation.NSStringFromID(rv).String()
}
