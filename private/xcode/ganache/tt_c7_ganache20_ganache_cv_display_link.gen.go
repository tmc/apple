// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheCVDisplayLink] class.
var (
	_GanacheCVDisplayLinkClass     GanacheCVDisplayLinkClass
	_GanacheCVDisplayLinkClassOnce sync.Once
)

func getGanacheCVDisplayLinkClass() GanacheCVDisplayLinkClass {
	_GanacheCVDisplayLinkClassOnce.Do(func() {
		_GanacheCVDisplayLinkClass = GanacheCVDisplayLinkClass{class: objc.GetClass("_TtC7Ganache20GanacheCVDisplayLink")}
	})
	return _GanacheCVDisplayLinkClass
}

// GetGanacheCVDisplayLinkClass returns the class object for _TtC7Ganache20GanacheCVDisplayLink.
func GetGanacheCVDisplayLinkClass() GanacheCVDisplayLinkClass {
	return getGanacheCVDisplayLinkClass()
}

type GanacheCVDisplayLinkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheCVDisplayLinkClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheCVDisplayLinkClass) Alloc() GanacheCVDisplayLink {
	rv := objc.SendIfResponds[GanacheCVDisplayLink](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheCVDisplayLink struct {
	objectivec.Object
}

// GanacheCVDisplayLinkFromID constructs a [GanacheCVDisplayLink] from an objc.ID.
func GanacheCVDisplayLinkFromID(id objc.ID) GanacheCVDisplayLink {
	return GanacheCVDisplayLink{objectivec.Object{ID: id}}
}

// NOTE: GanacheCVDisplayLink struct embeds objectivec.Object (parent type unavailable) but
// IGanacheCVDisplayLink embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheCVDisplayLink] class.
type IGanacheCVDisplayLink interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheCVDisplayLink) Init() GanacheCVDisplayLink {
	rv := objc.SendIfResponds[GanacheCVDisplayLink](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheCVDisplayLink) Autorelease() GanacheCVDisplayLink {
	rv := objc.SendIfResponds[GanacheCVDisplayLink](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheCVDisplayLink creates a new GanacheCVDisplayLink instance.
func NewGanacheCVDisplayLink() GanacheCVDisplayLink {
	class := getGanacheCVDisplayLinkClass()
	rv := objc.SendIfResponds[GanacheCVDisplayLink](objc.ID(class.class), objc.Sel("new"))
	return rv
}
