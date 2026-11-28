// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [IntermediateRepresentationLine] class.
var (
	_IntermediateRepresentationLineClass     IntermediateRepresentationLineClass
	_IntermediateRepresentationLineClassOnce sync.Once
)

func getIntermediateRepresentationLineClass() IntermediateRepresentationLineClass {
	_IntermediateRepresentationLineClassOnce.Do(func() {
		_IntermediateRepresentationLineClass = IntermediateRepresentationLineClass{class: objc.GetClass("_TtCC7Ganache28GanacheTextAssistantRenderer30IntermediateRepresentationLine")}
	})
	return _IntermediateRepresentationLineClass
}

// GetIntermediateRepresentationLineClass returns the class object for _TtCC7Ganache28GanacheTextAssistantRenderer30IntermediateRepresentationLine.
func GetIntermediateRepresentationLineClass() IntermediateRepresentationLineClass {
	return getIntermediateRepresentationLineClass()
}

type IntermediateRepresentationLineClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ic IntermediateRepresentationLineClass) Class() objc.Class {
	return ic.class
}

// Alloc allocates memory for a new instance of the class.
func (ic IntermediateRepresentationLineClass) Alloc() IntermediateRepresentationLine {
	rv := objc.SendIfResponds[IntermediateRepresentationLine](objc.ID(ic.class), objc.Sel("alloc"))
	return rv
}

type IntermediateRepresentationLine struct {
	objectivec.Object
}

// IntermediateRepresentationLineFromID constructs a [IntermediateRepresentationLine] from an objc.ID.
func IntermediateRepresentationLineFromID(id objc.ID) IntermediateRepresentationLine {
	return IntermediateRepresentationLine{objectivec.Object{ID: id}}
}

// Ensure IntermediateRepresentationLine implements IIntermediateRepresentationLine.
var _ IIntermediateRepresentationLine = IntermediateRepresentationLine{}

// An interface definition for the [IntermediateRepresentationLine] class.
type IIntermediateRepresentationLine interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (i IntermediateRepresentationLine) Autorelease() IntermediateRepresentationLine {
	rv := objc.SendIfResponds[IntermediateRepresentationLine](i.ID, objc.Sel("autorelease"))
	return rv
}
