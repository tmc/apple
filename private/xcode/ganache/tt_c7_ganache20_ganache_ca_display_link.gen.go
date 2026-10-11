// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheCADisplayLink] class.
var (
	_GanacheCADisplayLinkClass     GanacheCADisplayLinkClass
	_GanacheCADisplayLinkClassOnce sync.Once
)

func getGanacheCADisplayLinkClass() GanacheCADisplayLinkClass {
	_GanacheCADisplayLinkClassOnce.Do(func() {
		_GanacheCADisplayLinkClass = GanacheCADisplayLinkClass{class: objc.GetClass("_TtC7Ganache20GanacheCADisplayLink")}
	})
	return _GanacheCADisplayLinkClass
}

// GetGanacheCADisplayLinkClass returns the class object for _TtC7Ganache20GanacheCADisplayLink.
func GetGanacheCADisplayLinkClass() GanacheCADisplayLinkClass {
	return getGanacheCADisplayLinkClass()
}

type GanacheCADisplayLinkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheCADisplayLinkClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheCADisplayLinkClass) Alloc() GanacheCADisplayLink {
	rv := objc.SendIfResponds[GanacheCADisplayLink](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheCADisplayLink struct {
	objectivec.Object
}

// GanacheCADisplayLinkFromID constructs a [GanacheCADisplayLink] from an objc.ID.
func GanacheCADisplayLinkFromID(id objc.ID) GanacheCADisplayLink {
	return GanacheCADisplayLink{objectivec.Object{ID: id}}
}

// NOTE: GanacheCADisplayLink struct embeds objectivec.Object (parent type unavailable) but
// IGanacheCADisplayLink embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheCADisplayLink] class.
type IGanacheCADisplayLink interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheCADisplayLink) Init() GanacheCADisplayLink {
	rv := objc.SendIfResponds[GanacheCADisplayLink](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheCADisplayLink) Autorelease() GanacheCADisplayLink {
	rv := objc.SendIfResponds[GanacheCADisplayLink](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheCADisplayLink creates a new GanacheCADisplayLink instance.
func NewGanacheCADisplayLink() GanacheCADisplayLink {
	class := getGanacheCADisplayLinkClass()
	rv := objc.SendIfResponds[GanacheCADisplayLink](objc.ID(class.class), objc.Sel("new"))
	return rv
}
