// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [B39B19SplitDividerElement] class.
var (
	_B39B19SplitDividerElementClass     B39B19SplitDividerElementClass
	_B39B19SplitDividerElementClassOnce sync.Once
)

func getB39B19SplitDividerElementClass() B39B19SplitDividerElementClass {
	_B39B19SplitDividerElementClassOnce.Do(func() {
		_B39B19SplitDividerElementClass = B39B19SplitDividerElementClass{class: objc.GetClass("_TtC7GanacheP33_C35124C22C62E401219FD4141D25B39B19SplitDividerElement")}
	})
	return _B39B19SplitDividerElementClass
}

// GetB39B19SplitDividerElementClass returns the class object for _TtC7GanacheP33_C35124C22C62E401219FD4141D25B39B19SplitDividerElement.
func GetB39B19SplitDividerElementClass() B39B19SplitDividerElementClass {
	return getB39B19SplitDividerElementClass()
}

type B39B19SplitDividerElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (bc B39B19SplitDividerElementClass) Class() objc.Class {
	return bc.class
}

// Alloc allocates memory for a new instance of the class.
func (bc B39B19SplitDividerElementClass) Alloc() B39B19SplitDividerElement {
	rv := objc.SendIfResponds[B39B19SplitDividerElement](objc.ID(bc.class), objc.Sel("alloc"))
	return rv
}

type B39B19SplitDividerElement struct {
	GanacheGanacheElement
}

// B39B19SplitDividerElementFromID constructs a [B39B19SplitDividerElement] from an objc.ID.
func B39B19SplitDividerElementFromID(id objc.ID) B39B19SplitDividerElement {
	return B39B19SplitDividerElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure B39B19SplitDividerElement implements IB39B19SplitDividerElement.
var _ IB39B19SplitDividerElement = B39B19SplitDividerElement{}

// An interface definition for the [B39B19SplitDividerElement] class.
type IB39B19SplitDividerElement interface {
	IGanacheGanacheElement
}

// Autorelease adds the receiver to the current autorelease pool.
func (b B39B19SplitDividerElement) Autorelease() B39B19SplitDividerElement {
	rv := objc.SendIfResponds[B39B19SplitDividerElement](b.ID, objc.Sel("autorelease"))
	return rv
}
