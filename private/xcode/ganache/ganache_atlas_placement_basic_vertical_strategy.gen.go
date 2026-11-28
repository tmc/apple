// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheAtlasPlacementBasicVerticalStrategy] class.
var (
	_GanacheAtlasPlacementBasicVerticalStrategyClass     GanacheAtlasPlacementBasicVerticalStrategyClass
	_GanacheAtlasPlacementBasicVerticalStrategyClassOnce sync.Once
)

func getGanacheAtlasPlacementBasicVerticalStrategyClass() GanacheAtlasPlacementBasicVerticalStrategyClass {
	_GanacheAtlasPlacementBasicVerticalStrategyClassOnce.Do(func() {
		_GanacheAtlasPlacementBasicVerticalStrategyClass = GanacheAtlasPlacementBasicVerticalStrategyClass{class: objc.GetClass("Ganache.AtlasPlacementBasicVerticalStrategy")}
	})
	return _GanacheAtlasPlacementBasicVerticalStrategyClass
}

// GetGanacheAtlasPlacementBasicVerticalStrategyClass returns the class object for Ganache.AtlasPlacementBasicVerticalStrategy.
func GetGanacheAtlasPlacementBasicVerticalStrategyClass() GanacheAtlasPlacementBasicVerticalStrategyClass {
	return getGanacheAtlasPlacementBasicVerticalStrategyClass()
}

type GanacheAtlasPlacementBasicVerticalStrategyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheAtlasPlacementBasicVerticalStrategyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheAtlasPlacementBasicVerticalStrategyClass) Alloc() GanacheAtlasPlacementBasicVerticalStrategy {
	rv := objc.SendIfResponds[GanacheAtlasPlacementBasicVerticalStrategy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheAtlasPlacementBasicVerticalStrategy struct {
	objectivec.Object
}

// GanacheAtlasPlacementBasicVerticalStrategyFromID constructs a [GanacheAtlasPlacementBasicVerticalStrategy] from an objc.ID.
func GanacheAtlasPlacementBasicVerticalStrategyFromID(id objc.ID) GanacheAtlasPlacementBasicVerticalStrategy {
	return GanacheAtlasPlacementBasicVerticalStrategy{objectivec.Object{ID: id}}
}

// Ensure GanacheAtlasPlacementBasicVerticalStrategy implements IGanacheAtlasPlacementBasicVerticalStrategy.
var _ IGanacheAtlasPlacementBasicVerticalStrategy = GanacheAtlasPlacementBasicVerticalStrategy{}

// An interface definition for the [GanacheAtlasPlacementBasicVerticalStrategy] class.
type IGanacheAtlasPlacementBasicVerticalStrategy interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheAtlasPlacementBasicVerticalStrategy) Autorelease() GanacheAtlasPlacementBasicVerticalStrategy {
	rv := objc.SendIfResponds[GanacheAtlasPlacementBasicVerticalStrategy](g.ID, objc.Sel("autorelease"))
	return rv
}
