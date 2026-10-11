// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerExportView] class.
var (
	_GanacheImageViewerExportViewClass     GanacheImageViewerExportViewClass
	_GanacheImageViewerExportViewClassOnce sync.Once
)

func getGanacheImageViewerExportViewClass() GanacheImageViewerExportViewClass {
	_GanacheImageViewerExportViewClassOnce.Do(func() {
		_GanacheImageViewerExportViewClass = GanacheImageViewerExportViewClass{class: objc.GetClass("_TtC18GanacheImageViewer28GanacheImageViewerExportView")}
	})
	return _GanacheImageViewerExportViewClass
}

// GetGanacheImageViewerExportViewClass returns the class object for _TtC18GanacheImageViewer28GanacheImageViewerExportView.
func GetGanacheImageViewerExportViewClass() GanacheImageViewerExportViewClass {
	return getGanacheImageViewerExportViewClass()
}

type GanacheImageViewerExportViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerExportViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerExportViewClass) Alloc() GanacheImageViewerExportView {
	rv := objc.SendIfResponds[GanacheImageViewerExportView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerExportView.AwakeFromNib]
//   - [GanacheImageViewerExportView.UpdateState]
//   - [GanacheImageViewerExportView.GridView]
//   - [GanacheImageViewerExportView.SetGridView]
//   - [GanacheImageViewerExportView.FormatView]
//   - [GanacheImageViewerExportView.SetFormatView]
//   - [GanacheImageViewerExportView.QualitySlider]
//   - [GanacheImageViewerExportView.SetQualitySlider]
//   - [GanacheImageViewerExportView.MinQualityLabel]
//   - [GanacheImageViewerExportView.SetMinQualityLabel]
//   - [GanacheImageViewerExportView.MaxQualityLabel]
//   - [GanacheImageViewerExportView.SetMaxQualityLabel]
//   - [GanacheImageViewerExportView.DepthView]
//   - [GanacheImageViewerExportView.SetDepthView]
//   - [GanacheImageViewerExportView.CompressionView]
//   - [GanacheImageViewerExportView.SetCompressionView]
//   - [GanacheImageViewerExportView.AlphaView]
//   - [GanacheImageViewerExportView.SetAlphaView]
//   - [GanacheImageViewerExportView.TonemapView]
//   - [GanacheImageViewerExportView.SetTonemapView]
//   - [GanacheImageViewerExportView.SizeLabel]
//   - [GanacheImageViewerExportView.SetSizeLabel]
type GanacheImageViewerExportView struct {
	appkit.NSView
}

// GanacheImageViewerExportViewFromID constructs a [GanacheImageViewerExportView] from an objc.ID.
func GanacheImageViewerExportViewFromID(id objc.ID) GanacheImageViewerExportView {
	return GanacheImageViewerExportView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheImageViewerExportView implements IGanacheImageViewerExportView.
var _ IGanacheImageViewerExportView = GanacheImageViewerExportView{}

// An interface definition for the [GanacheImageViewerExportView] class.
//
// # Methods
//
//   - [IGanacheImageViewerExportView.AwakeFromNib]
//   - [IGanacheImageViewerExportView.UpdateState]
//   - [IGanacheImageViewerExportView.GridView]
//   - [IGanacheImageViewerExportView.SetGridView]
//   - [IGanacheImageViewerExportView.FormatView]
//   - [IGanacheImageViewerExportView.SetFormatView]
//   - [IGanacheImageViewerExportView.QualitySlider]
//   - [IGanacheImageViewerExportView.SetQualitySlider]
//   - [IGanacheImageViewerExportView.MinQualityLabel]
//   - [IGanacheImageViewerExportView.SetMinQualityLabel]
//   - [IGanacheImageViewerExportView.MaxQualityLabel]
//   - [IGanacheImageViewerExportView.SetMaxQualityLabel]
//   - [IGanacheImageViewerExportView.DepthView]
//   - [IGanacheImageViewerExportView.SetDepthView]
//   - [IGanacheImageViewerExportView.CompressionView]
//   - [IGanacheImageViewerExportView.SetCompressionView]
//   - [IGanacheImageViewerExportView.AlphaView]
//   - [IGanacheImageViewerExportView.SetAlphaView]
//   - [IGanacheImageViewerExportView.TonemapView]
//   - [IGanacheImageViewerExportView.SetTonemapView]
//   - [IGanacheImageViewerExportView.SizeLabel]
//   - [IGanacheImageViewerExportView.SetSizeLabel]
type IGanacheImageViewerExportView interface {
	appkit.INSView

	// Topic: Methods

	AwakeFromNib()
	UpdateState(state objectivec.IObject)
	GridView() appkit.NSGridView
	SetGridView(value appkit.NSGridView)
	FormatView() appkit.NSPopUpButton
	SetFormatView(value appkit.NSPopUpButton)
	QualitySlider() appkit.NSSlider
	SetQualitySlider(value appkit.NSSlider)
	MinQualityLabel() appkit.NSTextField
	SetMinQualityLabel(value appkit.NSTextField)
	MaxQualityLabel() appkit.NSTextField
	SetMaxQualityLabel(value appkit.NSTextField)
	DepthView() appkit.NSPopUpButton
	SetDepthView(value appkit.NSPopUpButton)
	CompressionView() appkit.NSPopUpButton
	SetCompressionView(value appkit.NSPopUpButton)
	AlphaView() appkit.NSButton
	SetAlphaView(value appkit.NSButton)
	TonemapView() appkit.NSButton
	SetTonemapView(value appkit.NSButton)
	SizeLabel() appkit.NSTextField
	SetSizeLabel(value appkit.NSTextField)
}

// Init initializes the instance.
func (g GanacheImageViewerExportView) Init() GanacheImageViewerExportView {
	rv := objc.SendIfResponds[GanacheImageViewerExportView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerExportView) Autorelease() GanacheImageViewerExportView {
	rv := objc.SendIfResponds[GanacheImageViewerExportView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerExportView creates a new GanacheImageViewerExportView instance.
func NewGanacheImageViewerExportView() GanacheImageViewerExportView {
	class := getGanacheImageViewerExportViewClass()
	rv := objc.SendIfResponds[GanacheImageViewerExportView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC18GanacheImageViewer28GanacheImageViewerExportViewWithCoder(coder objectivec.IObject) GanacheImageViewerExportView {
	instance := getGanacheImageViewerExportViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerExportViewFromID(rv)
}

func NewTtC18GanacheImageViewer28GanacheImageViewerExportViewWithFrame(frame unsafe.Pointer) GanacheImageViewerExportView {
	instance := getGanacheImageViewerExportViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheImageViewerExportViewFromID(rv)
}

func (g GanacheImageViewerExportView) AwakeFromNib() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("awakeFromNib"))
}
func (g GanacheImageViewerExportView) UpdateState(state objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("updateState:"), state)
}

func (g GanacheImageViewerExportView) GridView() appkit.NSGridView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("gridView"))
	return appkit.NSGridViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportView) SetGridView(value appkit.NSGridView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGridView:"), value)
}
func (g GanacheImageViewerExportView) FormatView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("formatView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportView) SetFormatView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFormatView:"), value)
}
func (g GanacheImageViewerExportView) QualitySlider() appkit.NSSlider {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("qualitySlider"))
	return appkit.NSSliderFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportView) SetQualitySlider(value appkit.NSSlider) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setQualitySlider:"), value)
}
func (g GanacheImageViewerExportView) MinQualityLabel() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("minQualityLabel"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportView) SetMinQualityLabel(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMinQualityLabel:"), value)
}
func (g GanacheImageViewerExportView) MaxQualityLabel() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("maxQualityLabel"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportView) SetMaxQualityLabel(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxQualityLabel:"), value)
}
func (g GanacheImageViewerExportView) DepthView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("depthView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportView) SetDepthView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthView:"), value)
}
func (g GanacheImageViewerExportView) CompressionView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("compressionView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportView) SetCompressionView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompressionView:"), value)
}
func (g GanacheImageViewerExportView) AlphaView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportView) SetAlphaView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaView:"), value)
}
func (g GanacheImageViewerExportView) TonemapView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tonemapView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportView) SetTonemapView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTonemapView:"), value)
}
func (g GanacheImageViewerExportView) SizeLabel() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sizeLabel"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportView) SetSizeLabel(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSizeLabel:"), value)
}
