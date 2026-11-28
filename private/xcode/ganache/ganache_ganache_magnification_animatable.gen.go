// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheMagnificationAnimatable] class.
var (
	_GanacheGanacheMagnificationAnimatableClass     GanacheGanacheMagnificationAnimatableClass
	_GanacheGanacheMagnificationAnimatableClassOnce sync.Once
)

func getGanacheGanacheMagnificationAnimatableClass() GanacheGanacheMagnificationAnimatableClass {
	_GanacheGanacheMagnificationAnimatableClassOnce.Do(func() {
		_GanacheGanacheMagnificationAnimatableClass = GanacheGanacheMagnificationAnimatableClass{class: objc.GetClass("Ganache.GanacheMagnificationAnimatable")}
	})
	return _GanacheGanacheMagnificationAnimatableClass
}

// GetGanacheGanacheMagnificationAnimatableClass returns the class object for Ganache.GanacheMagnificationAnimatable.
func GetGanacheGanacheMagnificationAnimatableClass() GanacheGanacheMagnificationAnimatableClass {
	return getGanacheGanacheMagnificationAnimatableClass()
}

type GanacheGanacheMagnificationAnimatableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheMagnificationAnimatableClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheMagnificationAnimatableClass) Alloc() GanacheGanacheMagnificationAnimatable {
	rv := objc.SendIfResponds[GanacheGanacheMagnificationAnimatable](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheMagnificationAnimatable struct {
	objectivec.Object
}

// GanacheGanacheMagnificationAnimatableFromID constructs a [GanacheGanacheMagnificationAnimatable] from an objc.ID.
func GanacheGanacheMagnificationAnimatableFromID(id objc.ID) GanacheGanacheMagnificationAnimatable {
	return GanacheGanacheMagnificationAnimatable{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheMagnificationAnimatable implements IGanacheGanacheMagnificationAnimatable.
var _ IGanacheGanacheMagnificationAnimatable = GanacheGanacheMagnificationAnimatable{}

// An interface definition for the [GanacheGanacheMagnificationAnimatable] class.
type IGanacheGanacheMagnificationAnimatable interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheMagnificationAnimatable) Autorelease() GanacheGanacheMagnificationAnimatable {
	rv := objc.SendIfResponds[GanacheGanacheMagnificationAnimatable](g.ID, objc.Sel("autorelease"))
	return rv
}
