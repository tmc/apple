// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheTableElementSettings] class.
var (
	_GanacheGanacheTableElementSettingsClass     GanacheGanacheTableElementSettingsClass
	_GanacheGanacheTableElementSettingsClassOnce sync.Once
)

func getGanacheGanacheTableElementSettingsClass() GanacheGanacheTableElementSettingsClass {
	_GanacheGanacheTableElementSettingsClassOnce.Do(func() {
		_GanacheGanacheTableElementSettingsClass = GanacheGanacheTableElementSettingsClass{class: objc.GetClass("Ganache.GanacheTableElementSettings")}
	})
	return _GanacheGanacheTableElementSettingsClass
}

// GetGanacheGanacheTableElementSettingsClass returns the class object for Ganache.GanacheTableElementSettings.
func GetGanacheGanacheTableElementSettingsClass() GanacheGanacheTableElementSettingsClass {
	return getGanacheGanacheTableElementSettingsClass()
}

type GanacheGanacheTableElementSettingsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheTableElementSettingsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheTableElementSettingsClass) Alloc() GanacheGanacheTableElementSettings {
	rv := objc.SendIfResponds[GanacheGanacheTableElementSettings](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheTableElementSettings struct {
	objectivec.Object
}

// GanacheGanacheTableElementSettingsFromID constructs a [GanacheGanacheTableElementSettings] from an objc.ID.
func GanacheGanacheTableElementSettingsFromID(id objc.ID) GanacheGanacheTableElementSettings {
	return GanacheGanacheTableElementSettings{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheTableElementSettings implements IGanacheGanacheTableElementSettings.
var _ IGanacheGanacheTableElementSettings = GanacheGanacheTableElementSettings{}

// An interface definition for the [GanacheGanacheTableElementSettings] class.
type IGanacheGanacheTableElementSettings interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheTableElementSettings) Autorelease() GanacheGanacheTableElementSettings {
	rv := objc.SendIfResponds[GanacheGanacheTableElementSettings](g.ID, objc.Sel("autorelease"))
	return rv
}
