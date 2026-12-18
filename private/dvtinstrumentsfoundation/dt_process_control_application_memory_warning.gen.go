// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTProcessControlApplicationMemoryWarning] class.
var (
	_DTProcessControlApplicationMemoryWarningClass     DTProcessControlApplicationMemoryWarningClass
	_DTProcessControlApplicationMemoryWarningClassOnce sync.Once
)

func getDTProcessControlApplicationMemoryWarningClass() DTProcessControlApplicationMemoryWarningClass {
	_DTProcessControlApplicationMemoryWarningClassOnce.Do(func() {
		_DTProcessControlApplicationMemoryWarningClass = DTProcessControlApplicationMemoryWarningClass{class: objc.GetClass("DTProcessControlApplicationMemoryWarning")}
	})
	return _DTProcessControlApplicationMemoryWarningClass
}

// GetDTProcessControlApplicationMemoryWarningClass returns the class object for DTProcessControlApplicationMemoryWarning.
func GetDTProcessControlApplicationMemoryWarningClass() DTProcessControlApplicationMemoryWarningClass {
	return getDTProcessControlApplicationMemoryWarningClass()
}

type DTProcessControlApplicationMemoryWarningClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTProcessControlApplicationMemoryWarningClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTProcessControlApplicationMemoryWarningClass) Alloc() DTProcessControlApplicationMemoryWarning {
	rv := objc.SendIfResponds[DTProcessControlApplicationMemoryWarning](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTProcessControlApplicationMemoryWarning struct {
	DTProcessControlEvent
}

// DTProcessControlApplicationMemoryWarningFromID constructs a [DTProcessControlApplicationMemoryWarning] from an objc.ID.
func DTProcessControlApplicationMemoryWarningFromID(id objc.ID) DTProcessControlApplicationMemoryWarning {
	return DTProcessControlApplicationMemoryWarning{DTProcessControlEvent: DTProcessControlEventFromID(id)}
}

// Ensure DTProcessControlApplicationMemoryWarning implements IDTProcessControlApplicationMemoryWarning.
var _ IDTProcessControlApplicationMemoryWarning = DTProcessControlApplicationMemoryWarning{}

// An interface definition for the [DTProcessControlApplicationMemoryWarning] class.
type IDTProcessControlApplicationMemoryWarning interface {
	IDTProcessControlEvent
}

// Init initializes the instance.
func (d DTProcessControlApplicationMemoryWarning) Init() DTProcessControlApplicationMemoryWarning {
	rv := objc.SendIfResponds[DTProcessControlApplicationMemoryWarning](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTProcessControlApplicationMemoryWarning) Autorelease() DTProcessControlApplicationMemoryWarning {
	rv := objc.SendIfResponds[DTProcessControlApplicationMemoryWarning](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTProcessControlApplicationMemoryWarning creates a new DTProcessControlApplicationMemoryWarning instance.
func NewDTProcessControlApplicationMemoryWarning() DTProcessControlApplicationMemoryWarning {
	class := getDTProcessControlApplicationMemoryWarningClass()
	rv := objc.SendIfResponds[DTProcessControlApplicationMemoryWarning](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTProcessControlApplicationMemoryWarningWithCoder(coder objectivec.IObject) DTProcessControlApplicationMemoryWarning {
	instance := getDTProcessControlApplicationMemoryWarningClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTProcessControlApplicationMemoryWarning{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DTProcessControlApplicationMemoryWarningFromID(rv)
}
