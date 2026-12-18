// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMClusterEntry] class.
var (
	_SSPSMClusterEntryClass     SSPSMClusterEntryClass
	_SSPSMClusterEntryClassOnce sync.Once
)

func getSSPSMClusterEntryClass() SSPSMClusterEntryClass {
	_SSPSMClusterEntryClassOnce.Do(func() {
		_SSPSMClusterEntryClass = SSPSMClusterEntryClass{class: objc.GetClass("SSPSMClusterEntry")}
	})
	return _SSPSMClusterEntryClass
}

// GetSSPSMClusterEntryClass returns the class object for SSPSMClusterEntry.
func GetSSPSMClusterEntryClass() SSPSMClusterEntryClass {
	return getSSPSMClusterEntryClass()
}

type SSPSMClusterEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMClusterEntryClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMClusterEntryClass) Alloc() SSPSMClusterEntry {
	rv := objc.SendIfResponds[SSPSMClusterEntry](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMClusterEntry.VerifyUTF8Fields]
//   - [SSPSMClusterEntry.InitWithBufRefCppPointer]
//   - [SSPSMClusterEntry.InitWithBufRefRawPointer]
type SSPSMClusterEntry struct {
	objectivec.Object
}

// SSPSMClusterEntryFromID constructs a [SSPSMClusterEntry] from an objc.ID.
func SSPSMClusterEntryFromID(id objc.ID) SSPSMClusterEntry {
	return SSPSMClusterEntry{objectivec.Object{ID: id}}
}

// Ensure SSPSMClusterEntry implements ISSPSMClusterEntry.
var _ ISSPSMClusterEntry = SSPSMClusterEntry{}

// An interface definition for the [SSPSMClusterEntry] class.
//
// # Methods
//
//   - [ISSPSMClusterEntry.VerifyUTF8Fields]
//   - [ISSPSMClusterEntry.InitWithBufRefCppPointer]
//   - [ISSPSMClusterEntry.InitWithBufRefRawPointer]
type ISSPSMClusterEntry interface {
	objectivec.IObject

	// Topic: Methods

	VerifyUTF8Fields() bool
	InitWithBufRefCppPointer(ref objectivec.IObject, pointer *ClusterEntry) SSPSMClusterEntry
	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMClusterEntry
}

// Init initializes the instance.
func (s SSPSMClusterEntry) Init() SSPSMClusterEntry {
	rv := objc.SendIfResponds[SSPSMClusterEntry](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMClusterEntry) Autorelease() SSPSMClusterEntry {
	rv := objc.SendIfResponds[SSPSMClusterEntry](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMClusterEntry creates a new SSPSMClusterEntry instance.
func NewSSPSMClusterEntry() SSPSMClusterEntry {
	class := getSSPSMClusterEntryClass()
	rv := objc.SendIfResponds[SSPSMClusterEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMClusterEntryWithBufRefCppPointer(ref objectivec.IObject, pointer *ClusterEntry) SSPSMClusterEntry {
	instance := getSSPSMClusterEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:cppPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMClusterEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:cppPointer:"), ref, unsafe.Pointer(pointer))
	return SSPSMClusterEntryFromID(rv)
}

func NewSSPSMClusterEntryWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMClusterEntry {
	instance := getSSPSMClusterEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMClusterEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMClusterEntryFromID(rv)
}

func (s SSPSMClusterEntry) VerifyUTF8Fields() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("verifyUTF8Fields"))
	return rv
}
func (s SSPSMClusterEntry) InitWithBufRefCppPointer(ref objectivec.IObject, pointer *ClusterEntry) SSPSMClusterEntry {
	rv := objc.SendIfResponds[SSPSMClusterEntry](s.ID, objc.Sel("initWithBufRef:cppPointer:"), ref, unsafe.Pointer(pointer))
	return rv
}
func (s SSPSMClusterEntry) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMClusterEntry {
	rv := objc.SendIfResponds[SSPSMClusterEntry](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
