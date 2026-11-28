// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerTitleBarView] class.
var (
	_GanacheImageViewerGanacheImageViewerTitleBarViewClass     GanacheImageViewerGanacheImageViewerTitleBarViewClass
	_GanacheImageViewerGanacheImageViewerTitleBarViewClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerTitleBarViewClass() GanacheImageViewerGanacheImageViewerTitleBarViewClass {
	_GanacheImageViewerGanacheImageViewerTitleBarViewClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerTitleBarViewClass = GanacheImageViewerGanacheImageViewerTitleBarViewClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerTitleBarView")}
	})
	return _GanacheImageViewerGanacheImageViewerTitleBarViewClass
}

// GetGanacheImageViewerGanacheImageViewerTitleBarViewClass returns the class object for GanacheImageViewer.GanacheImageViewerTitleBarView.
func GetGanacheImageViewerGanacheImageViewerTitleBarViewClass() GanacheImageViewerGanacheImageViewerTitleBarViewClass {
	return getGanacheImageViewerGanacheImageViewerTitleBarViewClass()
}

type GanacheImageViewerGanacheImageViewerTitleBarViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerTitleBarViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerTitleBarViewClass) Alloc() GanacheImageViewerGanacheImageViewerTitleBarView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerTitleBarView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.ActionButton]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.SetActionButton]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.HistogramButton]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.SetHistogramButton]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.InfoButton]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.SetInfoButton]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.IssueButton]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.SetIssueButton]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.ShowHistogram]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.ShowInfo]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.ShowIssues]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.TitleView]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.SetTitleView]
//   - [GanacheImageViewerGanacheImageViewerTitleBarView.UpdateActionMenuWithNotification]
type GanacheImageViewerGanacheImageViewerTitleBarView struct {
	appkit.NSView
}

// GanacheImageViewerGanacheImageViewerTitleBarViewFromID constructs a [GanacheImageViewerGanacheImageViewerTitleBarView] from an objc.ID.
func GanacheImageViewerGanacheImageViewerTitleBarViewFromID(id objc.ID) GanacheImageViewerGanacheImageViewerTitleBarView {
	return GanacheImageViewerGanacheImageViewerTitleBarView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageViewerTitleBarView implements IGanacheImageViewerGanacheImageViewerTitleBarView.
var _ IGanacheImageViewerGanacheImageViewerTitleBarView = GanacheImageViewerGanacheImageViewerTitleBarView{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerTitleBarView] class.
//
// # Methods
//
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.ActionButton]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.SetActionButton]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.HistogramButton]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.SetHistogramButton]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.InfoButton]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.SetInfoButton]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.IssueButton]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.SetIssueButton]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.ShowHistogram]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.ShowInfo]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.ShowIssues]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.TitleView]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.SetTitleView]
//   - [IGanacheImageViewerGanacheImageViewerTitleBarView.UpdateActionMenuWithNotification]
type IGanacheImageViewerGanacheImageViewerTitleBarView interface {
	appkit.INSView

	// Topic: Methods

	ActionButton() appkit.NSPopUpButton
	SetActionButton(value appkit.NSPopUpButton)
	HistogramButton() appkit.NSButton
	SetHistogramButton(value appkit.NSButton)
	InfoButton() appkit.NSButton
	SetInfoButton(value appkit.NSButton)
	IssueButton() appkit.NSButton
	SetIssueButton(value appkit.NSButton)
	ShowHistogram(histogram objectivec.IObject)
	ShowInfo(info objectivec.IObject)
	ShowIssues(issues objectivec.IObject)
	TitleView() appkit.NSTextField
	SetTitleView(value appkit.NSTextField)
	UpdateActionMenuWithNotification(notification objectivec.IObject)
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerTitleBarView) Init() GanacheImageViewerGanacheImageViewerTitleBarView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerTitleBarView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerTitleBarView) Autorelease() GanacheImageViewerGanacheImageViewerTitleBarView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerTitleBarView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerTitleBarView creates a new GanacheImageViewerGanacheImageViewerTitleBarView instance.
func NewGanacheImageViewerGanacheImageViewerTitleBarView() GanacheImageViewerGanacheImageViewerTitleBarView {
	class := getGanacheImageViewerGanacheImageViewerTitleBarViewClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerTitleBarView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheImageViewerGanacheImageViewerTitleBarViewWithCoder(coder objectivec.IObject) GanacheImageViewerGanacheImageViewerTitleBarView {
	instance := getGanacheImageViewerGanacheImageViewerTitleBarViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerGanacheImageViewerTitleBarViewFromID(rv)
}

func NewGanacheImageViewerGanacheImageViewerTitleBarViewWithFrame(frame corefoundation.CGRect) GanacheImageViewerGanacheImageViewerTitleBarView {
	instance := getGanacheImageViewerGanacheImageViewerTitleBarViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheImageViewerGanacheImageViewerTitleBarViewFromID(rv)
}

func (g GanacheImageViewerGanacheImageViewerTitleBarView) ShowHistogram(histogram objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("showHistogram:"), histogram)
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) ShowInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("showInfo:"), info)
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) ShowIssues(issues objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("showIssues:"), issues)
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) UpdateActionMenuWithNotification(notification objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("updateActionMenuWithNotification:"), notification)
}

func (g GanacheImageViewerGanacheImageViewerTitleBarView) ActionButton() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("actionButton"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) SetActionButton(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setActionButton:"), value)
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) HistogramButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("histogramButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) SetHistogramButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHistogramButton:"), value)
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) InfoButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("infoButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) SetInfoButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInfoButton:"), value)
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) IssueButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("issueButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) SetIssueButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIssueButton:"), value)
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) TitleView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("titleView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerTitleBarView) SetTitleView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTitleView:"), value)
}
