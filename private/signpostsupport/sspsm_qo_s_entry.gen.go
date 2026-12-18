// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMQoSEntry] class.
var (
	_SSPSMQoSEntryClass     SSPSMQoSEntryClass
	_SSPSMQoSEntryClassOnce sync.Once
)

func getSSPSMQoSEntryClass() SSPSMQoSEntryClass {
	_SSPSMQoSEntryClassOnce.Do(func() {
		_SSPSMQoSEntryClass = SSPSMQoSEntryClass{class: objc.GetClass("SSPSMQoSEntry")}
	})
	return _SSPSMQoSEntryClass
}

// GetSSPSMQoSEntryClass returns the class object for SSPSMQoSEntry.
func GetSSPSMQoSEntryClass() SSPSMQoSEntryClass {
	return getSSPSMQoSEntryClass()
}

type SSPSMQoSEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMQoSEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMQoSEntryClass) Alloc() SSPSMQoSEntry {
	rv := objc.SendIfResponds[SSPSMQoSEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMQoSEntry.AccumulatedMs]
//   - [SSPSMQoSEntry.CppPointer]
//   - [SSPSMQoSEntry.Init_]
//   - [SSPSMQoSEntry.QosClass]
//   - [SSPSMQoSEntry.InitWithQosClassAccumulatedMs]
type SSPSMQoSEntry struct {
	objectivec.Object
}

// SSPSMQoSEntryFromID constructs a [SSPSMQoSEntry] from an objc.ID.
func SSPSMQoSEntryFromID(id objc.ID) SSPSMQoSEntry {
	return SSPSMQoSEntry{objectivec.Object{ID: id}}
}

// Ensure SSPSMQoSEntry implements ISSPSMQoSEntry.
var _ ISSPSMQoSEntry = SSPSMQoSEntry{}

// An interface definition for the [SSPSMQoSEntry] class.
//
// # Methods
//
//   - [ISSPSMQoSEntry.AccumulatedMs]
//   - [ISSPSMQoSEntry.CppPointer]
//   - [ISSPSMQoSEntry.Init_]
//   - [ISSPSMQoSEntry.QosClass]
//   - [ISSPSMQoSEntry.InitWithQosClassAccumulatedMs]
type ISSPSMQoSEntry interface {
	objectivec.IObject

	// Topic: Methods

	AccumulatedMs() uint32
	CppPointer() objectivec.IObject
	Init_() objectivec.IObject
	QosClass() byte
	InitWithQosClassAccumulatedMs(class byte, ms uint32) SSPSMQoSEntry
}

// Init initializes the instance.
func (s SSPSMQoSEntry) Init() SSPSMQoSEntry {
	rv := objc.SendIfResponds[SSPSMQoSEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMQoSEntry) Autorelease() SSPSMQoSEntry {
	rv := objc.SendIfResponds[SSPSMQoSEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMQoSEntry creates a new SSPSMQoSEntry instance.
func NewSSPSMQoSEntry() SSPSMQoSEntry {
	class := getSSPSMQoSEntryClass()
	rv := objc.SendIfResponds[SSPSMQoSEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMQoSEntryWithQosClassAccumulatedMs(class byte, ms uint32) SSPSMQoSEntry {
	instance := getSSPSMQoSEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithQosClass:accumulatedMs:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMQoSEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithQosClass:accumulatedMs:"), class, ms)
	return SSPSMQoSEntryFromID(rv)
}

func NewSSPSMQoSEntry_() SSPSMQoSEntry {
	instance := getSSPSMQoSEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init_")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMQoSEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init_"))
	return SSPSMQoSEntryFromID(rv)
}

func (s SSPSMQoSEntry) Init_() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("init_"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMQoSEntry) InitWithQosClassAccumulatedMs(class byte, ms uint32) SSPSMQoSEntry {
	rv := objc.SendIfResponds[SSPSMQoSEntry](s.ID, objc.Sel("initWithQosClass:accumulatedMs:"), class, ms)
	return rv
}

func (s SSPSMQoSEntry) AccumulatedMs() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("accumulatedMs"))
	return rv
}
func (s SSPSMQoSEntry) CppPointer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("cppPointer"))
	return objectivec.Object{ID: rv}
}
func (s SSPSMQoSEntry) QosClass() byte {
	rv := objc.SendIfResponds[byte](s.ID, objc.Sel("qosClass"))
	return rv
}
