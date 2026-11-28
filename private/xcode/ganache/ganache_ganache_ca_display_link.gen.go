// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheCADisplayLink] class.
var (
	_GanacheGanacheCADisplayLinkClass     GanacheGanacheCADisplayLinkClass
	_GanacheGanacheCADisplayLinkClassOnce sync.Once
)

func getGanacheGanacheCADisplayLinkClass() GanacheGanacheCADisplayLinkClass {
	_GanacheGanacheCADisplayLinkClassOnce.Do(func() {
		_GanacheGanacheCADisplayLinkClass = GanacheGanacheCADisplayLinkClass{class: objc.GetClass("Ganache.GanacheCADisplayLink")}
	})
	return _GanacheGanacheCADisplayLinkClass
}

// GetGanacheGanacheCADisplayLinkClass returns the class object for Ganache.GanacheCADisplayLink.
func GetGanacheGanacheCADisplayLinkClass() GanacheGanacheCADisplayLinkClass {
	return getGanacheGanacheCADisplayLinkClass()
}

type GanacheGanacheCADisplayLinkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheCADisplayLinkClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheCADisplayLinkClass) Alloc() GanacheGanacheCADisplayLink {
	rv := objc.SendIfResponds[GanacheGanacheCADisplayLink](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheCADisplayLink struct {
	objectivec.Object
}

// GanacheGanacheCADisplayLinkFromID constructs a [GanacheGanacheCADisplayLink] from an objc.ID.
func GanacheGanacheCADisplayLinkFromID(id objc.ID) GanacheGanacheCADisplayLink {
	return GanacheGanacheCADisplayLink{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheCADisplayLink implements IGanacheGanacheCADisplayLink.
var _ IGanacheGanacheCADisplayLink = GanacheGanacheCADisplayLink{}

// An interface definition for the [GanacheGanacheCADisplayLink] class.
type IGanacheGanacheCADisplayLink interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheCADisplayLink) Autorelease() GanacheGanacheCADisplayLink {
	rv := objc.SendIfResponds[GanacheGanacheCADisplayLink](g.ID, objc.Sel("autorelease"))
	return rv
}
