// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTOSLogStackReferenceWrapper] class.
var (
	_DTOSLogStackReferenceWrapperClass     DTOSLogStackReferenceWrapperClass
	_DTOSLogStackReferenceWrapperClassOnce sync.Once
)

func getDTOSLogStackReferenceWrapperClass() DTOSLogStackReferenceWrapperClass {
	_DTOSLogStackReferenceWrapperClassOnce.Do(func() {
		_DTOSLogStackReferenceWrapperClass = DTOSLogStackReferenceWrapperClass{class: objc.GetClass("DTOSLogStackReferenceWrapper")}
	})
	return _DTOSLogStackReferenceWrapperClass
}

// GetDTOSLogStackReferenceWrapperClass returns the class object for DTOSLogStackReferenceWrapper.
func GetDTOSLogStackReferenceWrapperClass() DTOSLogStackReferenceWrapperClass {
	return getDTOSLogStackReferenceWrapperClass()
}

type DTOSLogStackReferenceWrapperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTOSLogStackReferenceWrapperClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTOSLogStackReferenceWrapperClass) Alloc() DTOSLogStackReferenceWrapper {
	rv := objc.SendIfResponds[DTOSLogStackReferenceWrapper](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTOSLogStackReferenceWrapper struct {
	objectivec.Object
}

// DTOSLogStackReferenceWrapperFromID constructs a [DTOSLogStackReferenceWrapper] from an objc.ID.
func DTOSLogStackReferenceWrapperFromID(id objc.ID) DTOSLogStackReferenceWrapper {
	return DTOSLogStackReferenceWrapper{objectivec.Object{ID: id}}
}

// Ensure DTOSLogStackReferenceWrapper implements IDTOSLogStackReferenceWrapper.
var _ IDTOSLogStackReferenceWrapper = DTOSLogStackReferenceWrapper{}

// An interface definition for the [DTOSLogStackReferenceWrapper] class.
type IDTOSLogStackReferenceWrapper interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DTOSLogStackReferenceWrapper) Init() DTOSLogStackReferenceWrapper {
	rv := objc.SendIfResponds[DTOSLogStackReferenceWrapper](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTOSLogStackReferenceWrapper) Autorelease() DTOSLogStackReferenceWrapper {
	rv := objc.SendIfResponds[DTOSLogStackReferenceWrapper](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTOSLogStackReferenceWrapper creates a new DTOSLogStackReferenceWrapper instance.
func NewDTOSLogStackReferenceWrapper() DTOSLogStackReferenceWrapper {
	class := getDTOSLogStackReferenceWrapperClass()
	rv := objc.SendIfResponds[DTOSLogStackReferenceWrapper](objc.ID(class.class), objc.Sel("new"))
	return rv
}
