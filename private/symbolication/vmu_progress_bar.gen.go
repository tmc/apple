// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUProgressBar] class.
var (
	_VMUProgressBarClass     VMUProgressBarClass
	_VMUProgressBarClassOnce sync.Once
)

func getVMUProgressBarClass() VMUProgressBarClass {
	_VMUProgressBarClassOnce.Do(func() {
		_VMUProgressBarClass = VMUProgressBarClass{class: objc.GetClass("VMUProgressBar")}
	})
	return _VMUProgressBarClass
}

// GetVMUProgressBarClass returns the class object for VMUProgressBar.
func GetVMUProgressBarClass() VMUProgressBarClass {
	return getVMUProgressBarClass()
}

type VMUProgressBarClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUProgressBarClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUProgressBarClass) Alloc() VMUProgressBar {
	rv := objc.SendIfResponds[VMUProgressBar](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUProgressBar._printProgressBar]
//   - [VMUProgressBar.Colorize]
//   - [VMUProgressBar.ItemCompleteWithStatus]
//   - [VMUProgressBar.SetTitleWithTotalItems]
//   - [VMUProgressBar.UpdateItemName]
type VMUProgressBar struct {
	objectivec.Object
}

// VMUProgressBarFromID constructs a [VMUProgressBar] from an objc.ID.
func VMUProgressBarFromID(id objc.ID) VMUProgressBar {
	return VMUProgressBar{objectivec.Object{ID: id}}
}

// Ensure VMUProgressBar implements IVMUProgressBar.
var _ IVMUProgressBar = VMUProgressBar{}

// An interface definition for the [VMUProgressBar] class.
//
// # Methods
//
//   - [IVMUProgressBar._printProgressBar]
//   - [IVMUProgressBar.Colorize]
//   - [IVMUProgressBar.ItemCompleteWithStatus]
//   - [IVMUProgressBar.SetTitleWithTotalItems]
//   - [IVMUProgressBar.UpdateItemName]
type IVMUProgressBar interface {
	objectivec.IObject

	// Topic: Methods

	_printProgressBar()
	Colorize(colorize uint32)
	ItemCompleteWithStatus(status bool)
	SetTitleWithTotalItems(title objectivec.IObject, items uint64)
	UpdateItemName(name objectivec.IObject)
}

// Init initializes the instance.
func (v VMUProgressBar) Init() VMUProgressBar {
	rv := objc.SendIfResponds[VMUProgressBar](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUProgressBar) Autorelease() VMUProgressBar {
	rv := objc.SendIfResponds[VMUProgressBar](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUProgressBar creates a new VMUProgressBar instance.
func NewVMUProgressBar() VMUProgressBar {
	class := getVMUProgressBarClass()
	rv := objc.SendIfResponds[VMUProgressBar](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (v VMUProgressBar) _printProgressBar() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_printProgressBar"))
}

// PrintProgressBar is an exported wrapper for the private method _printProgressBar.
func (v VMUProgressBar) PrintProgressBar() error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_printProgressBar")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_printProgressBar"}
		return err
	}
	v._printProgressBar()
	return nil
}

// CanPrintProgressBar reports whether the receiver responds to the private selector _printProgressBar.
func (v VMUProgressBar) CanPrintProgressBar() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_printProgressBar"))
}
func (v VMUProgressBar) Colorize(colorize uint32) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("colorize:"), colorize)
}
func (v VMUProgressBar) ItemCompleteWithStatus(status bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("itemCompleteWithStatus:"), status)
}
func (v VMUProgressBar) SetTitleWithTotalItems(title objectivec.IObject, items uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setTitle:withTotalItems:"), title, items)
}
func (v VMUProgressBar) UpdateItemName(name objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("updateItemName:"), name)
}
