// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerField] class.
var (
	_GanacheTensorViewerFieldClass     GanacheTensorViewerFieldClass
	_GanacheTensorViewerFieldClassOnce sync.Once
)

func getGanacheTensorViewerFieldClass() GanacheTensorViewerFieldClass {
	_GanacheTensorViewerFieldClassOnce.Do(func() {
		_GanacheTensorViewerFieldClass = GanacheTensorViewerFieldClass{class: objc.GetClass("_TtC19GanacheTensorViewer24GanacheTensorViewerField")}
	})
	return _GanacheTensorViewerFieldClass
}

// GetGanacheTensorViewerFieldClass returns the class object for _TtC19GanacheTensorViewer24GanacheTensorViewerField.
func GetGanacheTensorViewerFieldClass() GanacheTensorViewerFieldClass {
	return getGanacheTensorViewerFieldClass()
}

type GanacheTensorViewerFieldClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerFieldClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerFieldClass) Alloc() GanacheTensorViewerField {
	rv := objc.SendIfResponds[GanacheTensorViewerField](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheTensorViewerField.Title]
//   - [GanacheTensorViewerField.Subtitle]
//   - [GanacheTensorViewerField.Tooltip]
//   - [GanacheTensorViewerField.Type]
//   - [GanacheTensorViewerField.Rows]
//   - [GanacheTensorViewerField.Components]
//   - [GanacheTensorViewerField.FieldVisible]
//   - [GanacheTensorViewerField.FieldFixed]
//   - [GanacheTensorViewerField.FieldColor]
type GanacheTensorViewerField struct {
	objectivec.Object
}

// GanacheTensorViewerFieldFromID constructs a [GanacheTensorViewerField] from an objc.ID.
func GanacheTensorViewerFieldFromID(id objc.ID) GanacheTensorViewerField {
	return GanacheTensorViewerField{objectivec.Object{ID: id}}
}

// NOTE: GanacheTensorViewerField struct embeds objectivec.Object (parent type unavailable) but
// IGanacheTensorViewerField embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheTensorViewerField] class.
//
// # Methods
//
//   - [IGanacheTensorViewerField.Title]
//   - [IGanacheTensorViewerField.Subtitle]
//   - [IGanacheTensorViewerField.Tooltip]
//   - [IGanacheTensorViewerField.Type]
//   - [IGanacheTensorViewerField.Rows]
//   - [IGanacheTensorViewerField.Components]
//   - [IGanacheTensorViewerField.FieldVisible]
//   - [IGanacheTensorViewerField.FieldFixed]
//   - [IGanacheTensorViewerField.FieldColor]
type IGanacheTensorViewerField interface {
	objectivec.IObject

	// Topic: Methods

	Title() string
	Subtitle() string
	Tooltip() string
	Type() uint64
	Rows() uint64
	Components() uint64
	FieldVisible() bool
	FieldFixed() bool
	FieldColor() bool
}

// Init initializes the instance.
func (g GanacheTensorViewerField) Init() GanacheTensorViewerField {
	rv := objc.SendIfResponds[GanacheTensorViewerField](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerField) Autorelease() GanacheTensorViewerField {
	rv := objc.SendIfResponds[GanacheTensorViewerField](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorViewerField creates a new GanacheTensorViewerField instance.
func NewGanacheTensorViewerField() GanacheTensorViewerField {
	class := getGanacheTensorViewerFieldClass()
	rv := objc.SendIfResponds[GanacheTensorViewerField](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GanacheTensorViewerField) Title() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("title"))
	return foundation.NSStringFromID(rv).String()
}
func (g GanacheTensorViewerField) Subtitle() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subtitle"))
	return foundation.NSStringFromID(rv).String()
}
func (g GanacheTensorViewerField) Tooltip() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tooltip"))
	return foundation.NSStringFromID(rv).String()
}
func (g GanacheTensorViewerField) Type() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("type"))
	return rv
}
func (g GanacheTensorViewerField) Rows() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("rows"))
	return rv
}
func (g GanacheTensorViewerField) Components() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("components"))
	return rv
}
func (g GanacheTensorViewerField) FieldVisible() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("fieldVisible"))
	return rv
}
func (g GanacheTensorViewerField) FieldFixed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("fieldFixed"))
	return rv
}
func (g GanacheTensorViewerField) FieldColor() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("fieldColor"))
	return rv
}
