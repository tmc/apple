// Code generated from Apple documentation for ganachebufferviewer. DO NOT EDIT.

package ganachebufferviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheBufferViewerStyle] class.
var (
	_GanacheBufferViewerStyleClass     GanacheBufferViewerStyleClass
	_GanacheBufferViewerStyleClassOnce sync.Once
)

func getGanacheBufferViewerStyleClass() GanacheBufferViewerStyleClass {
	_GanacheBufferViewerStyleClassOnce.Do(func() {
		_GanacheBufferViewerStyleClass = GanacheBufferViewerStyleClass{class: objc.GetClass("GanacheBufferViewerStyle")}
	})
	return _GanacheBufferViewerStyleClass
}

// GetGanacheBufferViewerStyleClass returns the class object for GanacheBufferViewerStyle.
func GetGanacheBufferViewerStyleClass() GanacheBufferViewerStyleClass {
	return getGanacheBufferViewerStyleClass()
}

type GanacheBufferViewerStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheBufferViewerStyleClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheBufferViewerStyleClass) Alloc() GanacheBufferViewerStyle {
	rv := objc.SendIfResponds[GanacheBufferViewerStyle](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheBufferViewerStyle.CellPadding]
//   - [GanacheBufferViewerStyle.CellSizeForFieldTypeTitleSubtitleDesiredWidthOutWidthOutHeightOutMinWidthOutMaxWidth]
//   - [GanacheBufferViewerStyle.CellWidthForComponentsComponentWidth]
//   - [GanacheBufferViewerStyle.DataCharacterSize]
//   - [GanacheBufferViewerStyle.DataFont]
//   - [GanacheBufferViewerStyle.DataLabelFont]
//   - [GanacheBufferViewerStyle.DefaultCellSelection]
//   - [GanacheBufferViewerStyle.DefaultLengthForTypeOutDefaultLengthOutMinLengthOutMaxLength]
//   - [GanacheBufferViewerStyle.DisplayNameForTypeRowsComponentsDecorative]
//   - [GanacheBufferViewerStyle.DisplayValueImaginaryTypeMaxCharacters]
//   - [GanacheBufferViewerStyle.HeaderHeight]
//   - [GanacheBufferViewerStyle.OffsetInHexadecimal]
//   - [GanacheBufferViewerStyle.SetOffsetInHexadecimal]
//   - [GanacheBufferViewerStyle.OffsetVisible]
//   - [GanacheBufferViewerStyle.RowPinned]
//   - [GanacheBufferViewerStyle.StatusErrorImageOfSize]
//   - [GanacheBufferViewerStyle.StatusMessageImageOfSize]
//   - [GanacheBufferViewerStyle.StatusWarningImageOfSize]
//   - [GanacheBufferViewerStyle.SubtitleFont]
//   - [GanacheBufferViewerStyle.SwitchNameForType]
//   - [GanacheBufferViewerStyle.SwitchTypesForType]
//   - [GanacheBufferViewerStyle.TextPadding]
//   - [GanacheBufferViewerStyle.TitleFont]
type GanacheBufferViewerStyle struct {
	objectivec.Object
}

// GanacheBufferViewerStyleFromID constructs a [GanacheBufferViewerStyle] from an objc.ID.
func GanacheBufferViewerStyleFromID(id objc.ID) GanacheBufferViewerStyle {
	return GanacheBufferViewerStyle{objectivec.Object{ID: id}}
}

// Ensure GanacheBufferViewerStyle implements IGanacheBufferViewerStyle.
var _ IGanacheBufferViewerStyle = GanacheBufferViewerStyle{}

// An interface definition for the [GanacheBufferViewerStyle] class.
//
// # Methods
//
//   - [IGanacheBufferViewerStyle.CellPadding]
//   - [IGanacheBufferViewerStyle.CellSizeForFieldTypeTitleSubtitleDesiredWidthOutWidthOutHeightOutMinWidthOutMaxWidth]
//   - [IGanacheBufferViewerStyle.CellWidthForComponentsComponentWidth]
//   - [IGanacheBufferViewerStyle.DataCharacterSize]
//   - [IGanacheBufferViewerStyle.DataFont]
//   - [IGanacheBufferViewerStyle.DataLabelFont]
//   - [IGanacheBufferViewerStyle.DefaultCellSelection]
//   - [IGanacheBufferViewerStyle.DefaultLengthForTypeOutDefaultLengthOutMinLengthOutMaxLength]
//   - [IGanacheBufferViewerStyle.DisplayNameForTypeRowsComponentsDecorative]
//   - [IGanacheBufferViewerStyle.DisplayValueImaginaryTypeMaxCharacters]
//   - [IGanacheBufferViewerStyle.HeaderHeight]
//   - [IGanacheBufferViewerStyle.OffsetInHexadecimal]
//   - [IGanacheBufferViewerStyle.SetOffsetInHexadecimal]
//   - [IGanacheBufferViewerStyle.OffsetVisible]
//   - [IGanacheBufferViewerStyle.RowPinned]
//   - [IGanacheBufferViewerStyle.StatusErrorImageOfSize]
//   - [IGanacheBufferViewerStyle.StatusMessageImageOfSize]
//   - [IGanacheBufferViewerStyle.StatusWarningImageOfSize]
//   - [IGanacheBufferViewerStyle.SubtitleFont]
//   - [IGanacheBufferViewerStyle.SwitchNameForType]
//   - [IGanacheBufferViewerStyle.SwitchTypesForType]
//   - [IGanacheBufferViewerStyle.TextPadding]
//   - [IGanacheBufferViewerStyle.TitleFont]
type IGanacheBufferViewerStyle interface {
	objectivec.IObject

	// Topic: Methods

	CellPadding() int64
	CellSizeForFieldTypeTitleSubtitleDesiredWidthOutWidthOutHeightOutMinWidthOutMaxWidth(field objectivec.IObject, type_ uint64, title objectivec.IObject, subtitle objectivec.IObject, width int64, width2 *int64, height *int64, width3 *int64, width4 *int64)
	CellWidthForComponentsComponentWidth(components uint64, width float64) int64
	DataCharacterSize() corefoundation.CGSize
	DataFont() appkit.NSFont
	DataLabelFont() appkit.NSFont
	DefaultCellSelection() bool
	DefaultLengthForTypeOutDefaultLengthOutMinLengthOutMaxLength(type_ uint64, length *int64, length2 *int64, length3 *int64)
	DisplayNameForTypeRowsComponentsDecorative(type_ uint64, rows uint64, components uint64, decorative bool) objectivec.IObject
	DisplayValueImaginaryTypeMaxCharacters(value objectivec.IObject, imaginary objectivec.IObject, type_ uint64, characters uint64) objectivec.IObject
	HeaderHeight() int64
	OffsetInHexadecimal() bool
	SetOffsetInHexadecimal(value bool)
	OffsetVisible() bool
	RowPinned() bool
	StatusErrorImageOfSize(size uint64) objectivec.IObject
	StatusMessageImageOfSize(size uint64) objectivec.IObject
	StatusWarningImageOfSize(size uint64) objectivec.IObject
	SubtitleFont() appkit.NSFont
	SwitchNameForType(type_ uint64) objectivec.IObject
	SwitchTypesForType(type_ uint64) objectivec.IObject
	TextPadding() int64
	TitleFont() appkit.NSFont
}

// Init initializes the instance.
func (g GanacheBufferViewerStyle) Init() GanacheBufferViewerStyle {
	rv := objc.SendIfResponds[GanacheBufferViewerStyle](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheBufferViewerStyle) Autorelease() GanacheBufferViewerStyle {
	rv := objc.SendIfResponds[GanacheBufferViewerStyle](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheBufferViewerStyle creates a new GanacheBufferViewerStyle instance.
func NewGanacheBufferViewerStyle() GanacheBufferViewerStyle {
	class := getGanacheBufferViewerStyleClass()
	rv := objc.SendIfResponds[GanacheBufferViewerStyle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GanacheBufferViewerStyle) CellSizeForFieldTypeTitleSubtitleDesiredWidthOutWidthOutHeightOutMinWidthOutMaxWidth(field objectivec.IObject, type_ uint64, title objectivec.IObject, subtitle objectivec.IObject, width int64, width2 *int64, height *int64, width3 *int64, width4 *int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cellSizeForField:type:title:subtitle:desiredWidth:outWidth:outHeight:outMinWidth:outMaxWidth:"), field, type_, title, subtitle, width, width2, height, width3, width4)
}
func (g GanacheBufferViewerStyle) CellWidthForComponentsComponentWidth(components uint64, width float64) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("cellWidthForComponents:componentWidth:"), components, width)
	return rv
}
func (g GanacheBufferViewerStyle) DefaultLengthForTypeOutDefaultLengthOutMinLengthOutMaxLength(type_ uint64, length *int64, length2 *int64, length3 *int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("defaultLengthForType:outDefaultLength:outMinLength:outMaxLength:"), type_, length, length2, length3)
}
func (g GanacheBufferViewerStyle) DisplayNameForTypeRowsComponentsDecorative(type_ uint64, rows uint64, components uint64, decorative bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("displayNameForType:rows:components:decorative:"), type_, rows, components, decorative)
	return objectivec.Object{ID: rv}
}
func (g GanacheBufferViewerStyle) DisplayValueImaginaryTypeMaxCharacters(value objectivec.IObject, imaginary objectivec.IObject, type_ uint64, characters uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("displayValue:imaginary:type:maxCharacters:"), value, imaginary, type_, characters)
	return objectivec.Object{ID: rv}
}
func (g GanacheBufferViewerStyle) StatusErrorImageOfSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("statusErrorImageOfSize:"), size)
	return objectivec.Object{ID: rv}
}
func (g GanacheBufferViewerStyle) StatusMessageImageOfSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("statusMessageImageOfSize:"), size)
	return objectivec.Object{ID: rv}
}
func (g GanacheBufferViewerStyle) StatusWarningImageOfSize(size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("statusWarningImageOfSize:"), size)
	return objectivec.Object{ID: rv}
}
func (g GanacheBufferViewerStyle) SwitchNameForType(type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("switchNameForType:"), type_)
	return objectivec.Object{ID: rv}
}
func (g GanacheBufferViewerStyle) SwitchTypesForType(type_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("switchTypesForType:"), type_)
	return objectivec.Object{ID: rv}
}

func (g GanacheBufferViewerStyle) CellPadding() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("cellPadding"))
	return rv
}
func (g GanacheBufferViewerStyle) DataCharacterSize() corefoundation.CGSize {
	rv := objc.SendIfResponds[corefoundation.CGSize](g.ID, objc.Sel("dataCharacterSize"))
	return corefoundation.CGSize(rv)
}
func (g GanacheBufferViewerStyle) DataFont() appkit.NSFont {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dataFont"))
	return appkit.NSFontFromID(objc.ID(rv))
}
func (g GanacheBufferViewerStyle) DataLabelFont() appkit.NSFont {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dataLabelFont"))
	return appkit.NSFontFromID(objc.ID(rv))
}
func (g GanacheBufferViewerStyle) DefaultCellSelection() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("defaultCellSelection"))
	return rv
}
func (g GanacheBufferViewerStyle) HeaderHeight() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("headerHeight"))
	return rv
}
func (g GanacheBufferViewerStyle) OffsetInHexadecimal() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("offsetInHexadecimal"))
	return rv
}
func (g GanacheBufferViewerStyle) SetOffsetInHexadecimal(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOffsetInHexadecimal:"), value)
}
func (g GanacheBufferViewerStyle) OffsetVisible() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("offsetVisible"))
	return rv
}
func (g GanacheBufferViewerStyle) RowPinned() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("rowPinned"))
	return rv
}
func (g GanacheBufferViewerStyle) SubtitleFont() appkit.NSFont {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subtitleFont"))
	return appkit.NSFontFromID(objc.ID(rv))
}
func (g GanacheBufferViewerStyle) TextPadding() int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("textPadding"))
	return rv
}
func (g GanacheBufferViewerStyle) TitleFont() appkit.NSFont {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("titleFont"))
	return appkit.NSFontFromID(objc.ID(rv))
}
