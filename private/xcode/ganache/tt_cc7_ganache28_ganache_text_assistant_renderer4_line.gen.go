// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Line] class.
var (
	_LineClass     LineClass
	_LineClassOnce sync.Once
)

func getLineClass() LineClass {
	_LineClassOnce.Do(func() {
		_LineClass = LineClass{class: objc.GetClass("_TtCC7Ganache28GanacheTextAssistantRenderer4Line")}
	})
	return _LineClass
}

// GetLineClass returns the class object for _TtCC7Ganache28GanacheTextAssistantRenderer4Line.
func GetLineClass() LineClass {
	return getLineClass()
}

type LineClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (lc LineClass) Class() objc.Class {
	return lc.class
}

// Alloc allocates memory for a new instance of the class.
func (lc LineClass) Alloc() Line {
	rv := objc.SendIfResponds[Line](objc.ID(lc.class), objc.Sel("alloc"))
	return rv
}

type Line struct {
	objectivec.Object
}

// LineFromID constructs a [Line] from an objc.ID.
func LineFromID(id objc.ID) Line {
	return Line{objectivec.Object{ID: id}}
}

// Ensure Line implements ILine.
var _ ILine = Line{}

// An interface definition for the [Line] class.
type ILine interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (l Line) Autorelease() Line {
	rv := objc.SendIfResponds[Line](l.ID, objc.Sel("autorelease"))
	return rv
}
