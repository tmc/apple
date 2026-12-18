// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerGanacheTensorViewerField] class.
var (
	_GanacheTensorViewerGanacheTensorViewerFieldClass     GanacheTensorViewerGanacheTensorViewerFieldClass
	_GanacheTensorViewerGanacheTensorViewerFieldClassOnce sync.Once
)

func getGanacheTensorViewerGanacheTensorViewerFieldClass() GanacheTensorViewerGanacheTensorViewerFieldClass {
	_GanacheTensorViewerGanacheTensorViewerFieldClassOnce.Do(func() {
		_GanacheTensorViewerGanacheTensorViewerFieldClass = GanacheTensorViewerGanacheTensorViewerFieldClass{class: objc.GetClass("GanacheTensorViewer.GanacheTensorViewerField")}
	})
	return _GanacheTensorViewerGanacheTensorViewerFieldClass
}

// GetGanacheTensorViewerGanacheTensorViewerFieldClass returns the class object for GanacheTensorViewer.GanacheTensorViewerField.
func GetGanacheTensorViewerGanacheTensorViewerFieldClass() GanacheTensorViewerGanacheTensorViewerFieldClass {
	return getGanacheTensorViewerGanacheTensorViewerFieldClass()
}

type GanacheTensorViewerGanacheTensorViewerFieldClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerGanacheTensorViewerFieldClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerGanacheTensorViewerFieldClass) Alloc() GanacheTensorViewerGanacheTensorViewerField {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerField](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheTensorViewerGanacheTensorViewerField.Components]
//   - [GanacheTensorViewerGanacheTensorViewerField.FieldColor]
//   - [GanacheTensorViewerGanacheTensorViewerField.FieldCompare]
//   - [GanacheTensorViewerGanacheTensorViewerField.FieldFixed]
//   - [GanacheTensorViewerGanacheTensorViewerField.FieldVisible]
//   - [GanacheTensorViewerGanacheTensorViewerField.Rows]
//   - [GanacheTensorViewerGanacheTensorViewerField.Subtitle]
//   - [GanacheTensorViewerGanacheTensorViewerField.Title]
//   - [GanacheTensorViewerGanacheTensorViewerField.Tooltip]
//   - [GanacheTensorViewerGanacheTensorViewerField.Type]
type GanacheTensorViewerGanacheTensorViewerField struct {
	objectivec.Object
}

// GanacheTensorViewerGanacheTensorViewerFieldFromID constructs a [GanacheTensorViewerGanacheTensorViewerField] from an objc.ID.
func GanacheTensorViewerGanacheTensorViewerFieldFromID(id objc.ID) GanacheTensorViewerGanacheTensorViewerField {
	return GanacheTensorViewerGanacheTensorViewerField{objectivec.Object{ID: id}}
}

// Ensure GanacheTensorViewerGanacheTensorViewerField implements IGanacheTensorViewerGanacheTensorViewerField.
var _ IGanacheTensorViewerGanacheTensorViewerField = GanacheTensorViewerGanacheTensorViewerField{}

// An interface definition for the [GanacheTensorViewerGanacheTensorViewerField] class.
//
// # Methods
//
//   - [IGanacheTensorViewerGanacheTensorViewerField.Components]
//   - [IGanacheTensorViewerGanacheTensorViewerField.FieldColor]
//   - [IGanacheTensorViewerGanacheTensorViewerField.FieldCompare]
//   - [IGanacheTensorViewerGanacheTensorViewerField.FieldFixed]
//   - [IGanacheTensorViewerGanacheTensorViewerField.FieldVisible]
//   - [IGanacheTensorViewerGanacheTensorViewerField.Rows]
//   - [IGanacheTensorViewerGanacheTensorViewerField.Subtitle]
//   - [IGanacheTensorViewerGanacheTensorViewerField.Title]
//   - [IGanacheTensorViewerGanacheTensorViewerField.Tooltip]
//   - [IGanacheTensorViewerGanacheTensorViewerField.Type]
type IGanacheTensorViewerGanacheTensorViewerField interface {
	objectivec.IObject

	// Topic: Methods

	Components() uint64
	FieldColor() bool
	FieldCompare() bool
	FieldFixed() bool
	FieldVisible() bool
	Rows() uint64
	Subtitle() string
	Title() string
	Tooltip() string
	Type() uint64
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerGanacheTensorViewerField) Autorelease() GanacheTensorViewerGanacheTensorViewerField {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorViewerField](g.ID, objc.Sel("autorelease"))
	return rv
}

func (g GanacheTensorViewerGanacheTensorViewerField) Components() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("components"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerField) FieldColor() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("fieldColor"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerField) FieldCompare() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("fieldCompare"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerField) FieldFixed() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("fieldFixed"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerField) FieldVisible() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("fieldVisible"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerField) Rows() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("rows"))
	return rv
}
func (g GanacheTensorViewerGanacheTensorViewerField) Subtitle() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subtitle"))
	return foundation.NSStringFromID(rv).String()
}
func (g GanacheTensorViewerGanacheTensorViewerField) Title() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("title"))
	return foundation.NSStringFromID(rv).String()
}
func (g GanacheTensorViewerGanacheTensorViewerField) Tooltip() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tooltip"))
	return foundation.NSStringFromID(rv).String()
}
func (g GanacheTensorViewerGanacheTensorViewerField) Type() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("type"))
	return rv
}
