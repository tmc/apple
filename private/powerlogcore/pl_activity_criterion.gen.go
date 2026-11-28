// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLActivityCriterion] class.
var (
	_PLActivityCriterionClass     PLActivityCriterionClass
	_PLActivityCriterionClassOnce sync.Once
)

func getPLActivityCriterionClass() PLActivityCriterionClass {
	_PLActivityCriterionClassOnce.Do(func() {
		_PLActivityCriterionClass = PLActivityCriterionClass{class: objc.GetClass("PLActivityCriterion")}
	})
	return _PLActivityCriterionClass
}

// GetPLActivityCriterionClass returns the class object for PLActivityCriterion.
func GetPLActivityCriterionClass() PLActivityCriterionClass {
	return getPLActivityCriterionClass()
}

type PLActivityCriterionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLActivityCriterionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLActivityCriterionClass) Alloc() PLActivityCriterion {
	rv := objc.SendIfResponds[PLActivityCriterion](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLActivityCriterion.Delegate]
//   - [PLActivityCriterion.SetDelegate]
//   - [PLActivityCriterion.DidCompleteActivity]
//   - [PLActivityCriterion.DidDisableActivity]
//   - [PLActivityCriterion.DidEnableActivity]
//   - [PLActivityCriterion.DidInterruptActivity]
//   - [PLActivityCriterion.Satisfied]
//   - [PLActivityCriterion.SetSatisfied]
type PLActivityCriterion struct {
	objectivec.Object
}

// PLActivityCriterionFromID constructs a [PLActivityCriterion] from an objc.ID.
func PLActivityCriterionFromID(id objc.ID) PLActivityCriterion {
	return PLActivityCriterion{objectivec.Object{ID: id}}
}

// Ensure PLActivityCriterion implements IPLActivityCriterion.
var _ IPLActivityCriterion = PLActivityCriterion{}

// An interface definition for the [PLActivityCriterion] class.
//
// # Methods
//
//   - [IPLActivityCriterion.Delegate]
//   - [IPLActivityCriterion.SetDelegate]
//   - [IPLActivityCriterion.DidCompleteActivity]
//   - [IPLActivityCriterion.DidDisableActivity]
//   - [IPLActivityCriterion.DidEnableActivity]
//   - [IPLActivityCriterion.DidInterruptActivity]
//   - [IPLActivityCriterion.Satisfied]
//   - [IPLActivityCriterion.SetSatisfied]
type IPLActivityCriterion interface {
	objectivec.IObject

	// Topic: Methods

	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	DidCompleteActivity(activity objectivec.IObject)
	DidDisableActivity(activity objectivec.IObject)
	DidEnableActivity(activity objectivec.IObject)
	DidInterruptActivity(activity objectivec.IObject)
	Satisfied() bool
	SetSatisfied(value bool)
}

// Init initializes the instance.
func (p PLActivityCriterion) Init() PLActivityCriterion {
	rv := objc.SendIfResponds[PLActivityCriterion](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLActivityCriterion) Autorelease() PLActivityCriterion {
	rv := objc.SendIfResponds[PLActivityCriterion](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLActivityCriterion creates a new PLActivityCriterion instance.
func NewPLActivityCriterion() PLActivityCriterion {
	class := getPLActivityCriterionClass()
	rv := objc.SendIfResponds[PLActivityCriterion](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLActivityCriterion) DidCompleteActivity(activity objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("didCompleteActivity:"), activity)
}
func (p PLActivityCriterion) DidDisableActivity(activity objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("didDisableActivity:"), activity)
}
func (p PLActivityCriterion) DidEnableActivity(activity objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("didEnableActivity:"), activity)
}
func (p PLActivityCriterion) DidInterruptActivity(activity objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("didInterruptActivity:"), activity)
}

func (p PLActivityCriterion) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("delegate"))
	return rv
}
func (p PLActivityCriterion) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDelegate:"), value)
}
func (p PLActivityCriterion) Satisfied() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("satisfied"))
	return rv
}
func (p PLActivityCriterion) SetSatisfied(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setSatisfied:"), value)
}
