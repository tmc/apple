// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DIBlockDevice] class.
var (
	_DIBlockDeviceClass     DIBlockDeviceClass
	_DIBlockDeviceClassOnce sync.Once
)

func getDIBlockDeviceClass() DIBlockDeviceClass {
	_DIBlockDeviceClassOnce.Do(func() {
		_DIBlockDeviceClass = DIBlockDeviceClass{class: objc.GetClass("DIBlockDevice")}
	})
	return _DIBlockDeviceClass
}

// GetDIBlockDeviceClass returns the class object for DIBlockDevice.
func GetDIBlockDeviceClass() DIBlockDeviceClass {
	return getDIBlockDeviceClass()
}

type DIBlockDeviceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DIBlockDeviceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DIBlockDeviceClass) Alloc() DIBlockDevice {
	rv := objc.SendIfResponds[DIBlockDevice](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DIBlockDevice.CopyIOMediaWithError]
//   - [DIBlockDevice.CopyRootBlockDeviceWithError]
//   - [DIBlockDevice.DiskImageDevice]
//   - [DIBlockDevice.MediumType]
type DIBlockDevice struct {
	DIIOObject
}

// DIBlockDeviceFromID constructs a [DIBlockDevice] from an objc.ID.
func DIBlockDeviceFromID(id objc.ID) DIBlockDevice {
	return DIBlockDevice{DIIOObject: DIIOObjectFromID(id)}
}

// Ensure DIBlockDevice implements IDIBlockDevice.
var _ IDIBlockDevice = DIBlockDevice{}

// An interface definition for the [DIBlockDevice] class.
//
// # Methods
//
//   - [IDIBlockDevice.CopyIOMediaWithError]
//   - [IDIBlockDevice.CopyRootBlockDeviceWithError]
//   - [IDIBlockDevice.DiskImageDevice]
//   - [IDIBlockDevice.MediumType]
type IDIBlockDevice interface {
	IDIIOObject

	// Topic: Methods

	CopyIOMediaWithError() (objectivec.IObject, error)
	CopyRootBlockDeviceWithError() (objectivec.IObject, error)
	DiskImageDevice() bool
	MediumType() string
}

// Init initializes the instance.
func (d DIBlockDevice) Init() DIBlockDevice {
	rv := objc.SendIfResponds[DIBlockDevice](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DIBlockDevice) Autorelease() DIBlockDevice {
	rv := objc.SendIfResponds[DIBlockDevice](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDIBlockDevice creates a new DIBlockDevice instance.
func NewDIBlockDevice() DIBlockDevice {
	class := getDIBlockDeviceClass()
	rv := objc.SendIfResponds[DIBlockDevice](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDIBlockDeviceWithClassNameError(name objectivec.IObject) (DIBlockDevice, error) {
	var errorPtr objc.ID
	instance := getDIBlockDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithClassName:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIBlockDevice{}, &objc.UnrecognizedSelectorError{Selector: "initWithClassName:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithClassName:error:"), name, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIBlockDevice{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIBlockDevice{}, objc.ErrInitFailed
	}
	return DIBlockDeviceFromID(rv), nil
}

func NewDIBlockDeviceWithDIIOObject(dIIOObject objectivec.IObject) DIBlockDevice {
	instance := getDIBlockDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDIIOObject:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIBlockDevice{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDIIOObject:"), dIIOObject)
	return DIBlockDeviceFromID(rv)
}

func NewDIBlockDeviceWithIOObject(iOObject uint32) DIBlockDevice {
	instance := getDIBlockDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIOObject:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIBlockDevice{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIOObject:"), iOObject)
	return DIBlockDeviceFromID(rv)
}

func NewDIBlockDeviceWithIOObjectRetain(iOObject uint32, retain bool) DIBlockDevice {
	instance := getDIBlockDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIOObject:retain:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIBlockDevice{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIOObject:retain:"), iOObject, retain)
	return DIBlockDeviceFromID(rv)
}

func NewDIBlockDeviceWithIteratorNext(next objectivec.IObject) DIBlockDevice {
	instance := getDIBlockDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIteratorNext:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIBlockDevice{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIteratorNext:"), next)
	return DIBlockDeviceFromID(rv)
}

func NewDIBlockDeviceWithRegistryEntryIDError(id uint64) (DIBlockDevice, error) {
	var errorPtr objc.ID
	instance := getDIBlockDeviceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRegistryEntryID:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DIBlockDevice{}, &objc.UnrecognizedSelectorError{Selector: "initWithRegistryEntryID:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRegistryEntryID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return DIBlockDevice{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return DIBlockDevice{}, objc.ErrInitFailed
	}
	return DIBlockDeviceFromID(rv), nil
}

func (d DIBlockDevice) CopyIOMediaWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("copyIOMediaWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (d DIBlockDevice) CopyRootBlockDeviceWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("copyRootBlockDeviceWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (_DIBlockDeviceClass DIBlockDeviceClass) CopyUnmatchedDiskImageWithRegEntryIDError(id uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DIBlockDeviceClass.class), objc.Sel("copyUnmatchedDiskImageWithRegEntryID:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

func (d DIBlockDevice) DiskImageDevice() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("diskImageDevice"))
	return rv
}
func (d DIBlockDevice) MediumType() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("mediumType"))
	return foundation.NSStringFromID(rv).String()
}
