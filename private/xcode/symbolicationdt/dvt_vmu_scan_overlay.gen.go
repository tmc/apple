// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUScanOverlay] class.
var (
	_DvtVMUScanOverlayClass     DvtVMUScanOverlayClass
	_DvtVMUScanOverlayClassOnce sync.Once
)

func getDvtVMUScanOverlayClass() DvtVMUScanOverlayClass {
	_DvtVMUScanOverlayClassOnce.Do(func() {
		_DvtVMUScanOverlayClass = DvtVMUScanOverlayClass{class: objc.GetClass("DVT_VMUScanOverlay")}
	})
	return _DvtVMUScanOverlayClass
}

// GetDvtVMUScanOverlayClass returns the class object for DVT_VMUScanOverlay.
func GetDvtVMUScanOverlayClass() DvtVMUScanOverlayClass {
	return getDvtVMUScanOverlayClass()
}

type DvtVMUScanOverlayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUScanOverlayClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUScanOverlayClass) Alloc() DvtVMUScanOverlay {
	rv := objc.SendIfResponds[DvtVMUScanOverlay](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUScanOverlay.AddMetadataRefinementRule]
//   - [DvtVMUScanOverlay.RefinementRules]
//   - [DvtVMUScanOverlay.InitWithScanner]
type DvtVMUScanOverlay struct {
	objectivec.Object
}

// DvtVMUScanOverlayFromID constructs a [DvtVMUScanOverlay] from an objc.ID.
func DvtVMUScanOverlayFromID(id objc.ID) DvtVMUScanOverlay {
	return DvtVMUScanOverlay{objectivec.Object{ID: id}}
}

// DVT_VMUScanOverlayFromID is an alias for [DvtVMUScanOverlayFromID] for cross-framework compatibility.
func DVT_VMUScanOverlayFromID(id objc.ID) DvtVMUScanOverlay { return DvtVMUScanOverlayFromID(id) }

// Ensure DvtVMUScanOverlay implements IDvtVMUScanOverlay.
var _ IDvtVMUScanOverlay = DvtVMUScanOverlay{}

// An interface definition for the [DvtVMUScanOverlay] class.
//
// # Methods
//
//   - [IDvtVMUScanOverlay.AddMetadataRefinementRule]
//   - [IDvtVMUScanOverlay.RefinementRules]
//   - [IDvtVMUScanOverlay.InitWithScanner]
type IDvtVMUScanOverlay interface {
	objectivec.IObject

	// Topic: Methods

	AddMetadataRefinementRule(rule VoidHandler)
	RefinementRules() foundation.INSArray
	InitWithScanner(scanner objectivec.IObject) DvtVMUScanOverlay
}

// Init initializes the instance.
func (d DvtVMUScanOverlay) Init() DvtVMUScanOverlay {
	rv := objc.SendIfResponds[DvtVMUScanOverlay](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUScanOverlay) Autorelease() DvtVMUScanOverlay {
	rv := objc.SendIfResponds[DvtVMUScanOverlay](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUScanOverlay creates a new DvtVMUScanOverlay instance.
func NewDvtVMUScanOverlay() DvtVMUScanOverlay {
	class := getDvtVMUScanOverlayClass()
	rv := objc.SendIfResponds[DvtVMUScanOverlay](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUScanOverlayWithScanner(scanner objectivec.IObject) DvtVMUScanOverlay {
	instance := getDvtVMUScanOverlayClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithScanner:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUScanOverlay{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithScanner:"), scanner)
	return DvtVMUScanOverlayFromID(rv)
}

func (d DvtVMUScanOverlay) AddMetadataRefinementRule(rule VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(rule)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addMetadataRefinementRule:"), _block0)
}
func (d DvtVMUScanOverlay) InitWithScanner(scanner objectivec.IObject) DvtVMUScanOverlay {
	rv := objc.SendIfResponds[DvtVMUScanOverlay](d.ID, objc.Sel("initWithScanner:"), scanner)
	return rv
}

func (_DvtVMUScanOverlayClass DvtVMUScanOverlayClass) DefaultOverlay() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUScanOverlayClass.class), objc.Sel("defaultOverlay"))
	return objectivec.Object{ID: rv}
}
func (_DvtVMUScanOverlayClass DvtVMUScanOverlayClass) DefaultOverlayWithScanner(scanner objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DvtVMUScanOverlayClass.class), objc.Sel("defaultOverlayWithScanner:"), scanner)
	return objectivec.Object{ID: rv}
}
func (_DvtVMUScanOverlayClass DvtVMUScanOverlayClass) IsClassWithSpecificNameRequiringRefinement(refinement objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DvtVMUScanOverlayClass.class), objc.Sel("isClassWithSpecificNameRequiringRefinement:"), refinement)
	return rv
}

func (d DvtVMUScanOverlay) RefinementRules() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("refinementRules"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// AddMetadataRefinementRuleSync is a synchronous wrapper around [DvtVMUScanOverlay.AddMetadataRefinementRule].
// It blocks until the completion handler fires or the context is cancelled.
func (d DvtVMUScanOverlay) AddMetadataRefinementRuleSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.AddMetadataRefinementRule(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
