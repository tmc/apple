// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTXService] class.
var (
	_DTXServiceClass     DTXServiceClass
	_DTXServiceClassOnce sync.Once
)

func getDTXServiceClass() DTXServiceClass {
	_DTXServiceClassOnce.Do(func() {
		_DTXServiceClass = DTXServiceClass{class: objc.GetClass("DTXService")}
	})
	return _DTXServiceClass
}

// GetDTXServiceClass returns the class object for DTXService.
func GetDTXServiceClass() DTXServiceClass {
	return getDTXServiceClass()
}

type DTXServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTXServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTXServiceClass) Alloc() DTXService {
	rv := objc.SendIfResponds[DTXService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// A parent class referenced by other dvtinstrumentsfoundation classes. [Full Topic]
type DTXService struct {
	objectivec.Object
}

// DTXServiceFromID constructs a [DTXService] from an objc.ID.
//
// A parent class referenced by other dvtinstrumentsfoundation classes.
func DTXServiceFromID(id objc.ID) DTXService {
	return DTXService{objectivec.Object{ID: id}}
}

// Ensure DTXService implements IDTXService.
var _ IDTXService = DTXService{}

// An interface definition for the [DTXService] class.
type IDTXService interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DTXService) Init() DTXService {
	rv := objc.SendIfResponds[DTXService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTXService) Autorelease() DTXService {
	rv := objc.SendIfResponds[DTXService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTXService creates a new DTXService instance.
func NewDTXService() DTXService {
	class := getDTXServiceClass()
	rv := objc.SendIfResponds[DTXService](objc.ID(class.class), objc.Sel("new"))
	return rv
}
