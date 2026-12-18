// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DIIOIterator] class.
var (
	_DIIOIteratorClass     DIIOIteratorClass
	_DIIOIteratorClassOnce sync.Once
)

func getDIIOIteratorClass() DIIOIteratorClass {
	_DIIOIteratorClassOnce.Do(func() {
		_DIIOIteratorClass = DIIOIteratorClass{class: objc.GetClass("DIIOIterator")}
	})
	return _DIIOIteratorClass
}

// GetDIIOIteratorClass returns the class object for DIIOIterator.
func GetDIIOIteratorClass() DIIOIteratorClass {
	return getDIIOIteratorClass()
}

type DIIOIteratorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DIIOIteratorClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DIIOIteratorClass) Alloc() DIIOIterator {
	rv := objc.SendIfResponds[DIIOIterator](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DIIOIterator.CopyNextObject]
//   - [DIIOIterator.StartedOver]
//   - [DIIOIterator.SetStartedOver]
//   - [DIIOIterator.InitWithIOIteratorRetain]
type DIIOIterator struct {
	DIIOObject
}

// DIIOIteratorFromID constructs a [DIIOIterator] from an objc.ID.
func DIIOIteratorFromID(id objc.ID) DIIOIterator {
	return DIIOIterator{DIIOObject: DIIOObjectFromID(id)}
}

// Ensure DIIOIterator implements IDIIOIterator.
var _ IDIIOIterator = DIIOIterator{}

// An interface definition for the [DIIOIterator] class.
//
// # Methods
//
//   - [IDIIOIterator.CopyNextObject]
//   - [IDIIOIterator.StartedOver]
//   - [IDIIOIterator.SetStartedOver]
//   - [IDIIOIterator.InitWithIOIteratorRetain]
type IDIIOIterator interface {
	IDIIOObject

	// Topic: Methods

	CopyNextObject() uint32
	StartedOver() bool
	SetStartedOver(value bool)
	InitWithIOIteratorRetain(iOIterator uint32, retain bool) DIIOIterator
}

// Init initializes the instance.
func (d DIIOIterator) Init() DIIOIterator {
	rv := objc.SendIfResponds[DIIOIterator](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DIIOIterator) Autorelease() DIIOIterator {
	rv := objc.SendIfResponds[DIIOIterator](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDIIOIterator creates a new DIIOIterator instance.
func NewDIIOIterator() DIIOIterator {
	class := getDIIOIteratorClass()
	rv := objc.SendIfResponds[DIIOIterator](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDIIOIteratorWithClassNameError(name objectivec.IObject) (DIIOIterator, error) {
	var errorPtr objc.ID
	instance := getDIIOIteratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClassName:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIIOIterator{}, &objc.UnrecognizedSelectorError{Selector: "initWithClassName:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClassName:error:"), name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIIOIterator{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIIOIterator{}, objc.ErrInitFailed
	}
	return DIIOIteratorFromID(rv), nil
}

func NewDIIOIteratorWithDIIOObject(dIIOObject objectivec.IObject) DIIOIterator {
	instance := getDIIOIteratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDIIOObject:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIIOIterator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDIIOObject:"), dIIOObject)
	return DIIOIteratorFromID(rv)
}

func NewDIIOIteratorWithIOIteratorRetain(iOIterator uint32, retain bool) DIIOIterator {
	instance := getDIIOIteratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIOIterator:retain:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIIOIterator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIOIterator:retain:"), iOIterator, retain)
	return DIIOIteratorFromID(rv)
}

func NewDIIOIteratorWithIOObject(iOObject uint32) DIIOIterator {
	instance := getDIIOIteratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIOObject:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIIOIterator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIOObject:"), iOObject)
	return DIIOIteratorFromID(rv)
}

func NewDIIOIteratorWithIOObjectRetain(iOObject uint32, retain bool) DIIOIterator {
	instance := getDIIOIteratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIOObject:retain:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIIOIterator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIOObject:retain:"), iOObject, retain)
	return DIIOIteratorFromID(rv)
}

func NewDIIOIteratorWithIteratorNext(next objectivec.IObject) DIIOIterator {
	instance := getDIIOIteratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIteratorNext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIIOIterator{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIteratorNext:"), next)
	return DIIOIteratorFromID(rv)
}

func NewDIIOIteratorWithRegistryEntryIDError(id uint64) (DIIOIterator, error) {
	var errorPtr objc.ID
	instance := getDIIOIteratorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRegistryEntryID:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIIOIterator{}, &objc.UnrecognizedSelectorError{Selector: "initWithRegistryEntryID:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRegistryEntryID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIIOIterator{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIIOIterator{}, objc.ErrInitFailed
	}
	return DIIOIteratorFromID(rv), nil
}

func (d DIIOIterator) CopyNextObject() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("copyNextObject"))
	return rv
}
func (d DIIOIterator) InitWithIOIteratorRetain(iOIterator uint32, retain bool) DIIOIterator {
	rv := objc.SendIfResponds[DIIOIterator](d.ID, objc.Sel("initWithIOIterator:retain:"), iOIterator, retain)
	return rv
}

func (d DIIOIterator) StartedOver() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("startedOver"))
	return rv
}
func (d DIIOIterator) SetStartedOver(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStartedOver:"), value)
}
