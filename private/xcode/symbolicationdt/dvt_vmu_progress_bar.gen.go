// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUProgressBar] class.
var (
	_DvtVMUProgressBarClass     DvtVMUProgressBarClass
	_DvtVMUProgressBarClassOnce sync.Once
)

func getDvtVMUProgressBarClass() DvtVMUProgressBarClass {
	_DvtVMUProgressBarClassOnce.Do(func() {
		_DvtVMUProgressBarClass = DvtVMUProgressBarClass{class: objc.GetClass("DVT_VMUProgressBar")}
	})
	return _DvtVMUProgressBarClass
}

// GetDvtVMUProgressBarClass returns the class object for DVT_VMUProgressBar.
func GetDvtVMUProgressBarClass() DvtVMUProgressBarClass {
	return getDvtVMUProgressBarClass()
}

type DvtVMUProgressBarClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUProgressBarClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUProgressBarClass) Alloc() DvtVMUProgressBar {
	rv := objc.SendIfResponds[DvtVMUProgressBar](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUProgressBar._printProgressBar]
//   - [DvtVMUProgressBar.Colorize]
//   - [DvtVMUProgressBar.ItemCompleteWithStatus]
//   - [DvtVMUProgressBar.SetTitleWithTotalItems]
//   - [DvtVMUProgressBar.UpdateItemName]
type DvtVMUProgressBar struct {
	objectivec.Object
}

// DvtVMUProgressBarFromID constructs a [DvtVMUProgressBar] from an objc.ID.
func DvtVMUProgressBarFromID(id objc.ID) DvtVMUProgressBar {
	return DvtVMUProgressBar{objectivec.Object{ID: id}}
}

// DVT_VMUProgressBarFromID is an alias for [DvtVMUProgressBarFromID] for cross-framework compatibility.
func DVT_VMUProgressBarFromID(id objc.ID) DvtVMUProgressBar { return DvtVMUProgressBarFromID(id) }

// Ensure DvtVMUProgressBar implements IDvtVMUProgressBar.
var _ IDvtVMUProgressBar = DvtVMUProgressBar{}

// An interface definition for the [DvtVMUProgressBar] class.
//
// # Methods
//
//   - [IDvtVMUProgressBar._printProgressBar]
//   - [IDvtVMUProgressBar.Colorize]
//   - [IDvtVMUProgressBar.ItemCompleteWithStatus]
//   - [IDvtVMUProgressBar.SetTitleWithTotalItems]
//   - [IDvtVMUProgressBar.UpdateItemName]
type IDvtVMUProgressBar interface {
	objectivec.IObject

	// Topic: Methods

	_printProgressBar()
	Colorize(colorize uint32)
	ItemCompleteWithStatus(status bool)
	SetTitleWithTotalItems(title objectivec.IObject, items uint64)
	UpdateItemName(name objectivec.IObject)
}

// Init initializes the instance.
func (d DvtVMUProgressBar) Init() DvtVMUProgressBar {
	rv := objc.SendIfResponds[DvtVMUProgressBar](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUProgressBar) Autorelease() DvtVMUProgressBar {
	rv := objc.SendIfResponds[DvtVMUProgressBar](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUProgressBar creates a new DvtVMUProgressBar instance.
func NewDvtVMUProgressBar() DvtVMUProgressBar {
	class := getDvtVMUProgressBarClass()
	rv := objc.SendIfResponds[DvtVMUProgressBar](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DvtVMUProgressBar) _printProgressBar() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_printProgressBar"))
}

// PrintProgressBar is an exported wrapper for the private method _printProgressBar.
func (d DvtVMUProgressBar) PrintProgressBar() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_printProgressBar")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_printProgressBar"}
		return err
	}
	d._printProgressBar()
	return nil
}

// CanPrintProgressBar reports whether the receiver responds to the private selector _printProgressBar.
func (d DvtVMUProgressBar) CanPrintProgressBar() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_printProgressBar"))
}
func (d DvtVMUProgressBar) Colorize(colorize uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("colorize:"), colorize)
}
func (d DvtVMUProgressBar) ItemCompleteWithStatus(status bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("itemCompleteWithStatus:"), status)
}
func (d DvtVMUProgressBar) SetTitleWithTotalItems(title objectivec.IObject, items uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTitle:withTotalItems:"), title, items)
}
func (d DvtVMUProgressBar) UpdateItemName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("updateItemName:"), name)
}
