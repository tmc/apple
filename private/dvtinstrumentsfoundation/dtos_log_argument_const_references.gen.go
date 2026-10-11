// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTOSLogArgumentConstReferences] class.
var (
	_DTOSLogArgumentConstReferencesClass     DTOSLogArgumentConstReferencesClass
	_DTOSLogArgumentConstReferencesClassOnce sync.Once
)

func getDTOSLogArgumentConstReferencesClass() DTOSLogArgumentConstReferencesClass {
	_DTOSLogArgumentConstReferencesClassOnce.Do(func() {
		_DTOSLogArgumentConstReferencesClass = DTOSLogArgumentConstReferencesClass{class: objc.GetClass("DTOSLogArgumentConstReferences")}
	})
	return _DTOSLogArgumentConstReferencesClass
}

// GetDTOSLogArgumentConstReferencesClass returns the class object for DTOSLogArgumentConstReferences.
func GetDTOSLogArgumentConstReferencesClass() DTOSLogArgumentConstReferencesClass {
	return getDTOSLogArgumentConstReferencesClass()
}

type DTOSLogArgumentConstReferencesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTOSLogArgumentConstReferencesClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTOSLogArgumentConstReferencesClass) Alloc() DTOSLogArgumentConstReferences {
	rv := objc.SendIfResponds[DTOSLogArgumentConstReferences](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTOSLogArgumentConstReferences struct {
	objectivec.Object
}

// DTOSLogArgumentConstReferencesFromID constructs a [DTOSLogArgumentConstReferences] from an objc.ID.
func DTOSLogArgumentConstReferencesFromID(id objc.ID) DTOSLogArgumentConstReferences {
	return DTOSLogArgumentConstReferences{objectivec.Object{ID: id}}
}

// Ensure DTOSLogArgumentConstReferences implements IDTOSLogArgumentConstReferences.
var _ IDTOSLogArgumentConstReferences = DTOSLogArgumentConstReferences{}

// An interface definition for the [DTOSLogArgumentConstReferences] class.
type IDTOSLogArgumentConstReferences interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DTOSLogArgumentConstReferences) Init() DTOSLogArgumentConstReferences {
	rv := objc.SendIfResponds[DTOSLogArgumentConstReferences](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTOSLogArgumentConstReferences) Autorelease() DTOSLogArgumentConstReferences {
	rv := objc.SendIfResponds[DTOSLogArgumentConstReferences](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTOSLogArgumentConstReferences creates a new DTOSLogArgumentConstReferences instance.
func NewDTOSLogArgumentConstReferences() DTOSLogArgumentConstReferences {
	class := getDTOSLogArgumentConstReferencesClass()
	rv := objc.SendIfResponds[DTOSLogArgumentConstReferences](objc.ID(class.class), objc.Sel("new"))
	return rv
}
