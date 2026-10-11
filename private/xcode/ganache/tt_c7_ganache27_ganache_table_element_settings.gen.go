// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTableElementSettings] class.
var (
	_GanacheTableElementSettingsClass     GanacheTableElementSettingsClass
	_GanacheTableElementSettingsClassOnce sync.Once
)

func getGanacheTableElementSettingsClass() GanacheTableElementSettingsClass {
	_GanacheTableElementSettingsClassOnce.Do(func() {
		_GanacheTableElementSettingsClass = GanacheTableElementSettingsClass{class: objc.GetClass("_TtC7Ganache27GanacheTableElementSettings")}
	})
	return _GanacheTableElementSettingsClass
}

// GetGanacheTableElementSettingsClass returns the class object for _TtC7Ganache27GanacheTableElementSettings.
func GetGanacheTableElementSettingsClass() GanacheTableElementSettingsClass {
	return getGanacheTableElementSettingsClass()
}

type GanacheTableElementSettingsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTableElementSettingsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTableElementSettingsClass) Alloc() GanacheTableElementSettings {
	rv := objc.SendIfResponds[GanacheTableElementSettings](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTableElementSettings struct {
	objectivec.Object
}

// GanacheTableElementSettingsFromID constructs a [GanacheTableElementSettings] from an objc.ID.
func GanacheTableElementSettingsFromID(id objc.ID) GanacheTableElementSettings {
	return GanacheTableElementSettings{objectivec.Object{ID: id}}
}

// NOTE: GanacheTableElementSettings struct embeds objectivec.Object (parent type unavailable) but
// IGanacheTableElementSettings embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheTableElementSettings] class.
type IGanacheTableElementSettings interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheTableElementSettings) Init() GanacheTableElementSettings {
	rv := objc.SendIfResponds[GanacheTableElementSettings](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTableElementSettings) Autorelease() GanacheTableElementSettings {
	rv := objc.SendIfResponds[GanacheTableElementSettings](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTableElementSettings creates a new GanacheTableElementSettings instance.
func NewGanacheTableElementSettings() GanacheTableElementSettings {
	class := getGanacheTableElementSettingsClass()
	rv := objc.SendIfResponds[GanacheTableElementSettings](objc.ID(class.class), objc.Sel("new"))
	return rv
}
