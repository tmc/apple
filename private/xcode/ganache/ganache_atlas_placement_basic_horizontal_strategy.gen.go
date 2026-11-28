// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheAtlasPlacementBasicHorizontalStrategy] class.
var (
	_GanacheAtlasPlacementBasicHorizontalStrategyClass     GanacheAtlasPlacementBasicHorizontalStrategyClass
	_GanacheAtlasPlacementBasicHorizontalStrategyClassOnce sync.Once
)

func getGanacheAtlasPlacementBasicHorizontalStrategyClass() GanacheAtlasPlacementBasicHorizontalStrategyClass {
	_GanacheAtlasPlacementBasicHorizontalStrategyClassOnce.Do(func() {
		_GanacheAtlasPlacementBasicHorizontalStrategyClass = GanacheAtlasPlacementBasicHorizontalStrategyClass{class: objc.GetClass("Ganache.AtlasPlacementBasicHorizontalStrategy")}
	})
	return _GanacheAtlasPlacementBasicHorizontalStrategyClass
}

// GetGanacheAtlasPlacementBasicHorizontalStrategyClass returns the class object for Ganache.AtlasPlacementBasicHorizontalStrategy.
func GetGanacheAtlasPlacementBasicHorizontalStrategyClass() GanacheAtlasPlacementBasicHorizontalStrategyClass {
	return getGanacheAtlasPlacementBasicHorizontalStrategyClass()
}

type GanacheAtlasPlacementBasicHorizontalStrategyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheAtlasPlacementBasicHorizontalStrategyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheAtlasPlacementBasicHorizontalStrategyClass) Alloc() GanacheAtlasPlacementBasicHorizontalStrategy {
	rv := objc.SendIfResponds[GanacheAtlasPlacementBasicHorizontalStrategy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheAtlasPlacementBasicHorizontalStrategy struct {
	objectivec.Object
}

// GanacheAtlasPlacementBasicHorizontalStrategyFromID constructs a [GanacheAtlasPlacementBasicHorizontalStrategy] from an objc.ID.
func GanacheAtlasPlacementBasicHorizontalStrategyFromID(id objc.ID) GanacheAtlasPlacementBasicHorizontalStrategy {
	return GanacheAtlasPlacementBasicHorizontalStrategy{objectivec.Object{ID: id}}
}

// Ensure GanacheAtlasPlacementBasicHorizontalStrategy implements IGanacheAtlasPlacementBasicHorizontalStrategy.
var _ IGanacheAtlasPlacementBasicHorizontalStrategy = GanacheAtlasPlacementBasicHorizontalStrategy{}

// An interface definition for the [GanacheAtlasPlacementBasicHorizontalStrategy] class.
type IGanacheAtlasPlacementBasicHorizontalStrategy interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheAtlasPlacementBasicHorizontalStrategy) Autorelease() GanacheAtlasPlacementBasicHorizontalStrategy {
	rv := objc.SendIfResponds[GanacheAtlasPlacementBasicHorizontalStrategy](g.ID, objc.Sel("autorelease"))
	return rv
}
