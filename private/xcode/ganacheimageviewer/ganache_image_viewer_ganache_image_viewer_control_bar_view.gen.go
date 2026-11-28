// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerControlBarView] class.
var (
	_GanacheImageViewerGanacheImageViewerControlBarViewClass     GanacheImageViewerGanacheImageViewerControlBarViewClass
	_GanacheImageViewerGanacheImageViewerControlBarViewClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerControlBarViewClass() GanacheImageViewerGanacheImageViewerControlBarViewClass {
	_GanacheImageViewerGanacheImageViewerControlBarViewClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerControlBarViewClass = GanacheImageViewerGanacheImageViewerControlBarViewClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerControlBarView")}
	})
	return _GanacheImageViewerGanacheImageViewerControlBarViewClass
}

// GetGanacheImageViewerGanacheImageViewerControlBarViewClass returns the class object for GanacheImageViewer.GanacheImageViewerControlBarView.
func GetGanacheImageViewerGanacheImageViewerControlBarViewClass() GanacheImageViewerGanacheImageViewerControlBarViewClass {
	return getGanacheImageViewerGanacheImageViewerControlBarViewClass()
}

type GanacheImageViewerGanacheImageViewerControlBarViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerControlBarViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerControlBarViewClass) Alloc() GanacheImageViewerGanacheImageViewerControlBarView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerControlBarView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerGanacheImageViewerControlBarView.AddButton]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetAddButton]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.AddImageButtonClicked]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.AwakeFromNib]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.CaptureButton]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetCaptureButton]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.CaptureGPUFrame]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.ControlTextDidChange]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.DebugButton]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetDebugButton]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.DebugContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetDebugContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.DebugSelection]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.DebugSpinner]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetDebugSpinner]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.FaceContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetFaceContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.FacePopup]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetFacePopup]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.IndexContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetIndexContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.IndexStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetIndexStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.IndexTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetIndexTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.JumpToSelection]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.MipContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetMipContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.MipStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetMipStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.MipTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetMipTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.PreviewConstraint]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetPreviewConstraint]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.PreviewView]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetPreviewView]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SampleContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetSampleContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SampleStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetSampleStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SampleTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetSampleTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SliceContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetSliceContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SliceSlider]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetSliceSlider]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SliceStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetSliceStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.StepIndex]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.StepMip]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.StepSample]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.StepSlice]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.StepX]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.StepY]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.StepZ]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.TargetButton]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetTargetButton]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.UpdateSelection]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.UpdateSlice]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.XContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetXContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.XStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetXStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.XTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetXTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.YContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetYContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.YStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetYStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.YTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetYTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.ZContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetZContainer]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.ZStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetZStepper]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.ZTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetZTextField]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.ZoomToSender]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.ZoomView]
//   - [GanacheImageViewerGanacheImageViewerControlBarView.SetZoomView]
type GanacheImageViewerGanacheImageViewerControlBarView struct {
	appkit.NSView
}

// GanacheImageViewerGanacheImageViewerControlBarViewFromID constructs a [GanacheImageViewerGanacheImageViewerControlBarView] from an objc.ID.
func GanacheImageViewerGanacheImageViewerControlBarViewFromID(id objc.ID) GanacheImageViewerGanacheImageViewerControlBarView {
	return GanacheImageViewerGanacheImageViewerControlBarView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageViewerControlBarView implements IGanacheImageViewerGanacheImageViewerControlBarView.
var _ IGanacheImageViewerGanacheImageViewerControlBarView = GanacheImageViewerGanacheImageViewerControlBarView{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerControlBarView] class.
//
// # Methods
//
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.AddButton]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetAddButton]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.AddImageButtonClicked]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.AwakeFromNib]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.CaptureButton]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetCaptureButton]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.CaptureGPUFrame]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.ControlTextDidChange]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.DebugButton]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetDebugButton]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.DebugContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetDebugContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.DebugSelection]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.DebugSpinner]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetDebugSpinner]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.FaceContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetFaceContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.FacePopup]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetFacePopup]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.IndexContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetIndexContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.IndexStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetIndexStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.IndexTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetIndexTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.JumpToSelection]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.MipContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetMipContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.MipStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetMipStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.MipTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetMipTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.PreviewConstraint]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetPreviewConstraint]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.PreviewView]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetPreviewView]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SampleContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetSampleContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SampleStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetSampleStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SampleTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetSampleTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SliceContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetSliceContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SliceSlider]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetSliceSlider]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SliceStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetSliceStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.StepIndex]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.StepMip]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.StepSample]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.StepSlice]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.StepX]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.StepY]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.StepZ]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.TargetButton]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetTargetButton]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.UpdateSelection]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.UpdateSlice]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.XContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetXContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.XStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetXStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.XTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetXTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.YContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetYContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.YStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetYStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.YTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetYTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.ZContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetZContainer]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.ZStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetZStepper]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.ZTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetZTextField]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.ZoomToSender]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.ZoomView]
//   - [IGanacheImageViewerGanacheImageViewerControlBarView.SetZoomView]
type IGanacheImageViewerGanacheImageViewerControlBarView interface {
	appkit.INSView

	// Topic: Methods

	AddButton() appkit.NSButton
	SetAddButton(value appkit.NSButton)
	AddImageButtonClicked(clicked objectivec.IObject)
	AwakeFromNib()
	CaptureButton() appkit.NSButton
	SetCaptureButton(value appkit.NSButton)
	CaptureGPUFrame(gPUFrame objectivec.IObject)
	ControlTextDidChange(change objectivec.IObject)
	DebugButton() appkit.NSButton
	SetDebugButton(value appkit.NSButton)
	DebugContainer() appkit.NSView
	SetDebugContainer(value appkit.NSView)
	DebugSelection(selection objectivec.IObject)
	DebugSpinner() appkit.NSProgressIndicator
	SetDebugSpinner(value appkit.NSProgressIndicator)
	FaceContainer() appkit.NSView
	SetFaceContainer(value appkit.NSView)
	FacePopup() appkit.NSPopUpButton
	SetFacePopup(value appkit.NSPopUpButton)
	IndexContainer() appkit.NSView
	SetIndexContainer(value appkit.NSView)
	IndexStepper() appkit.NSStepper
	SetIndexStepper(value appkit.NSStepper)
	IndexTextField() appkit.NSTextField
	SetIndexTextField(value appkit.NSTextField)
	JumpToSelection(selection objectivec.IObject)
	MipContainer() appkit.NSView
	SetMipContainer(value appkit.NSView)
	MipStepper() appkit.NSStepper
	SetMipStepper(value appkit.NSStepper)
	MipTextField() appkit.NSTextField
	SetMipTextField(value appkit.NSTextField)
	PreviewConstraint() appkit.NSLayoutConstraint
	SetPreviewConstraint(value appkit.NSLayoutConstraint)
	PreviewView() appkit.NSView
	SetPreviewView(value appkit.NSView)
	SampleContainer() appkit.NSView
	SetSampleContainer(value appkit.NSView)
	SampleStepper() appkit.NSStepper
	SetSampleStepper(value appkit.NSStepper)
	SampleTextField() appkit.NSTextField
	SetSampleTextField(value appkit.NSTextField)
	SliceContainer() appkit.NSView
	SetSliceContainer(value appkit.NSView)
	SliceSlider() appkit.NSSlider
	SetSliceSlider(value appkit.NSSlider)
	SliceStepper() appkit.NSStepper
	SetSliceStepper(value appkit.NSStepper)
	StepIndex(index objectivec.IObject)
	StepMip(mip objectivec.IObject)
	StepSample(sample objectivec.IObject)
	StepSlice(slice objectivec.IObject)
	StepX(x objectivec.IObject)
	StepY(y objectivec.IObject)
	StepZ(z objectivec.IObject)
	TargetButton() appkit.NSButton
	SetTargetButton(value appkit.NSButton)
	UpdateSelection(selection objectivec.IObject)
	UpdateSlice(slice objectivec.IObject)
	XContainer() appkit.NSView
	SetXContainer(value appkit.NSView)
	XStepper() appkit.NSStepper
	SetXStepper(value appkit.NSStepper)
	XTextField() appkit.NSTextField
	SetXTextField(value appkit.NSTextField)
	YContainer() appkit.NSView
	SetYContainer(value appkit.NSView)
	YStepper() appkit.NSStepper
	SetYStepper(value appkit.NSStepper)
	YTextField() appkit.NSTextField
	SetYTextField(value appkit.NSTextField)
	ZContainer() appkit.NSView
	SetZContainer(value appkit.NSView)
	ZStepper() appkit.NSStepper
	SetZStepper(value appkit.NSStepper)
	ZTextField() appkit.NSTextField
	SetZTextField(value appkit.NSTextField)
	ZoomToSender(sender objectivec.IObject)
	ZoomView() appkit.NSPopUpButton
	SetZoomView(value appkit.NSPopUpButton)
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerControlBarView) Init() GanacheImageViewerGanacheImageViewerControlBarView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerControlBarView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerControlBarView) Autorelease() GanacheImageViewerGanacheImageViewerControlBarView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerControlBarView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerControlBarView creates a new GanacheImageViewerGanacheImageViewerControlBarView instance.
func NewGanacheImageViewerGanacheImageViewerControlBarView() GanacheImageViewerGanacheImageViewerControlBarView {
	class := getGanacheImageViewerGanacheImageViewerControlBarViewClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerControlBarView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheImageViewerGanacheImageViewerControlBarViewWithCoder(coder objectivec.IObject) GanacheImageViewerGanacheImageViewerControlBarView {
	instance := getGanacheImageViewerGanacheImageViewerControlBarViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerGanacheImageViewerControlBarViewFromID(rv)
}

func NewGanacheImageViewerGanacheImageViewerControlBarViewWithFrame(frame corefoundation.CGRect) GanacheImageViewerGanacheImageViewerControlBarView {
	instance := getGanacheImageViewerGanacheImageViewerControlBarViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheImageViewerGanacheImageViewerControlBarViewFromID(rv)
}

func (g GanacheImageViewerGanacheImageViewerControlBarView) AddImageButtonClicked(clicked objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addImageButtonClicked:"), clicked)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) AwakeFromNib() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("awakeFromNib"))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) CaptureGPUFrame(gPUFrame objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("captureGPUFrame:"), gPUFrame)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) ControlTextDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("controlTextDidChange:"), change)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) DebugSelection(selection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("debugSelection:"), selection)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) JumpToSelection(selection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("jumpToSelection:"), selection)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) StepIndex(index objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stepIndex:"), index)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) StepMip(mip objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stepMip:"), mip)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) StepSample(sample objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stepSample:"), sample)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) StepSlice(slice objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stepSlice:"), slice)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) StepX(x objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stepX:"), x)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) StepY(y objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stepY:"), y)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) StepZ(z objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("stepZ:"), z)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) UpdateSelection(selection objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("updateSelection:"), selection)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) UpdateSlice(slice objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("updateSlice:"), slice)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) ZoomToSender(sender objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("zoomToSender:"), sender)
}

func (g GanacheImageViewerGanacheImageViewerControlBarView) AddButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("addButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetAddButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAddButton:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) CaptureButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("captureButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetCaptureButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCaptureButton:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) DebugButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetDebugButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugButton:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) DebugContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetDebugContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugContainer:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) DebugSpinner() appkit.NSProgressIndicator {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugSpinner"))
	return appkit.NSProgressIndicatorFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetDebugSpinner(value appkit.NSProgressIndicator) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugSpinner:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) FaceContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("faceContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetFaceContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFaceContainer:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) FacePopup() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("facePopup"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetFacePopup(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFacePopup:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) IndexContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("indexContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetIndexContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndexContainer:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) IndexStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("indexStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetIndexStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndexStepper:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) IndexTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("indexTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetIndexTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndexTextField:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) MipContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mipContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetMipContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMipContainer:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) MipStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mipStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetMipStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMipStepper:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) MipTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mipTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetMipTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMipTextField:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) PreviewConstraint() appkit.NSLayoutConstraint {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("previewConstraint"))
	return appkit.NSLayoutConstraintFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetPreviewConstraint(value appkit.NSLayoutConstraint) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreviewConstraint:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) PreviewView() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("previewView"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetPreviewView(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreviewView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SampleContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sampleContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetSampleContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSampleContainer:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SampleStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sampleStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetSampleStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSampleStepper:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SampleTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sampleTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetSampleTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSampleTextField:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SliceContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sliceContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetSliceContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSliceContainer:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SliceSlider() appkit.NSSlider {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sliceSlider"))
	return appkit.NSSliderFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetSliceSlider(value appkit.NSSlider) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSliceSlider:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SliceStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sliceStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetSliceStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSliceStepper:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) TargetButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("targetButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetTargetButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTargetButton:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) XContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("xContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetXContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setXContainer:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) XStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("xStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetXStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setXStepper:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) XTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("xTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetXTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setXTextField:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) YContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("yContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetYContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setYContainer:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) YStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("yStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetYStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setYStepper:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) YTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("yTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetYTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setYTextField:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) ZContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("zContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetZContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setZContainer:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) ZStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("zStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetZStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setZStepper:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) ZTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("zTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetZTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setZTextField:"), value)
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) ZoomView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("zoomView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerControlBarView) SetZoomView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setZoomView:"), value)
}
