// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSQoSEntry] class.
var (
	_SSQoSEntryClass     SSQoSEntryClass
	_SSQoSEntryClassOnce sync.Once
)

func getSSQoSEntryClass() SSQoSEntryClass {
	_SSQoSEntryClassOnce.Do(func() {
		_SSQoSEntryClass = SSQoSEntryClass{class: objc.GetClass("SSQoSEntry")}
	})
	return _SSQoSEntryClass
}

// GetSSQoSEntryClass returns the class object for SSQoSEntry.
func GetSSQoSEntryClass() SSQoSEntryClass {
	return getSSQoSEntryClass()
}

type SSQoSEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSQoSEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSQoSEntryClass) Alloc() SSQoSEntry {
	rv := objc.SendIfResponds[SSQoSEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSQoSEntry._initWithFBParent]
//   - [SSQoSEntry.QosClass]
//   - [SSQoSEntry.QosClassName]
//   - [SSQoSEntry.QosPriority]
type SSQoSEntry struct {
	SSPSMEntry
}

// SSQoSEntryFromID constructs a [SSQoSEntry] from an objc.ID.
func SSQoSEntryFromID(id objc.ID) SSQoSEntry {
	return SSQoSEntry{SSPSMEntry: SSPSMEntryFromID(id)}
}

// Ensure SSQoSEntry implements ISSQoSEntry.
var _ ISSQoSEntry = SSQoSEntry{}

// An interface definition for the [SSQoSEntry] class.
//
// # Methods
//
//   - [ISSQoSEntry._initWithFBParent]
//   - [ISSQoSEntry.QosClass]
//   - [ISSQoSEntry.QosClassName]
//   - [ISSQoSEntry.QosPriority]
type ISSQoSEntry interface {
	ISSPSMEntry

	// Topic: Methods

	_initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject
	QosClass() byte
	QosClassName() string
	QosPriority() int32
}

// Init initializes the instance.
func (s SSQoSEntry) Init() SSQoSEntry {
	rv := objc.SendIfResponds[SSQoSEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSQoSEntry) Autorelease() SSQoSEntry {
	rv := objc.SendIfResponds[SSQoSEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSQoSEntry creates a new SSQoSEntry instance.
func NewSSQoSEntry() SSQoSEntry {
	class := getSSQoSEntryClass()
	rv := objc.SendIfResponds[SSQoSEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSQoSEntry) _initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithFB:parent:"), fb, parent)
	return objectivec.Object{ID: rv}
}

// InitWithFBParent is an exported wrapper for the private method _initWithFBParent.
func (s SSQoSEntry) InitWithFBParent(fb objectivec.IObject, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithFB:parent:"}
		return nil, err
	}
	return s._initWithFBParent(fb, parent), nil
}

// CanInitWithFBParent reports whether the receiver responds to the private selector _initWithFB:parent:.
func (s SSQoSEntry) CanInitWithFBParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:"))
}

func (s SSQoSEntry) QosClass() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("qosClass"))
	return rv
}
func (s SSQoSEntry) QosClassName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("qosClassName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSQoSEntry) QosPriority() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("qosPriority"))
	return rv
}
