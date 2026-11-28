// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheCVDisplayLink] class.
var (
	_GanacheGanacheCVDisplayLinkClass     GanacheGanacheCVDisplayLinkClass
	_GanacheGanacheCVDisplayLinkClassOnce sync.Once
)

func getGanacheGanacheCVDisplayLinkClass() GanacheGanacheCVDisplayLinkClass {
	_GanacheGanacheCVDisplayLinkClassOnce.Do(func() {
		_GanacheGanacheCVDisplayLinkClass = GanacheGanacheCVDisplayLinkClass{class: objc.GetClass("Ganache.GanacheCVDisplayLink")}
	})
	return _GanacheGanacheCVDisplayLinkClass
}

// GetGanacheGanacheCVDisplayLinkClass returns the class object for Ganache.GanacheCVDisplayLink.
func GetGanacheGanacheCVDisplayLinkClass() GanacheGanacheCVDisplayLinkClass {
	return getGanacheGanacheCVDisplayLinkClass()
}

type GanacheGanacheCVDisplayLinkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheCVDisplayLinkClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheCVDisplayLinkClass) Alloc() GanacheGanacheCVDisplayLink {
	rv := objc.SendIfResponds[GanacheGanacheCVDisplayLink](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheCVDisplayLink struct {
	objectivec.Object
}

// GanacheGanacheCVDisplayLinkFromID constructs a [GanacheGanacheCVDisplayLink] from an objc.ID.
func GanacheGanacheCVDisplayLinkFromID(id objc.ID) GanacheGanacheCVDisplayLink {
	return GanacheGanacheCVDisplayLink{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheCVDisplayLink implements IGanacheGanacheCVDisplayLink.
var _ IGanacheGanacheCVDisplayLink = GanacheGanacheCVDisplayLink{}

// An interface definition for the [GanacheGanacheCVDisplayLink] class.
type IGanacheGanacheCVDisplayLink interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheCVDisplayLink) Autorelease() GanacheGanacheCVDisplayLink {
	rv := objc.SendIfResponds[GanacheGanacheCVDisplayLink](g.ID, objc.Sel("autorelease"))
	return rv
}
