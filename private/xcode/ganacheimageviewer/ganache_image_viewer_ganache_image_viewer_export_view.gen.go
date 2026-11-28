// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerExportView] class.
var (
	_GanacheImageViewerGanacheImageViewerExportViewClass     GanacheImageViewerGanacheImageViewerExportViewClass
	_GanacheImageViewerGanacheImageViewerExportViewClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerExportViewClass() GanacheImageViewerGanacheImageViewerExportViewClass {
	_GanacheImageViewerGanacheImageViewerExportViewClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerExportViewClass = GanacheImageViewerGanacheImageViewerExportViewClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerExportView")}
	})
	return _GanacheImageViewerGanacheImageViewerExportViewClass
}

// GetGanacheImageViewerGanacheImageViewerExportViewClass returns the class object for GanacheImageViewer.GanacheImageViewerExportView.
func GetGanacheImageViewerGanacheImageViewerExportViewClass() GanacheImageViewerGanacheImageViewerExportViewClass {
	return getGanacheImageViewerGanacheImageViewerExportViewClass()
}

type GanacheImageViewerGanacheImageViewerExportViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerExportViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerExportViewClass) Alloc() GanacheImageViewerGanacheImageViewerExportView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerExportView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerGanacheImageViewerExportView.AlphaView]
//   - [GanacheImageViewerGanacheImageViewerExportView.SetAlphaView]
//   - [GanacheImageViewerGanacheImageViewerExportView.AwakeFromNib]
//   - [GanacheImageViewerGanacheImageViewerExportView.CompressionView]
//   - [GanacheImageViewerGanacheImageViewerExportView.SetCompressionView]
//   - [GanacheImageViewerGanacheImageViewerExportView.DepthView]
//   - [GanacheImageViewerGanacheImageViewerExportView.SetDepthView]
//   - [GanacheImageViewerGanacheImageViewerExportView.FormatView]
//   - [GanacheImageViewerGanacheImageViewerExportView.SetFormatView]
//   - [GanacheImageViewerGanacheImageViewerExportView.GridView]
//   - [GanacheImageViewerGanacheImageViewerExportView.SetGridView]
//   - [GanacheImageViewerGanacheImageViewerExportView.MaxQualityLabel]
//   - [GanacheImageViewerGanacheImageViewerExportView.SetMaxQualityLabel]
//   - [GanacheImageViewerGanacheImageViewerExportView.MinQualityLabel]
//   - [GanacheImageViewerGanacheImageViewerExportView.SetMinQualityLabel]
//   - [GanacheImageViewerGanacheImageViewerExportView.QualitySlider]
//   - [GanacheImageViewerGanacheImageViewerExportView.SetQualitySlider]
//   - [GanacheImageViewerGanacheImageViewerExportView.SizeLabel]
//   - [GanacheImageViewerGanacheImageViewerExportView.SetSizeLabel]
//   - [GanacheImageViewerGanacheImageViewerExportView.TonemapView]
//   - [GanacheImageViewerGanacheImageViewerExportView.SetTonemapView]
//   - [GanacheImageViewerGanacheImageViewerExportView.UpdateState]
type GanacheImageViewerGanacheImageViewerExportView struct {
	appkit.NSView
}

// GanacheImageViewerGanacheImageViewerExportViewFromID constructs a [GanacheImageViewerGanacheImageViewerExportView] from an objc.ID.
func GanacheImageViewerGanacheImageViewerExportViewFromID(id objc.ID) GanacheImageViewerGanacheImageViewerExportView {
	return GanacheImageViewerGanacheImageViewerExportView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageViewerExportView implements IGanacheImageViewerGanacheImageViewerExportView.
var _ IGanacheImageViewerGanacheImageViewerExportView = GanacheImageViewerGanacheImageViewerExportView{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerExportView] class.
//
// # Methods
//
//   - [IGanacheImageViewerGanacheImageViewerExportView.AlphaView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SetAlphaView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.AwakeFromNib]
//   - [IGanacheImageViewerGanacheImageViewerExportView.CompressionView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SetCompressionView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.DepthView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SetDepthView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.FormatView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SetFormatView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.GridView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SetGridView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.MaxQualityLabel]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SetMaxQualityLabel]
//   - [IGanacheImageViewerGanacheImageViewerExportView.MinQualityLabel]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SetMinQualityLabel]
//   - [IGanacheImageViewerGanacheImageViewerExportView.QualitySlider]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SetQualitySlider]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SizeLabel]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SetSizeLabel]
//   - [IGanacheImageViewerGanacheImageViewerExportView.TonemapView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.SetTonemapView]
//   - [IGanacheImageViewerGanacheImageViewerExportView.UpdateState]
type IGanacheImageViewerGanacheImageViewerExportView interface {
	appkit.INSView

	// Topic: Methods

	AlphaView() appkit.NSButton
	SetAlphaView(value appkit.NSButton)
	AwakeFromNib()
	CompressionView() appkit.NSPopUpButton
	SetCompressionView(value appkit.NSPopUpButton)
	DepthView() appkit.NSPopUpButton
	SetDepthView(value appkit.NSPopUpButton)
	FormatView() appkit.NSPopUpButton
	SetFormatView(value appkit.NSPopUpButton)
	GridView() appkit.NSGridView
	SetGridView(value appkit.NSGridView)
	MaxQualityLabel() appkit.NSTextField
	SetMaxQualityLabel(value appkit.NSTextField)
	MinQualityLabel() appkit.NSTextField
	SetMinQualityLabel(value appkit.NSTextField)
	QualitySlider() appkit.NSSlider
	SetQualitySlider(value appkit.NSSlider)
	SizeLabel() appkit.NSTextField
	SetSizeLabel(value appkit.NSTextField)
	TonemapView() appkit.NSButton
	SetTonemapView(value appkit.NSButton)
	UpdateState(state objectivec.IObject)
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerExportView) Init() GanacheImageViewerGanacheImageViewerExportView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerExportView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerExportView) Autorelease() GanacheImageViewerGanacheImageViewerExportView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerExportView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerExportView creates a new GanacheImageViewerGanacheImageViewerExportView instance.
func NewGanacheImageViewerGanacheImageViewerExportView() GanacheImageViewerGanacheImageViewerExportView {
	class := getGanacheImageViewerGanacheImageViewerExportViewClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerExportView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheImageViewerGanacheImageViewerExportViewWithCoder(coder objectivec.IObject) GanacheImageViewerGanacheImageViewerExportView {
	instance := getGanacheImageViewerGanacheImageViewerExportViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerGanacheImageViewerExportViewFromID(rv)
}

func NewGanacheImageViewerGanacheImageViewerExportViewWithFrame(frame corefoundation.CGRect) GanacheImageViewerGanacheImageViewerExportView {
	instance := getGanacheImageViewerGanacheImageViewerExportViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheImageViewerGanacheImageViewerExportViewFromID(rv)
}

func (g GanacheImageViewerGanacheImageViewerExportView) AwakeFromNib() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("awakeFromNib"))
}
func (g GanacheImageViewerGanacheImageViewerExportView) UpdateState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("updateState:"), state)
}

func (g GanacheImageViewerGanacheImageViewerExportView) AlphaView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerExportView) SetAlphaView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerExportView) CompressionView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("compressionView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerExportView) SetCompressionView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCompressionView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerExportView) DepthView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("depthView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerExportView) SetDepthView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDepthView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerExportView) FormatView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("formatView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerExportView) SetFormatView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFormatView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerExportView) GridView() appkit.NSGridView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("gridView"))
	return appkit.NSGridViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerExportView) SetGridView(value appkit.NSGridView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGridView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerExportView) MaxQualityLabel() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("maxQualityLabel"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerExportView) SetMaxQualityLabel(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxQualityLabel:"), value)
}
func (g GanacheImageViewerGanacheImageViewerExportView) MinQualityLabel() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("minQualityLabel"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerExportView) SetMinQualityLabel(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMinQualityLabel:"), value)
}
func (g GanacheImageViewerGanacheImageViewerExportView) QualitySlider() appkit.NSSlider {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("qualitySlider"))
	return appkit.NSSliderFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerExportView) SetQualitySlider(value appkit.NSSlider) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setQualitySlider:"), value)
}
func (g GanacheImageViewerGanacheImageViewerExportView) SizeLabel() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sizeLabel"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerExportView) SetSizeLabel(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSizeLabel:"), value)
}
func (g GanacheImageViewerGanacheImageViewerExportView) TonemapView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tonemapView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerExportView) SetTonemapView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTonemapView:"), value)
}
