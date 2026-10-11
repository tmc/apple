// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerRenderingAttributesViewController] class.
var (
	_GanacheImageViewerRenderingAttributesViewControllerClass     GanacheImageViewerRenderingAttributesViewControllerClass
	_GanacheImageViewerRenderingAttributesViewControllerClassOnce sync.Once
)

func getGanacheImageViewerRenderingAttributesViewControllerClass() GanacheImageViewerRenderingAttributesViewControllerClass {
	_GanacheImageViewerRenderingAttributesViewControllerClassOnce.Do(func() {
		_GanacheImageViewerRenderingAttributesViewControllerClass = GanacheImageViewerRenderingAttributesViewControllerClass{class: objc.GetClass("_TtC18GanacheImageViewer51GanacheImageViewerRenderingAttributesViewController")}
	})
	return _GanacheImageViewerRenderingAttributesViewControllerClass
}

// GetGanacheImageViewerRenderingAttributesViewControllerClass returns the class object for _TtC18GanacheImageViewer51GanacheImageViewerRenderingAttributesViewController.
func GetGanacheImageViewerRenderingAttributesViewControllerClass() GanacheImageViewerRenderingAttributesViewControllerClass {
	return getGanacheImageViewerRenderingAttributesViewControllerClass()
}

type GanacheImageViewerRenderingAttributesViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerRenderingAttributesViewControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerRenderingAttributesViewControllerClass) Alloc() GanacheImageViewerRenderingAttributesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerRenderingAttributesViewController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerRenderingAttributesViewController.PopoverShouldDetach]
//   - [GanacheImageViewerRenderingAttributesViewController.UpdateTonemappingStrategy]
//   - [GanacheImageViewerRenderingAttributesViewController.UpdateCombineWithSender]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangeRedChannelEnabled]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangeGreenChannelEnabled]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangeBlueChannelEnabled]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangeAlphaChannelEnabled]
//   - [GanacheImageViewerRenderingAttributesViewController.ControlTextDidChange]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangeRedChannelMapping]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangeGreenChannelMapping]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangeBlueChannelMapping]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangeAlphaChannelMapping]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangePremultipliedAlpha]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangeColorSpace]
//   - [GanacheImageViewerRenderingAttributesViewController.ChangeWantsExtendedDynamicRangeContent]
//   - [GanacheImageViewerRenderingAttributesViewController.ColorSpaceView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetColorSpaceView]
//   - [GanacheImageViewerRenderingAttributesViewController.WantsExtendedDynamicRangeContentView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetWantsExtendedDynamicRangeContentView]
//   - [GanacheImageViewerRenderingAttributesViewController.CombineRGBToneMappingView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetCombineRGBToneMappingView]
//   - [GanacheImageViewerRenderingAttributesViewController.TonemappingStrategyView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetTonemappingStrategyView]
//   - [GanacheImageViewerRenderingAttributesViewController.TonemappingHLine]
//   - [GanacheImageViewerRenderingAttributesViewController.SetTonemappingHLine]
//   - [GanacheImageViewerRenderingAttributesViewController.TonemappingGridView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetTonemappingGridView]
//   - [GanacheImageViewerRenderingAttributesViewController.ChannelMappingHLine]
//   - [GanacheImageViewerRenderingAttributesViewController.SetChannelMappingHLine]
//   - [GanacheImageViewerRenderingAttributesViewController.ChannelMappingGridView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetChannelMappingGridView]
//   - [GanacheImageViewerRenderingAttributesViewController.RedHistogramView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetRedHistogramView]
//   - [GanacheImageViewerRenderingAttributesViewController.GreenHistogramView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetGreenHistogramView]
//   - [GanacheImageViewerRenderingAttributesViewController.BlueHistogramView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetBlueHistogramView]
//   - [GanacheImageViewerRenderingAttributesViewController.AlphaHistogramView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetAlphaHistogramView]
//   - [GanacheImageViewerRenderingAttributesViewController.RedMinValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetRedMinValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.GreenMinValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetGreenMinValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.BlueMinValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetBlueMinValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.AlphaMinValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetAlphaMinValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.RedTitleView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetRedTitleView]
//   - [GanacheImageViewerRenderingAttributesViewController.GreenTitleView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetGreenTitleView]
//   - [GanacheImageViewerRenderingAttributesViewController.BlueTitleView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetBlueTitleView]
//   - [GanacheImageViewerRenderingAttributesViewController.AlphaTitleView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetAlphaTitleView]
//   - [GanacheImageViewerRenderingAttributesViewController.RedMaxValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetRedMaxValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.GreenMaxValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetGreenMaxValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.BlueMaxValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetBlueMaxValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.AlphaMaxValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetAlphaMaxValueView]
//   - [GanacheImageViewerRenderingAttributesViewController.RedChannelEnabledView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetRedChannelEnabledView]
//   - [GanacheImageViewerRenderingAttributesViewController.GreenChannelEnabledView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetGreenChannelEnabledView]
//   - [GanacheImageViewerRenderingAttributesViewController.BlueChannelEnabledView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetBlueChannelEnabledView]
//   - [GanacheImageViewerRenderingAttributesViewController.AlphaChannelEnabledView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetAlphaChannelEnabledView]
//   - [GanacheImageViewerRenderingAttributesViewController.RedChannelMappingView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetRedChannelMappingView]
//   - [GanacheImageViewerRenderingAttributesViewController.GreenChannelMappingView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetGreenChannelMappingView]
//   - [GanacheImageViewerRenderingAttributesViewController.BlueChannelMappingView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetBlueChannelMappingView]
//   - [GanacheImageViewerRenderingAttributesViewController.AlphaChannelMappingView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetAlphaChannelMappingView]
//   - [GanacheImageViewerRenderingAttributesViewController.RedTargetImageView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetRedTargetImageView]
//   - [GanacheImageViewerRenderingAttributesViewController.GreenTargetImageView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetGreenTargetImageView]
//   - [GanacheImageViewerRenderingAttributesViewController.BlueTargetImageView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetBlueTargetImageView]
//   - [GanacheImageViewerRenderingAttributesViewController.AlphaTargetImageView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetAlphaTargetImageView]
//   - [GanacheImageViewerRenderingAttributesViewController.PremultipliedAlphaView]
//   - [GanacheImageViewerRenderingAttributesViewController.SetPremultipliedAlphaView]
type GanacheImageViewerRenderingAttributesViewController struct {
	appkit.NSViewController
}

// GanacheImageViewerRenderingAttributesViewControllerFromID constructs a [GanacheImageViewerRenderingAttributesViewController] from an objc.ID.
func GanacheImageViewerRenderingAttributesViewControllerFromID(id objc.ID) GanacheImageViewerRenderingAttributesViewController {
	return GanacheImageViewerRenderingAttributesViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure GanacheImageViewerRenderingAttributesViewController implements IGanacheImageViewerRenderingAttributesViewController.
var _ IGanacheImageViewerRenderingAttributesViewController = GanacheImageViewerRenderingAttributesViewController{}

// An interface definition for the [GanacheImageViewerRenderingAttributesViewController] class.
//
// # Methods
//
//   - [IGanacheImageViewerRenderingAttributesViewController.PopoverShouldDetach]
//   - [IGanacheImageViewerRenderingAttributesViewController.UpdateTonemappingStrategy]
//   - [IGanacheImageViewerRenderingAttributesViewController.UpdateCombineWithSender]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangeRedChannelEnabled]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangeGreenChannelEnabled]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangeBlueChannelEnabled]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangeAlphaChannelEnabled]
//   - [IGanacheImageViewerRenderingAttributesViewController.ControlTextDidChange]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangeRedChannelMapping]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangeGreenChannelMapping]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangeBlueChannelMapping]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangeAlphaChannelMapping]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangePremultipliedAlpha]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangeColorSpace]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChangeWantsExtendedDynamicRangeContent]
//   - [IGanacheImageViewerRenderingAttributesViewController.ColorSpaceView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetColorSpaceView]
//   - [IGanacheImageViewerRenderingAttributesViewController.WantsExtendedDynamicRangeContentView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetWantsExtendedDynamicRangeContentView]
//   - [IGanacheImageViewerRenderingAttributesViewController.CombineRGBToneMappingView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetCombineRGBToneMappingView]
//   - [IGanacheImageViewerRenderingAttributesViewController.TonemappingStrategyView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetTonemappingStrategyView]
//   - [IGanacheImageViewerRenderingAttributesViewController.TonemappingHLine]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetTonemappingHLine]
//   - [IGanacheImageViewerRenderingAttributesViewController.TonemappingGridView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetTonemappingGridView]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChannelMappingHLine]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetChannelMappingHLine]
//   - [IGanacheImageViewerRenderingAttributesViewController.ChannelMappingGridView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetChannelMappingGridView]
//   - [IGanacheImageViewerRenderingAttributesViewController.RedHistogramView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetRedHistogramView]
//   - [IGanacheImageViewerRenderingAttributesViewController.GreenHistogramView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetGreenHistogramView]
//   - [IGanacheImageViewerRenderingAttributesViewController.BlueHistogramView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetBlueHistogramView]
//   - [IGanacheImageViewerRenderingAttributesViewController.AlphaHistogramView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetAlphaHistogramView]
//   - [IGanacheImageViewerRenderingAttributesViewController.RedMinValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetRedMinValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.GreenMinValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetGreenMinValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.BlueMinValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetBlueMinValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.AlphaMinValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetAlphaMinValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.RedTitleView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetRedTitleView]
//   - [IGanacheImageViewerRenderingAttributesViewController.GreenTitleView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetGreenTitleView]
//   - [IGanacheImageViewerRenderingAttributesViewController.BlueTitleView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetBlueTitleView]
//   - [IGanacheImageViewerRenderingAttributesViewController.AlphaTitleView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetAlphaTitleView]
//   - [IGanacheImageViewerRenderingAttributesViewController.RedMaxValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetRedMaxValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.GreenMaxValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetGreenMaxValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.BlueMaxValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetBlueMaxValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.AlphaMaxValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetAlphaMaxValueView]
//   - [IGanacheImageViewerRenderingAttributesViewController.RedChannelEnabledView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetRedChannelEnabledView]
//   - [IGanacheImageViewerRenderingAttributesViewController.GreenChannelEnabledView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetGreenChannelEnabledView]
//   - [IGanacheImageViewerRenderingAttributesViewController.BlueChannelEnabledView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetBlueChannelEnabledView]
//   - [IGanacheImageViewerRenderingAttributesViewController.AlphaChannelEnabledView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetAlphaChannelEnabledView]
//   - [IGanacheImageViewerRenderingAttributesViewController.RedChannelMappingView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetRedChannelMappingView]
//   - [IGanacheImageViewerRenderingAttributesViewController.GreenChannelMappingView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetGreenChannelMappingView]
//   - [IGanacheImageViewerRenderingAttributesViewController.BlueChannelMappingView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetBlueChannelMappingView]
//   - [IGanacheImageViewerRenderingAttributesViewController.AlphaChannelMappingView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetAlphaChannelMappingView]
//   - [IGanacheImageViewerRenderingAttributesViewController.RedTargetImageView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetRedTargetImageView]
//   - [IGanacheImageViewerRenderingAttributesViewController.GreenTargetImageView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetGreenTargetImageView]
//   - [IGanacheImageViewerRenderingAttributesViewController.BlueTargetImageView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetBlueTargetImageView]
//   - [IGanacheImageViewerRenderingAttributesViewController.AlphaTargetImageView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetAlphaTargetImageView]
//   - [IGanacheImageViewerRenderingAttributesViewController.PremultipliedAlphaView]
//   - [IGanacheImageViewerRenderingAttributesViewController.SetPremultipliedAlphaView]
type IGanacheImageViewerRenderingAttributesViewController interface {
	appkit.INSViewController

	// Topic: Methods

	PopoverShouldDetach(detach objectivec.IObject) bool
	UpdateTonemappingStrategy(strategy objectivec.IObject)
	UpdateCombineWithSender(sender objectivec.IObject)
	ChangeRedChannelEnabled(enabled objectivec.IObject)
	ChangeGreenChannelEnabled(enabled objectivec.IObject)
	ChangeBlueChannelEnabled(enabled objectivec.IObject)
	ChangeAlphaChannelEnabled(enabled objectivec.IObject)
	ControlTextDidChange(change objectivec.IObject)
	ChangeRedChannelMapping(mapping objectivec.IObject)
	ChangeGreenChannelMapping(mapping objectivec.IObject)
	ChangeBlueChannelMapping(mapping objectivec.IObject)
	ChangeAlphaChannelMapping(mapping objectivec.IObject)
	ChangePremultipliedAlpha(alpha objectivec.IObject)
	ChangeColorSpace(space objectivec.IObject)
	ChangeWantsExtendedDynamicRangeContent(content objectivec.IObject)
	ColorSpaceView() appkit.NSPopUpButton
	SetColorSpaceView(value appkit.NSPopUpButton)
	WantsExtendedDynamicRangeContentView() appkit.NSButton
	SetWantsExtendedDynamicRangeContentView(value appkit.NSButton)
	CombineRGBToneMappingView() appkit.NSButton
	SetCombineRGBToneMappingView(value appkit.NSButton)
	TonemappingStrategyView() appkit.NSSegmentedControl
	SetTonemappingStrategyView(value appkit.NSSegmentedControl)
	TonemappingHLine() appkit.NSBox
	SetTonemappingHLine(value appkit.NSBox)
	TonemappingGridView() appkit.NSGridView
	SetTonemappingGridView(value appkit.NSGridView)
	ChannelMappingHLine() appkit.NSBox
	SetChannelMappingHLine(value appkit.NSBox)
	ChannelMappingGridView() appkit.NSGridView
	SetChannelMappingGridView(value appkit.NSGridView)
	RedHistogramView() IGanacheImageViewerRenderingAttributesHistogramView
	SetRedHistogramView(value IGanacheImageViewerRenderingAttributesHistogramView)
	GreenHistogramView() IGanacheImageViewerRenderingAttributesHistogramView
	SetGreenHistogramView(value IGanacheImageViewerRenderingAttributesHistogramView)
	BlueHistogramView() IGanacheImageViewerRenderingAttributesHistogramView
	SetBlueHistogramView(value IGanacheImageViewerRenderingAttributesHistogramView)
	AlphaHistogramView() IGanacheImageViewerRenderingAttributesHistogramView
	SetAlphaHistogramView(value IGanacheImageViewerRenderingAttributesHistogramView)
	RedMinValueView() appkit.NSTextField
	SetRedMinValueView(value appkit.NSTextField)
	GreenMinValueView() appkit.NSTextField
	SetGreenMinValueView(value appkit.NSTextField)
	BlueMinValueView() appkit.NSTextField
	SetBlueMinValueView(value appkit.NSTextField)
	AlphaMinValueView() appkit.NSTextField
	SetAlphaMinValueView(value appkit.NSTextField)
	RedTitleView() appkit.NSButton
	SetRedTitleView(value appkit.NSButton)
	GreenTitleView() appkit.NSButton
	SetGreenTitleView(value appkit.NSButton)
	BlueTitleView() appkit.NSButton
	SetBlueTitleView(value appkit.NSButton)
	AlphaTitleView() appkit.NSButton
	SetAlphaTitleView(value appkit.NSButton)
	RedMaxValueView() appkit.NSTextField
	SetRedMaxValueView(value appkit.NSTextField)
	GreenMaxValueView() appkit.NSTextField
	SetGreenMaxValueView(value appkit.NSTextField)
	BlueMaxValueView() appkit.NSTextField
	SetBlueMaxValueView(value appkit.NSTextField)
	AlphaMaxValueView() appkit.NSTextField
	SetAlphaMaxValueView(value appkit.NSTextField)
	RedChannelEnabledView() appkit.NSButton
	SetRedChannelEnabledView(value appkit.NSButton)
	GreenChannelEnabledView() appkit.NSButton
	SetGreenChannelEnabledView(value appkit.NSButton)
	BlueChannelEnabledView() appkit.NSButton
	SetBlueChannelEnabledView(value appkit.NSButton)
	AlphaChannelEnabledView() appkit.NSButton
	SetAlphaChannelEnabledView(value appkit.NSButton)
	RedChannelMappingView() appkit.NSPopUpButton
	SetRedChannelMappingView(value appkit.NSPopUpButton)
	GreenChannelMappingView() appkit.NSPopUpButton
	SetGreenChannelMappingView(value appkit.NSPopUpButton)
	BlueChannelMappingView() appkit.NSPopUpButton
	SetBlueChannelMappingView(value appkit.NSPopUpButton)
	AlphaChannelMappingView() appkit.NSPopUpButton
	SetAlphaChannelMappingView(value appkit.NSPopUpButton)
	RedTargetImageView() appkit.NSImageView
	SetRedTargetImageView(value appkit.NSImageView)
	GreenTargetImageView() appkit.NSImageView
	SetGreenTargetImageView(value appkit.NSImageView)
	BlueTargetImageView() appkit.NSImageView
	SetBlueTargetImageView(value appkit.NSImageView)
	AlphaTargetImageView() appkit.NSImageView
	SetAlphaTargetImageView(value appkit.NSImageView)
	PremultipliedAlphaView() appkit.NSButton
	SetPremultipliedAlphaView(value appkit.NSButton)
}

// Init initializes the instance.
func (g GanacheImageViewerRenderingAttributesViewController) Init() GanacheImageViewerRenderingAttributesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerRenderingAttributesViewController](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerRenderingAttributesViewController) Autorelease() GanacheImageViewerRenderingAttributesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerRenderingAttributesViewController](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerRenderingAttributesViewController creates a new GanacheImageViewerRenderingAttributesViewController instance.
func NewGanacheImageViewerRenderingAttributesViewController() GanacheImageViewerRenderingAttributesViewController {
	class := getGanacheImageViewerRenderingAttributesViewControllerClass()
	rv := objc.SendIfResponds[GanacheImageViewerRenderingAttributesViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC18GanacheImageViewer51GanacheImageViewerRenderingAttributesViewControllerWithCoder(coder objectivec.IObject) GanacheImageViewerRenderingAttributesViewController {
	instance := getGanacheImageViewerRenderingAttributesViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerRenderingAttributesViewControllerFromID(rv)
}

func (g GanacheImageViewerRenderingAttributesViewController) PopoverShouldDetach(detach objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("popoverShouldDetach:"), detach)
	return rv
}
func (g GanacheImageViewerRenderingAttributesViewController) UpdateTonemappingStrategy(strategy objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("updateTonemappingStrategy:"), strategy)
}
func (g GanacheImageViewerRenderingAttributesViewController) UpdateCombineWithSender(sender objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("updateCombineWithSender:"), sender)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangeRedChannelEnabled(enabled objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changeRedChannelEnabled:"), enabled)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangeGreenChannelEnabled(enabled objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changeGreenChannelEnabled:"), enabled)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangeBlueChannelEnabled(enabled objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changeBlueChannelEnabled:"), enabled)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangeAlphaChannelEnabled(enabled objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changeAlphaChannelEnabled:"), enabled)
}
func (g GanacheImageViewerRenderingAttributesViewController) ControlTextDidChange(change objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("controlTextDidChange:"), change)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangeRedChannelMapping(mapping objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changeRedChannelMapping:"), mapping)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangeGreenChannelMapping(mapping objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changeGreenChannelMapping:"), mapping)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangeBlueChannelMapping(mapping objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changeBlueChannelMapping:"), mapping)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangeAlphaChannelMapping(mapping objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changeAlphaChannelMapping:"), mapping)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangePremultipliedAlpha(alpha objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changePremultipliedAlpha:"), alpha)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangeColorSpace(space objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changeColorSpace:"), space)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChangeWantsExtendedDynamicRangeContent(content objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("changeWantsExtendedDynamicRangeContent:"), content)
}

func (g GanacheImageViewerRenderingAttributesViewController) ColorSpaceView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("colorSpaceView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetColorSpaceView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorSpaceView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) WantsExtendedDynamicRangeContentView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("wantsExtendedDynamicRangeContentView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetWantsExtendedDynamicRangeContentView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsExtendedDynamicRangeContentView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) CombineRGBToneMappingView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("combineRGBToneMappingView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetCombineRGBToneMappingView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCombineRGBToneMappingView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) TonemappingStrategyView() appkit.NSSegmentedControl {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tonemappingStrategyView"))
	return appkit.NSSegmentedControlFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetTonemappingStrategyView(value appkit.NSSegmentedControl) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTonemappingStrategyView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) TonemappingHLine() appkit.NSBox {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tonemappingHLine"))
	return appkit.NSBoxFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetTonemappingHLine(value appkit.NSBox) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTonemappingHLine:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) TonemappingGridView() appkit.NSGridView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tonemappingGridView"))
	return appkit.NSGridViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetTonemappingGridView(value appkit.NSGridView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTonemappingGridView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChannelMappingHLine() appkit.NSBox {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("channelMappingHLine"))
	return appkit.NSBoxFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetChannelMappingHLine(value appkit.NSBox) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setChannelMappingHLine:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) ChannelMappingGridView() appkit.NSGridView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("channelMappingGridView"))
	return appkit.NSGridViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetChannelMappingGridView(value appkit.NSGridView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setChannelMappingGridView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) RedHistogramView() IGanacheImageViewerRenderingAttributesHistogramView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redHistogramView"))
	return GanacheImageViewerRenderingAttributesHistogramViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetRedHistogramView(value IGanacheImageViewerRenderingAttributesHistogramView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedHistogramView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) GreenHistogramView() IGanacheImageViewerRenderingAttributesHistogramView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenHistogramView"))
	return GanacheImageViewerRenderingAttributesHistogramViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetGreenHistogramView(value IGanacheImageViewerRenderingAttributesHistogramView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenHistogramView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) BlueHistogramView() IGanacheImageViewerRenderingAttributesHistogramView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueHistogramView"))
	return GanacheImageViewerRenderingAttributesHistogramViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetBlueHistogramView(value IGanacheImageViewerRenderingAttributesHistogramView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueHistogramView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) AlphaHistogramView() IGanacheImageViewerRenderingAttributesHistogramView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaHistogramView"))
	return GanacheImageViewerRenderingAttributesHistogramViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetAlphaHistogramView(value IGanacheImageViewerRenderingAttributesHistogramView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaHistogramView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) RedMinValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redMinValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetRedMinValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedMinValueView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) GreenMinValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenMinValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetGreenMinValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenMinValueView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) BlueMinValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueMinValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetBlueMinValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueMinValueView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) AlphaMinValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaMinValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetAlphaMinValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaMinValueView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) RedTitleView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redTitleView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetRedTitleView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedTitleView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) GreenTitleView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenTitleView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetGreenTitleView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenTitleView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) BlueTitleView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueTitleView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetBlueTitleView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueTitleView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) AlphaTitleView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaTitleView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetAlphaTitleView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaTitleView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) RedMaxValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redMaxValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetRedMaxValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedMaxValueView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) GreenMaxValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenMaxValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetGreenMaxValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenMaxValueView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) BlueMaxValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueMaxValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetBlueMaxValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueMaxValueView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) AlphaMaxValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaMaxValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetAlphaMaxValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaMaxValueView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) RedChannelEnabledView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redChannelEnabledView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetRedChannelEnabledView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedChannelEnabledView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) GreenChannelEnabledView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenChannelEnabledView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetGreenChannelEnabledView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenChannelEnabledView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) BlueChannelEnabledView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueChannelEnabledView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetBlueChannelEnabledView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueChannelEnabledView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) AlphaChannelEnabledView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaChannelEnabledView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetAlphaChannelEnabledView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaChannelEnabledView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) RedChannelMappingView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redChannelMappingView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetRedChannelMappingView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedChannelMappingView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) GreenChannelMappingView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenChannelMappingView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetGreenChannelMappingView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenChannelMappingView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) BlueChannelMappingView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueChannelMappingView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetBlueChannelMappingView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueChannelMappingView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) AlphaChannelMappingView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaChannelMappingView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetAlphaChannelMappingView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaChannelMappingView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) RedTargetImageView() appkit.NSImageView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redTargetImageView"))
	return appkit.NSImageViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetRedTargetImageView(value appkit.NSImageView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedTargetImageView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) GreenTargetImageView() appkit.NSImageView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenTargetImageView"))
	return appkit.NSImageViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetGreenTargetImageView(value appkit.NSImageView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenTargetImageView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) BlueTargetImageView() appkit.NSImageView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueTargetImageView"))
	return appkit.NSImageViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetBlueTargetImageView(value appkit.NSImageView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueTargetImageView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) AlphaTargetImageView() appkit.NSImageView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaTargetImageView"))
	return appkit.NSImageViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetAlphaTargetImageView(value appkit.NSImageView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaTargetImageView:"), value)
}
func (g GanacheImageViewerRenderingAttributesViewController) PremultipliedAlphaView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("premultipliedAlphaView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerRenderingAttributesViewController) SetPremultipliedAlphaView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPremultipliedAlphaView:"), value)
}
