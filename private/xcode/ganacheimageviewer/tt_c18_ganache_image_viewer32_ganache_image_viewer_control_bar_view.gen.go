// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerControlBarView] class.
var (
	_GanacheImageViewerControlBarViewClass     GanacheImageViewerControlBarViewClass
	_GanacheImageViewerControlBarViewClassOnce sync.Once
)

func getGanacheImageViewerControlBarViewClass() GanacheImageViewerControlBarViewClass {
	_GanacheImageViewerControlBarViewClassOnce.Do(func() {
		_GanacheImageViewerControlBarViewClass = GanacheImageViewerControlBarViewClass{class: objc.GetClass("_TtC18GanacheImageViewer32GanacheImageViewerControlBarView")}
	})
	return _GanacheImageViewerControlBarViewClass
}

// GetGanacheImageViewerControlBarViewClass returns the class object for _TtC18GanacheImageViewer32GanacheImageViewerControlBarView.
func GetGanacheImageViewerControlBarViewClass() GanacheImageViewerControlBarViewClass {
	return getGanacheImageViewerControlBarViewClass()
}

type GanacheImageViewerControlBarViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerControlBarViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerControlBarViewClass) Alloc() GanacheImageViewerControlBarView {
	rv := objc.SendIfResponds[GanacheImageViewerControlBarView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerControlBarView.AwakeFromNib]
//   - [GanacheImageViewerControlBarView.ZoomToSender]
//   - [GanacheImageViewerControlBarView.CaptureGPUFrame]
//   - [GanacheImageViewerControlBarView.JumpToSelection]
//   - [GanacheImageViewerControlBarView.DebugSelection]
//   - [GanacheImageViewerControlBarView.ControlTextDidChange]
//   - [GanacheImageViewerControlBarView.UpdateSlice]
//   - [GanacheImageViewerControlBarView.UpdateSelection]
//   - [GanacheImageViewerControlBarView.StepSlice]
//   - [GanacheImageViewerControlBarView.StepIndex]
//   - [GanacheImageViewerControlBarView.StepMip]
//   - [GanacheImageViewerControlBarView.StepX]
//   - [GanacheImageViewerControlBarView.StepY]
//   - [GanacheImageViewerControlBarView.StepZ]
//   - [GanacheImageViewerControlBarView.StepSample]
//   - [GanacheImageViewerControlBarView.AddImageButtonClicked]
//   - [GanacheImageViewerControlBarView.PreviewView]
//   - [GanacheImageViewerControlBarView.SetPreviewView]
//   - [GanacheImageViewerControlBarView.PreviewConstraint]
//   - [GanacheImageViewerControlBarView.SetPreviewConstraint]
//   - [GanacheImageViewerControlBarView.CaptureButton]
//   - [GanacheImageViewerControlBarView.SetCaptureButton]
//   - [GanacheImageViewerControlBarView.IndexContainer]
//   - [GanacheImageViewerControlBarView.SetIndexContainer]
//   - [GanacheImageViewerControlBarView.IndexTextField]
//   - [GanacheImageViewerControlBarView.SetIndexTextField]
//   - [GanacheImageViewerControlBarView.IndexStepper]
//   - [GanacheImageViewerControlBarView.SetIndexStepper]
//   - [GanacheImageViewerControlBarView.MipContainer]
//   - [GanacheImageViewerControlBarView.SetMipContainer]
//   - [GanacheImageViewerControlBarView.MipTextField]
//   - [GanacheImageViewerControlBarView.SetMipTextField]
//   - [GanacheImageViewerControlBarView.MipStepper]
//   - [GanacheImageViewerControlBarView.SetMipStepper]
//   - [GanacheImageViewerControlBarView.FaceContainer]
//   - [GanacheImageViewerControlBarView.SetFaceContainer]
//   - [GanacheImageViewerControlBarView.FacePopup]
//   - [GanacheImageViewerControlBarView.SetFacePopup]
//   - [GanacheImageViewerControlBarView.XContainer]
//   - [GanacheImageViewerControlBarView.SetXContainer]
//   - [GanacheImageViewerControlBarView.XTextField]
//   - [GanacheImageViewerControlBarView.SetXTextField]
//   - [GanacheImageViewerControlBarView.XStepper]
//   - [GanacheImageViewerControlBarView.SetXStepper]
//   - [GanacheImageViewerControlBarView.YContainer]
//   - [GanacheImageViewerControlBarView.SetYContainer]
//   - [GanacheImageViewerControlBarView.YTextField]
//   - [GanacheImageViewerControlBarView.SetYTextField]
//   - [GanacheImageViewerControlBarView.YStepper]
//   - [GanacheImageViewerControlBarView.SetYStepper]
//   - [GanacheImageViewerControlBarView.ZContainer]
//   - [GanacheImageViewerControlBarView.SetZContainer]
//   - [GanacheImageViewerControlBarView.ZTextField]
//   - [GanacheImageViewerControlBarView.SetZTextField]
//   - [GanacheImageViewerControlBarView.ZStepper]
//   - [GanacheImageViewerControlBarView.SetZStepper]
//   - [GanacheImageViewerControlBarView.SampleContainer]
//   - [GanacheImageViewerControlBarView.SetSampleContainer]
//   - [GanacheImageViewerControlBarView.SampleTextField]
//   - [GanacheImageViewerControlBarView.SetSampleTextField]
//   - [GanacheImageViewerControlBarView.SampleStepper]
//   - [GanacheImageViewerControlBarView.SetSampleStepper]
//   - [GanacheImageViewerControlBarView.ZoomView]
//   - [GanacheImageViewerControlBarView.SetZoomView]
//   - [GanacheImageViewerControlBarView.SliceContainer]
//   - [GanacheImageViewerControlBarView.SetSliceContainer]
//   - [GanacheImageViewerControlBarView.SliceSlider]
//   - [GanacheImageViewerControlBarView.SetSliceSlider]
//   - [GanacheImageViewerControlBarView.SliceStepper]
//   - [GanacheImageViewerControlBarView.SetSliceStepper]
//   - [GanacheImageViewerControlBarView.TargetButton]
//   - [GanacheImageViewerControlBarView.SetTargetButton]
//   - [GanacheImageViewerControlBarView.DebugContainer]
//   - [GanacheImageViewerControlBarView.SetDebugContainer]
//   - [GanacheImageViewerControlBarView.DebugSpinner]
//   - [GanacheImageViewerControlBarView.SetDebugSpinner]
//   - [GanacheImageViewerControlBarView.DebugButton]
//   - [GanacheImageViewerControlBarView.SetDebugButton]
//   - [GanacheImageViewerControlBarView.AddButton]
//   - [GanacheImageViewerControlBarView.SetAddButton]
type GanacheImageViewerControlBarView struct {
	appkit.NSView
}

// GanacheImageViewerControlBarViewFromID constructs a [GanacheImageViewerControlBarView] from an objc.ID.
func GanacheImageViewerControlBarViewFromID(id objc.ID) GanacheImageViewerControlBarView {
	return GanacheImageViewerControlBarView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheImageViewerControlBarView implements IGanacheImageViewerControlBarView.
var _ IGanacheImageViewerControlBarView = GanacheImageViewerControlBarView{}

// An interface definition for the [GanacheImageViewerControlBarView] class.
//
// # Methods
//
//   - [IGanacheImageViewerControlBarView.AwakeFromNib]
//   - [IGanacheImageViewerControlBarView.ZoomToSender]
//   - [IGanacheImageViewerControlBarView.CaptureGPUFrame]
//   - [IGanacheImageViewerControlBarView.JumpToSelection]
//   - [IGanacheImageViewerControlBarView.DebugSelection]
//   - [IGanacheImageViewerControlBarView.ControlTextDidChange]
//   - [IGanacheImageViewerControlBarView.UpdateSlice]
//   - [IGanacheImageViewerControlBarView.UpdateSelection]
//   - [IGanacheImageViewerControlBarView.StepSlice]
//   - [IGanacheImageViewerControlBarView.StepIndex]
//   - [IGanacheImageViewerControlBarView.StepMip]
//   - [IGanacheImageViewerControlBarView.StepX]
//   - [IGanacheImageViewerControlBarView.StepY]
//   - [IGanacheImageViewerControlBarView.StepZ]
//   - [IGanacheImageViewerControlBarView.StepSample]
//   - [IGanacheImageViewerControlBarView.AddImageButtonClicked]
//   - [IGanacheImageViewerControlBarView.PreviewView]
//   - [IGanacheImageViewerControlBarView.SetPreviewView]
//   - [IGanacheImageViewerControlBarView.PreviewConstraint]
//   - [IGanacheImageViewerControlBarView.SetPreviewConstraint]
//   - [IGanacheImageViewerControlBarView.CaptureButton]
//   - [IGanacheImageViewerControlBarView.SetCaptureButton]
//   - [IGanacheImageViewerControlBarView.IndexContainer]
//   - [IGanacheImageViewerControlBarView.SetIndexContainer]
//   - [IGanacheImageViewerControlBarView.IndexTextField]
//   - [IGanacheImageViewerControlBarView.SetIndexTextField]
//   - [IGanacheImageViewerControlBarView.IndexStepper]
//   - [IGanacheImageViewerControlBarView.SetIndexStepper]
//   - [IGanacheImageViewerControlBarView.MipContainer]
//   - [IGanacheImageViewerControlBarView.SetMipContainer]
//   - [IGanacheImageViewerControlBarView.MipTextField]
//   - [IGanacheImageViewerControlBarView.SetMipTextField]
//   - [IGanacheImageViewerControlBarView.MipStepper]
//   - [IGanacheImageViewerControlBarView.SetMipStepper]
//   - [IGanacheImageViewerControlBarView.FaceContainer]
//   - [IGanacheImageViewerControlBarView.SetFaceContainer]
//   - [IGanacheImageViewerControlBarView.FacePopup]
//   - [IGanacheImageViewerControlBarView.SetFacePopup]
//   - [IGanacheImageViewerControlBarView.XContainer]
//   - [IGanacheImageViewerControlBarView.SetXContainer]
//   - [IGanacheImageViewerControlBarView.XTextField]
//   - [IGanacheImageViewerControlBarView.SetXTextField]
//   - [IGanacheImageViewerControlBarView.XStepper]
//   - [IGanacheImageViewerControlBarView.SetXStepper]
//   - [IGanacheImageViewerControlBarView.YContainer]
//   - [IGanacheImageViewerControlBarView.SetYContainer]
//   - [IGanacheImageViewerControlBarView.YTextField]
//   - [IGanacheImageViewerControlBarView.SetYTextField]
//   - [IGanacheImageViewerControlBarView.YStepper]
//   - [IGanacheImageViewerControlBarView.SetYStepper]
//   - [IGanacheImageViewerControlBarView.ZContainer]
//   - [IGanacheImageViewerControlBarView.SetZContainer]
//   - [IGanacheImageViewerControlBarView.ZTextField]
//   - [IGanacheImageViewerControlBarView.SetZTextField]
//   - [IGanacheImageViewerControlBarView.ZStepper]
//   - [IGanacheImageViewerControlBarView.SetZStepper]
//   - [IGanacheImageViewerControlBarView.SampleContainer]
//   - [IGanacheImageViewerControlBarView.SetSampleContainer]
//   - [IGanacheImageViewerControlBarView.SampleTextField]
//   - [IGanacheImageViewerControlBarView.SetSampleTextField]
//   - [IGanacheImageViewerControlBarView.SampleStepper]
//   - [IGanacheImageViewerControlBarView.SetSampleStepper]
//   - [IGanacheImageViewerControlBarView.ZoomView]
//   - [IGanacheImageViewerControlBarView.SetZoomView]
//   - [IGanacheImageViewerControlBarView.SliceContainer]
//   - [IGanacheImageViewerControlBarView.SetSliceContainer]
//   - [IGanacheImageViewerControlBarView.SliceSlider]
//   - [IGanacheImageViewerControlBarView.SetSliceSlider]
//   - [IGanacheImageViewerControlBarView.SliceStepper]
//   - [IGanacheImageViewerControlBarView.SetSliceStepper]
//   - [IGanacheImageViewerControlBarView.TargetButton]
//   - [IGanacheImageViewerControlBarView.SetTargetButton]
//   - [IGanacheImageViewerControlBarView.DebugContainer]
//   - [IGanacheImageViewerControlBarView.SetDebugContainer]
//   - [IGanacheImageViewerControlBarView.DebugSpinner]
//   - [IGanacheImageViewerControlBarView.SetDebugSpinner]
//   - [IGanacheImageViewerControlBarView.DebugButton]
//   - [IGanacheImageViewerControlBarView.SetDebugButton]
//   - [IGanacheImageViewerControlBarView.AddButton]
//   - [IGanacheImageViewerControlBarView.SetAddButton]
type IGanacheImageViewerControlBarView interface {
	appkit.INSView

	// Topic: Methods

	AwakeFromNib()
	ZoomToSender(sender objectivec.IObject)
	CaptureGPUFrame(gpuframe objectivec.IObject)
	JumpToSelection(selection objectivec.IObject)
	DebugSelection(selection objectivec.IObject)
	ControlTextDidChange(change objectivec.IObject)
	UpdateSlice(slice objectivec.IObject)
	UpdateSelection(selection objectivec.IObject)
	StepSlice(slice objectivec.IObject)
	StepIndex(index objectivec.IObject)
	StepMip(mip objectivec.IObject)
	StepX(x objectivec.IObject)
	StepY(y objectivec.IObject)
	StepZ(z objectivec.IObject)
	StepSample(sample objectivec.IObject)
	AddImageButtonClicked(clicked objectivec.IObject)
	PreviewView() appkit.NSView
	SetPreviewView(value appkit.NSView)
	PreviewConstraint() appkit.NSLayoutConstraint
	SetPreviewConstraint(value appkit.NSLayoutConstraint)
	CaptureButton() appkit.NSButton
	SetCaptureButton(value appkit.NSButton)
	IndexContainer() appkit.NSView
	SetIndexContainer(value appkit.NSView)
	IndexTextField() appkit.NSTextField
	SetIndexTextField(value appkit.NSTextField)
	IndexStepper() appkit.NSStepper
	SetIndexStepper(value appkit.NSStepper)
	MipContainer() appkit.NSView
	SetMipContainer(value appkit.NSView)
	MipTextField() appkit.NSTextField
	SetMipTextField(value appkit.NSTextField)
	MipStepper() appkit.NSStepper
	SetMipStepper(value appkit.NSStepper)
	FaceContainer() appkit.NSView
	SetFaceContainer(value appkit.NSView)
	FacePopup() appkit.NSPopUpButton
	SetFacePopup(value appkit.NSPopUpButton)
	XContainer() appkit.NSView
	SetXContainer(value appkit.NSView)
	XTextField() appkit.NSTextField
	SetXTextField(value appkit.NSTextField)
	XStepper() appkit.NSStepper
	SetXStepper(value appkit.NSStepper)
	YContainer() appkit.NSView
	SetYContainer(value appkit.NSView)
	YTextField() appkit.NSTextField
	SetYTextField(value appkit.NSTextField)
	YStepper() appkit.NSStepper
	SetYStepper(value appkit.NSStepper)
	ZContainer() appkit.NSView
	SetZContainer(value appkit.NSView)
	ZTextField() appkit.NSTextField
	SetZTextField(value appkit.NSTextField)
	ZStepper() appkit.NSStepper
	SetZStepper(value appkit.NSStepper)
	SampleContainer() appkit.NSView
	SetSampleContainer(value appkit.NSView)
	SampleTextField() appkit.NSTextField
	SetSampleTextField(value appkit.NSTextField)
	SampleStepper() appkit.NSStepper
	SetSampleStepper(value appkit.NSStepper)
	ZoomView() appkit.NSPopUpButton
	SetZoomView(value appkit.NSPopUpButton)
	SliceContainer() appkit.NSView
	SetSliceContainer(value appkit.NSView)
	SliceSlider() appkit.NSSlider
	SetSliceSlider(value appkit.NSSlider)
	SliceStepper() appkit.NSStepper
	SetSliceStepper(value appkit.NSStepper)
	TargetButton() appkit.NSButton
	SetTargetButton(value appkit.NSButton)
	DebugContainer() appkit.NSView
	SetDebugContainer(value appkit.NSView)
	DebugSpinner() appkit.NSProgressIndicator
	SetDebugSpinner(value appkit.NSProgressIndicator)
	DebugButton() appkit.NSButton
	SetDebugButton(value appkit.NSButton)
	AddButton() appkit.NSButton
	SetAddButton(value appkit.NSButton)
}

// Init initializes the instance.
func (g GanacheImageViewerControlBarView) Init() GanacheImageViewerControlBarView {
	rv := objc.SendIfResponds[GanacheImageViewerControlBarView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerControlBarView) Autorelease() GanacheImageViewerControlBarView {
	rv := objc.SendIfResponds[GanacheImageViewerControlBarView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerControlBarView creates a new GanacheImageViewerControlBarView instance.
func NewGanacheImageViewerControlBarView() GanacheImageViewerControlBarView {
	class := getGanacheImageViewerControlBarViewClass()
	rv := objc.SendIfResponds[GanacheImageViewerControlBarView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC18GanacheImageViewer32GanacheImageViewerControlBarViewWithCoder(coder objectivec.IObject) GanacheImageViewerControlBarView {
	instance := getGanacheImageViewerControlBarViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerControlBarViewFromID(rv)
}

func NewTtC18GanacheImageViewer32GanacheImageViewerControlBarViewWithFrame(frame unsafe.Pointer) GanacheImageViewerControlBarView {
	instance := getGanacheImageViewerControlBarViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheImageViewerControlBarViewFromID(rv)
}

func (g GanacheImageViewerControlBarView) AwakeFromNib() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("awakeFromNib"))
}
func (g GanacheImageViewerControlBarView) ZoomToSender(sender objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("zoomToSender:"), sender)
}
func (g GanacheImageViewerControlBarView) CaptureGPUFrame(gpuframe objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("captureGPUFrame:"), gpuframe)
}
func (g GanacheImageViewerControlBarView) JumpToSelection(selection objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("jumpToSelection:"), selection)
}
func (g GanacheImageViewerControlBarView) DebugSelection(selection objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugSelection:"), selection)
}
func (g GanacheImageViewerControlBarView) ControlTextDidChange(change objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("controlTextDidChange:"), change)
}
func (g GanacheImageViewerControlBarView) UpdateSlice(slice objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("updateSlice:"), slice)
}
func (g GanacheImageViewerControlBarView) UpdateSelection(selection objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("updateSelection:"), selection)
}
func (g GanacheImageViewerControlBarView) StepSlice(slice objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stepSlice:"), slice)
}
func (g GanacheImageViewerControlBarView) StepIndex(index objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stepIndex:"), index)
}
func (g GanacheImageViewerControlBarView) StepMip(mip objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stepMip:"), mip)
}
func (g GanacheImageViewerControlBarView) StepX(x objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stepX:"), x)
}
func (g GanacheImageViewerControlBarView) StepY(y objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stepY:"), y)
}
func (g GanacheImageViewerControlBarView) StepZ(z objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stepZ:"), z)
}
func (g GanacheImageViewerControlBarView) StepSample(sample objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stepSample:"), sample)
}
func (g GanacheImageViewerControlBarView) AddImageButtonClicked(clicked objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("addImageButtonClicked:"), clicked)
}

func (g GanacheImageViewerControlBarView) PreviewView() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("previewView"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetPreviewView(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreviewView:"), value)
}
func (g GanacheImageViewerControlBarView) PreviewConstraint() appkit.NSLayoutConstraint {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("previewConstraint"))
	return appkit.NSLayoutConstraintFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetPreviewConstraint(value appkit.NSLayoutConstraint) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPreviewConstraint:"), value)
}
func (g GanacheImageViewerControlBarView) CaptureButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("captureButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetCaptureButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCaptureButton:"), value)
}
func (g GanacheImageViewerControlBarView) IndexContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("indexContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetIndexContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndexContainer:"), value)
}
func (g GanacheImageViewerControlBarView) IndexTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("indexTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetIndexTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndexTextField:"), value)
}
func (g GanacheImageViewerControlBarView) IndexStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("indexStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetIndexStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIndexStepper:"), value)
}
func (g GanacheImageViewerControlBarView) MipContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mipContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetMipContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMipContainer:"), value)
}
func (g GanacheImageViewerControlBarView) MipTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mipTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetMipTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMipTextField:"), value)
}
func (g GanacheImageViewerControlBarView) MipStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mipStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetMipStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMipStepper:"), value)
}
func (g GanacheImageViewerControlBarView) FaceContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("faceContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetFaceContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFaceContainer:"), value)
}
func (g GanacheImageViewerControlBarView) FacePopup() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("facePopup"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetFacePopup(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFacePopup:"), value)
}
func (g GanacheImageViewerControlBarView) XContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("xContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetXContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setXContainer:"), value)
}
func (g GanacheImageViewerControlBarView) XTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("xTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetXTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setXTextField:"), value)
}
func (g GanacheImageViewerControlBarView) XStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("xStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetXStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setXStepper:"), value)
}
func (g GanacheImageViewerControlBarView) YContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("yContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetYContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setYContainer:"), value)
}
func (g GanacheImageViewerControlBarView) YTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("yTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetYTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setYTextField:"), value)
}
func (g GanacheImageViewerControlBarView) YStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("yStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetYStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setYStepper:"), value)
}
func (g GanacheImageViewerControlBarView) ZContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("zContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetZContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setZContainer:"), value)
}
func (g GanacheImageViewerControlBarView) ZTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("zTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetZTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setZTextField:"), value)
}
func (g GanacheImageViewerControlBarView) ZStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("zStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetZStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setZStepper:"), value)
}
func (g GanacheImageViewerControlBarView) SampleContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sampleContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetSampleContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSampleContainer:"), value)
}
func (g GanacheImageViewerControlBarView) SampleTextField() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sampleTextField"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetSampleTextField(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSampleTextField:"), value)
}
func (g GanacheImageViewerControlBarView) SampleStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sampleStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetSampleStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSampleStepper:"), value)
}
func (g GanacheImageViewerControlBarView) ZoomView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("zoomView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetZoomView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setZoomView:"), value)
}
func (g GanacheImageViewerControlBarView) SliceContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sliceContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetSliceContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSliceContainer:"), value)
}
func (g GanacheImageViewerControlBarView) SliceSlider() appkit.NSSlider {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sliceSlider"))
	return appkit.NSSliderFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetSliceSlider(value appkit.NSSlider) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSliceSlider:"), value)
}
func (g GanacheImageViewerControlBarView) SliceStepper() appkit.NSStepper {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sliceStepper"))
	return appkit.NSStepperFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetSliceStepper(value appkit.NSStepper) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSliceStepper:"), value)
}
func (g GanacheImageViewerControlBarView) TargetButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("targetButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetTargetButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTargetButton:"), value)
}
func (g GanacheImageViewerControlBarView) DebugContainer() appkit.NSView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugContainer"))
	return appkit.NSViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetDebugContainer(value appkit.NSView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugContainer:"), value)
}
func (g GanacheImageViewerControlBarView) DebugSpinner() appkit.NSProgressIndicator {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugSpinner"))
	return appkit.NSProgressIndicatorFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetDebugSpinner(value appkit.NSProgressIndicator) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugSpinner:"), value)
}
func (g GanacheImageViewerControlBarView) DebugButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetDebugButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDebugButton:"), value)
}
func (g GanacheImageViewerControlBarView) AddButton() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("addButton"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerControlBarView) SetAddButton(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAddButton:"), value)
}
