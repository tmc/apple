// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AtlasPlacementBasicHorizontalStrategy] class.
var (
	_AtlasPlacementBasicHorizontalStrategyClass     AtlasPlacementBasicHorizontalStrategyClass
	_AtlasPlacementBasicHorizontalStrategyClassOnce sync.Once
)

func getAtlasPlacementBasicHorizontalStrategyClass() AtlasPlacementBasicHorizontalStrategyClass {
	_AtlasPlacementBasicHorizontalStrategyClassOnce.Do(func() {
		_AtlasPlacementBasicHorizontalStrategyClass = AtlasPlacementBasicHorizontalStrategyClass{class: objc.GetClass("_TtC7Ganache37AtlasPlacementBasicHorizontalStrategy")}
	})
	return _AtlasPlacementBasicHorizontalStrategyClass
}

// GetAtlasPlacementBasicHorizontalStrategyClass returns the class object for _TtC7Ganache37AtlasPlacementBasicHorizontalStrategy.
func GetAtlasPlacementBasicHorizontalStrategyClass() AtlasPlacementBasicHorizontalStrategyClass {
	return getAtlasPlacementBasicHorizontalStrategyClass()
}

type AtlasPlacementBasicHorizontalStrategyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AtlasPlacementBasicHorizontalStrategyClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AtlasPlacementBasicHorizontalStrategyClass) Alloc() AtlasPlacementBasicHorizontalStrategy {
	rv := objc.SendIfResponds[AtlasPlacementBasicHorizontalStrategy](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

type AtlasPlacementBasicHorizontalStrategy struct {
	objectivec.Object
}

// AtlasPlacementBasicHorizontalStrategyFromID constructs a [AtlasPlacementBasicHorizontalStrategy] from an objc.ID.
func AtlasPlacementBasicHorizontalStrategyFromID(id objc.ID) AtlasPlacementBasicHorizontalStrategy {
	return AtlasPlacementBasicHorizontalStrategy{objectivec.Object{ID: id}}
}

// NOTE: AtlasPlacementBasicHorizontalStrategy struct embeds objectivec.Object (parent type unavailable) but
// IAtlasPlacementBasicHorizontalStrategy embeds the parent interface; skip compile-time assertion.

// An interface definition for the [AtlasPlacementBasicHorizontalStrategy] class.
type IAtlasPlacementBasicHorizontalStrategy interface {
	objectivec.IObject
}

// Init initializes the instance.
func (a AtlasPlacementBasicHorizontalStrategy) Init() AtlasPlacementBasicHorizontalStrategy {
	rv := objc.SendIfResponds[AtlasPlacementBasicHorizontalStrategy](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AtlasPlacementBasicHorizontalStrategy) Autorelease() AtlasPlacementBasicHorizontalStrategy {
	rv := objc.SendIfResponds[AtlasPlacementBasicHorizontalStrategy](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAtlasPlacementBasicHorizontalStrategy creates a new AtlasPlacementBasicHorizontalStrategy instance.
func NewAtlasPlacementBasicHorizontalStrategy() AtlasPlacementBasicHorizontalStrategy {
	class := getAtlasPlacementBasicHorizontalStrategyClass()
	rv := objc.SendIfResponds[AtlasPlacementBasicHorizontalStrategy](objc.ID(class.class), objc.Sel("new"))
	return rv
}
