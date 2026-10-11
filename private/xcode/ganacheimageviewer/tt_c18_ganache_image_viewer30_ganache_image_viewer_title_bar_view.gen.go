// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerTitleBarView] class.
var (
	_GanacheImageViewerTitleBarViewClass     GanacheImageViewerTitleBarViewClass
	_GanacheImageViewerTitleBarViewClassOnce sync.Once
)

func getGanacheImageViewerTitleBarViewClass() GanacheImageViewerTitleBarViewClass {
	_GanacheImageViewerTitleBarViewClassOnce.Do(func() {
		_GanacheImageViewerTitleBarViewClass = GanacheImageViewerTitleBarViewClass{class: objc.GetClass("_TtC18GanacheImageViewer30GanacheImageViewerTitleBarView")}
	})
	return _GanacheImageViewerTitleBarViewClass
}

// GetGanacheImageViewerTitleBarViewClass returns the class object for _TtC18GanacheImageViewer30GanacheImageViewerTitleBarView.
func GetGanacheImageViewerTitleBarViewClass() GanacheImageViewerTitleBarViewClass {
	return getGanacheImageViewerTitleBarViewClass()
}

type GanacheImageViewerTitleBarViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerTitleBarViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerTitleBarViewClass) Alloc() GanacheImageViewerTitleBarView {
	rv := objc.SendIfResponds[GanacheImageViewerTitleBarView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerTitleBarView.Dealloc]
//   - [GanacheImageViewerTitleBarView.UpdateActionMenuWithNotification]
//   - [GanacheImageViewerTitleBarView.ShowIssues]
//   - [GanacheImageViewerTitleBarView.ShowInfo]
//   - [GanacheImageViewerTitleBarView.ShowHistogram]
//   - [GanacheImageViewerTitleBarView.InfoButton]
//   - [GanacheImageViewerTitleBarView.SetInfoButton]
//   - [GanacheImageViewerTitleBarView.HistogramButton]
//   - [GanacheImageViewerTitleBarView.SetHistogramButton]
//   - [GanacheImageViewerTitleBarView.IssueButton]
//   - [GanacheImageViewerTitleBarView.SetIssueButton]
//   - [GanacheImageViewerTitleBarView.TitleView]
//   - [GanacheImageViewerTitleBarView.SetTitleView]
//   - [GanacheImageViewerTitleBarView.ActionButton]
//   - [GanacheImageViewerTitleBarView.SetActionButton]
type GanacheImageViewerTitleBarView struct {
	appkit.NSView
}

// GanacheImageViewerTitleBarViewFromID constructs a [GanacheImageViewerTitleBarView] from an objc.ID.
func GanacheImageViewerTitleBarViewFromID(id objc.ID) GanacheImageViewerTitleBarView {
	return GanacheImageViewerTitleBarView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheImageViewerTitleBarView implements IGanacheImageViewerTitleBarView.
var _ IGanacheImageViewerTitleBarView = GanacheImageViewerTitleBarView{}

// An interface definition for the [GanacheImageViewerTitleBarView] class.
//
// # Methods
//
//   - [IGanacheImageViewerTitleBarView.Dealloc]
//   - [IGanacheImageViewerTitleBarView.UpdateActionMenuWithNotification]
//   - [IGanacheImageViewerTitleBarView.ShowIssues]
//   - [IGanacheImageViewerTitleBarView.ShowInfo]
//   - [IGanacheImageViewerTitleBarView.ShowHistogram]
//   - [IGanacheImageViewerTitleBarView.InfoButton]
//   - [IGanacheImageViewerTitleBarView.SetInfoButton]
//   - [IGanacheImageViewerTitleBarView.HistogramButton]
//   - [IGanacheImageViewerTitleBarView.SetHistogramButton]
//   - [IGanacheImageViewerTitleBarView.IssueButton]
//   - [IGanacheImageViewerTitleBarView.SetIssueButton]
//   - [IGanacheImageViewerTitleBarView.TitleView]
//   - [IGanacheImageViewerTitleBarView.SetTitleView]
//   - [IGanacheImageViewerTitleBarView.ActionButton]
//   - [IGanacheImageViewerTitleBarView.SetActionButton]
type IGanacheImageViewerTitleBarView interface {
	appkit.INSView

	// Topic: Methods

	Dealloc()
	UpdateActionMenuWithNotification(notification objectivec.IObject)
	ShowIssues(issues objectivec.IObject)
	ShowInfo(info objectivec.IObject)
	ShowHistogram(histogram objectivec.IObject)
	InfoButton() appkit.NSButton
	SetInfoButton(value appkit.NSButton)
	HistogramButton() appkit.NSButton
	SetHistogramButton(value appkit.NSButton)
	IssueButton() appkit.NSButton
	SetIssueButton(value appkit.NSButton)
	TitleView() appkit.NSTextField
	SetTitleView(value appkit.NSTextField)
	ActionButton() appkit.NSPopUpButton
	SetActionButton(value appkit.NSPopUpButton)
}

// Init initializes the instance.
func (g GanacheImageViewerTitleBarView) Init() GanacheImageViewerTitleBarView {
	rv := objc.SendIfResponds[GanacheImageViewerTitleBarView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerTitleBarView) Autorelease() GanacheImageViewerTitleBarView {
	rv := objc.SendIfResponds[GanacheImageViewerTitleBarView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerTitleBarView creates a new GanacheImageViewerTitleBarView instance.
func NewGanacheImageViewerTitleBarView() GanacheImageViewerTitleBarView {
	class := getGanacheImageViewerTitleBarViewClass()
	rv := objc.SendIfResponds[GanacheImageViewerTitleBarView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC18GanacheImageViewer30GanacheImageViewerTitleBarViewWithCoder(coder objectivec.IObject) GanacheImageViewerTitleBarView {
	instance := getGanacheImageViewerTitleBarViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerTitleBarViewFromID(rv)
}

func NewTtC18GanacheImageViewer30GanacheImageViewerTitleBarViewWithFrame(frame unsafe.Pointer) GanacheImageViewerTitleBarView {
	instance := getGanacheImageViewerTitleBarViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheImageViewerTitleBarViewFromID(rv)
}

func (g GanacheImageViewerTitleBarView) Dealloc() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dealloc"))
}
func (g GanacheImageViewerTitleBarView) UpdateActionMenuWithNotification(notification objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("updateActionMenuWithNotification:"), notification)
}
func (g GanacheImageViewerTitleBarView) ShowIssues(issues objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("showIssues:"), issues)
}
func (g GanacheImageViewerTitleBarView) ShowInfo(info objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("showInfo:"), info)
}
func (g GanacheImageViewerTitleBarView) ShowHistogram(histogram objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("showHistogram:"), histogram)
}

func (g GanacheImageViewerTitleBarView) InfoButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("infoButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerTitleBarView) SetInfoButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInfoButton:"), value)
}
func (g GanacheImageViewerTitleBarView) HistogramButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("histogramButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerTitleBarView) SetHistogramButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHistogramButton:"), value)
}
func (g GanacheImageViewerTitleBarView) IssueButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("issueButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerTitleBarView) SetIssueButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIssueButton:"), value)
}
func (g GanacheImageViewerTitleBarView) TitleView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("titleView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerTitleBarView) SetTitleView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTitleView:"), value)
}
func (g GanacheImageViewerTitleBarView) ActionButton() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("actionButton"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerTitleBarView) SetActionButton(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setActionButton:"), value)
}
