// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AtlasPlacementBasicVerticalStrategy] class.
var (
	_AtlasPlacementBasicVerticalStrategyClass     AtlasPlacementBasicVerticalStrategyClass
	_AtlasPlacementBasicVerticalStrategyClassOnce sync.Once
)

func getAtlasPlacementBasicVerticalStrategyClass() AtlasPlacementBasicVerticalStrategyClass {
	_AtlasPlacementBasicVerticalStrategyClassOnce.Do(func() {
		_AtlasPlacementBasicVerticalStrategyClass = AtlasPlacementBasicVerticalStrategyClass{class: objc.GetClass("_TtC7Ganache35AtlasPlacementBasicVerticalStrategy")}
	})
	return _AtlasPlacementBasicVerticalStrategyClass
}

// GetAtlasPlacementBasicVerticalStrategyClass returns the class object for _TtC7Ganache35AtlasPlacementBasicVerticalStrategy.
func GetAtlasPlacementBasicVerticalStrategyClass() AtlasPlacementBasicVerticalStrategyClass {
	return getAtlasPlacementBasicVerticalStrategyClass()
}

type AtlasPlacementBasicVerticalStrategyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AtlasPlacementBasicVerticalStrategyClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AtlasPlacementBasicVerticalStrategyClass) Alloc() AtlasPlacementBasicVerticalStrategy {
	rv := objc.SendIfResponds[AtlasPlacementBasicVerticalStrategy](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

type AtlasPlacementBasicVerticalStrategy struct {
	objectivec.Object
}

// AtlasPlacementBasicVerticalStrategyFromID constructs a [AtlasPlacementBasicVerticalStrategy] from an objc.ID.
func AtlasPlacementBasicVerticalStrategyFromID(id objc.ID) AtlasPlacementBasicVerticalStrategy {
	return AtlasPlacementBasicVerticalStrategy{objectivec.Object{ID: id}}
}

// NOTE: AtlasPlacementBasicVerticalStrategy struct embeds objectivec.Object (parent type unavailable) but
// IAtlasPlacementBasicVerticalStrategy embeds the parent interface; skip compile-time assertion.

// An interface definition for the [AtlasPlacementBasicVerticalStrategy] class.
type IAtlasPlacementBasicVerticalStrategy interface {
	objectivec.IObject
}

// Init initializes the instance.
func (a AtlasPlacementBasicVerticalStrategy) Init() AtlasPlacementBasicVerticalStrategy {
	rv := objc.SendIfResponds[AtlasPlacementBasicVerticalStrategy](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AtlasPlacementBasicVerticalStrategy) Autorelease() AtlasPlacementBasicVerticalStrategy {
	rv := objc.SendIfResponds[AtlasPlacementBasicVerticalStrategy](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAtlasPlacementBasicVerticalStrategy creates a new AtlasPlacementBasicVerticalStrategy instance.
func NewAtlasPlacementBasicVerticalStrategy() AtlasPlacementBasicVerticalStrategy {
	class := getAtlasPlacementBasicVerticalStrategyClass()
	rv := objc.SendIfResponds[AtlasPlacementBasicVerticalStrategy](objc.ID(class.class), objc.Sel("new"))
	return rv
}
