// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController] class.
var (
	_GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass     GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass
	_GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass() GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass {
	_GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass = GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerRenderingAttributesViewController")}
	})
	return _GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass
}

// GetGanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass returns the class object for GanacheImageViewer.GanacheImageViewerRenderingAttributesViewController.
func GetGanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass() GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass {
	return getGanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass()
}

type GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass) Alloc() GanacheImageViewerGanacheImageViewerRenderingAttributesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerRenderingAttributesViewController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaChannelEnabledView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaChannelEnabledView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaChannelMappingView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaChannelMappingView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaHistogramView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaHistogramView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaMaxValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaMaxValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaMinValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaMinValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaTargetImageView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaTargetImageView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaTitleView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaTitleView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueChannelEnabledView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueChannelEnabledView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueChannelMappingView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueChannelMappingView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueHistogramView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueHistogramView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueMaxValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueMaxValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueMinValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueMinValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueTargetImageView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueTargetImageView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueTitleView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueTitleView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeAlphaChannelEnabled]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeAlphaChannelMapping]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeBlueChannelEnabled]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeBlueChannelMapping]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeColorSpace]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeGreenChannelEnabled]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeGreenChannelMapping]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangePremultipliedAlpha]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeRedChannelEnabled]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeRedChannelMapping]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeWantsExtendedDynamicRangeContent]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChannelMappingGridView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetChannelMappingGridView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChannelMappingHLine]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetChannelMappingHLine]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ColorSpaceView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetColorSpaceView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.CombineRGBToneMappingView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetCombineRGBToneMappingView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ControlTextDidChange]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenChannelEnabledView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenChannelEnabledView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenChannelMappingView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenChannelMappingView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenHistogramView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenHistogramView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenMaxValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenMaxValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenMinValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenMinValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenTargetImageView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenTargetImageView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenTitleView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenTitleView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.PopoverShouldDetach]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.PremultipliedAlphaView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetPremultipliedAlphaView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedChannelEnabledView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedChannelEnabledView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedChannelMappingView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedChannelMappingView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedHistogramView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedHistogramView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedMaxValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedMaxValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedMinValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedMinValueView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedTargetImageView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedTargetImageView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedTitleView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedTitleView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.TonemappingGridView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetTonemappingGridView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.TonemappingHLine]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetTonemappingHLine]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.TonemappingStrategyView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetTonemappingStrategyView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.UpdateCombineWithSender]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.UpdateTonemappingStrategy]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.WantsExtendedDynamicRangeContentView]
//   - [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetWantsExtendedDynamicRangeContentView]
type GanacheImageViewerGanacheImageViewerRenderingAttributesViewController struct {
	appkit.NSViewController
}

// GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerFromID constructs a [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController] from an objc.ID.
func GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerFromID(id objc.ID) GanacheImageViewerGanacheImageViewerRenderingAttributesViewController {
	return GanacheImageViewerGanacheImageViewerRenderingAttributesViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageViewerRenderingAttributesViewController implements IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.
var _ IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController = GanacheImageViewerGanacheImageViewerRenderingAttributesViewController{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerRenderingAttributesViewController] class.
//
// # Methods
//
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaChannelEnabledView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaChannelEnabledView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaChannelMappingView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaChannelMappingView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaHistogramView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaHistogramView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaMaxValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaMaxValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaMinValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaMinValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaTargetImageView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaTargetImageView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.AlphaTitleView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetAlphaTitleView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueChannelEnabledView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueChannelEnabledView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueChannelMappingView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueChannelMappingView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueHistogramView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueHistogramView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueMaxValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueMaxValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueMinValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueMinValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueTargetImageView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueTargetImageView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.BlueTitleView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetBlueTitleView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeAlphaChannelEnabled]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeAlphaChannelMapping]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeBlueChannelEnabled]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeBlueChannelMapping]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeColorSpace]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeGreenChannelEnabled]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeGreenChannelMapping]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangePremultipliedAlpha]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeRedChannelEnabled]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeRedChannelMapping]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChangeWantsExtendedDynamicRangeContent]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChannelMappingGridView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetChannelMappingGridView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ChannelMappingHLine]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetChannelMappingHLine]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ColorSpaceView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetColorSpaceView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.CombineRGBToneMappingView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetCombineRGBToneMappingView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.ControlTextDidChange]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenChannelEnabledView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenChannelEnabledView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenChannelMappingView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenChannelMappingView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenHistogramView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenHistogramView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenMaxValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenMaxValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenMinValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenMinValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenTargetImageView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenTargetImageView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.GreenTitleView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetGreenTitleView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.PopoverShouldDetach]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.PremultipliedAlphaView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetPremultipliedAlphaView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedChannelEnabledView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedChannelEnabledView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedChannelMappingView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedChannelMappingView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedHistogramView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedHistogramView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedMaxValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedMaxValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedMinValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedMinValueView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedTargetImageView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedTargetImageView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.RedTitleView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetRedTitleView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.TonemappingGridView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetTonemappingGridView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.TonemappingHLine]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetTonemappingHLine]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.TonemappingStrategyView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetTonemappingStrategyView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.UpdateCombineWithSender]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.UpdateTonemappingStrategy]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.WantsExtendedDynamicRangeContentView]
//   - [IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController.SetWantsExtendedDynamicRangeContentView]
type IGanacheImageViewerGanacheImageViewerRenderingAttributesViewController interface {
	appkit.INSViewController

	// Topic: Methods

	AlphaChannelEnabledView() appkit.NSButton
	SetAlphaChannelEnabledView(value appkit.NSButton)
	AlphaChannelMappingView() appkit.NSPopUpButton
	SetAlphaChannelMappingView(value appkit.NSPopUpButton)
	AlphaHistogramView() unsafe.Pointer
	SetAlphaHistogramView(value unsafe.Pointer)
	AlphaMaxValueView() appkit.NSTextField
	SetAlphaMaxValueView(value appkit.NSTextField)
	AlphaMinValueView() appkit.NSTextField
	SetAlphaMinValueView(value appkit.NSTextField)
	AlphaTargetImageView() appkit.NSImageView
	SetAlphaTargetImageView(value appkit.NSImageView)
	AlphaTitleView() appkit.NSButton
	SetAlphaTitleView(value appkit.NSButton)
	BlueChannelEnabledView() appkit.NSButton
	SetBlueChannelEnabledView(value appkit.NSButton)
	BlueChannelMappingView() appkit.NSPopUpButton
	SetBlueChannelMappingView(value appkit.NSPopUpButton)
	BlueHistogramView() unsafe.Pointer
	SetBlueHistogramView(value unsafe.Pointer)
	BlueMaxValueView() appkit.NSTextField
	SetBlueMaxValueView(value appkit.NSTextField)
	BlueMinValueView() appkit.NSTextField
	SetBlueMinValueView(value appkit.NSTextField)
	BlueTargetImageView() appkit.NSImageView
	SetBlueTargetImageView(value appkit.NSImageView)
	BlueTitleView() appkit.NSButton
	SetBlueTitleView(value appkit.NSButton)
	ChangeAlphaChannelEnabled(enabled objectivec.IObject)
	ChangeAlphaChannelMapping(mapping objectivec.IObject)
	ChangeBlueChannelEnabled(enabled objectivec.IObject)
	ChangeBlueChannelMapping(mapping objectivec.IObject)
	ChangeColorSpace(space objectivec.IObject)
	ChangeGreenChannelEnabled(enabled objectivec.IObject)
	ChangeGreenChannelMapping(mapping objectivec.IObject)
	ChangePremultipliedAlpha(alpha objectivec.IObject)
	ChangeRedChannelEnabled(enabled objectivec.IObject)
	ChangeRedChannelMapping(mapping objectivec.IObject)
	ChangeWantsExtendedDynamicRangeContent(content objectivec.IObject)
	ChannelMappingGridView() appkit.NSGridView
	SetChannelMappingGridView(value appkit.NSGridView)
	ChannelMappingHLine() appkit.NSBox
	SetChannelMappingHLine(value appkit.NSBox)
	ColorSpaceView() appkit.NSPopUpButton
	SetColorSpaceView(value appkit.NSPopUpButton)
	CombineRGBToneMappingView() appkit.NSButton
	SetCombineRGBToneMappingView(value appkit.NSButton)
	ControlTextDidChange(change objectivec.IObject)
	GreenChannelEnabledView() appkit.NSButton
	SetGreenChannelEnabledView(value appkit.NSButton)
	GreenChannelMappingView() appkit.NSPopUpButton
	SetGreenChannelMappingView(value appkit.NSPopUpButton)
	GreenHistogramView() unsafe.Pointer
	SetGreenHistogramView(value unsafe.Pointer)
	GreenMaxValueView() appkit.NSTextField
	SetGreenMaxValueView(value appkit.NSTextField)
	GreenMinValueView() appkit.NSTextField
	SetGreenMinValueView(value appkit.NSTextField)
	GreenTargetImageView() appkit.NSImageView
	SetGreenTargetImageView(value appkit.NSImageView)
	GreenTitleView() appkit.NSButton
	SetGreenTitleView(value appkit.NSButton)
	PopoverShouldDetach(detach objectivec.IObject) bool
	PremultipliedAlphaView() appkit.NSButton
	SetPremultipliedAlphaView(value appkit.NSButton)
	RedChannelEnabledView() appkit.NSButton
	SetRedChannelEnabledView(value appkit.NSButton)
	RedChannelMappingView() appkit.NSPopUpButton
	SetRedChannelMappingView(value appkit.NSPopUpButton)
	RedHistogramView() unsafe.Pointer
	SetRedHistogramView(value unsafe.Pointer)
	RedMaxValueView() appkit.NSTextField
	SetRedMaxValueView(value appkit.NSTextField)
	RedMinValueView() appkit.NSTextField
	SetRedMinValueView(value appkit.NSTextField)
	RedTargetImageView() appkit.NSImageView
	SetRedTargetImageView(value appkit.NSImageView)
	RedTitleView() appkit.NSButton
	SetRedTitleView(value appkit.NSButton)
	TonemappingGridView() appkit.NSGridView
	SetTonemappingGridView(value appkit.NSGridView)
	TonemappingHLine() appkit.NSBox
	SetTonemappingHLine(value appkit.NSBox)
	TonemappingStrategyView() appkit.NSSegmentedControl
	SetTonemappingStrategyView(value appkit.NSSegmentedControl)
	UpdateCombineWithSender(sender objectivec.IObject)
	UpdateTonemappingStrategy(strategy objectivec.IObject)
	WantsExtendedDynamicRangeContentView() appkit.NSButton
	SetWantsExtendedDynamicRangeContentView(value appkit.NSButton)
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) Init() GanacheImageViewerGanacheImageViewerRenderingAttributesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerRenderingAttributesViewController](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) Autorelease() GanacheImageViewerGanacheImageViewerRenderingAttributesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerRenderingAttributesViewController](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerRenderingAttributesViewController creates a new GanacheImageViewerGanacheImageViewerRenderingAttributesViewController instance.
func NewGanacheImageViewerGanacheImageViewerRenderingAttributesViewController() GanacheImageViewerGanacheImageViewerRenderingAttributesViewController {
	class := getGanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerRenderingAttributesViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerWithCoder(coder objectivec.IObject) GanacheImageViewerGanacheImageViewerRenderingAttributesViewController {
	instance := getGanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerFromID(rv)
}

func NewGanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerWithNibNameBundle(name objectivec.IObject, bundle objectivec.IObject) GanacheImageViewerGanacheImageViewerRenderingAttributesViewController {
	instance := getGanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNibName:bundle:"), name, bundle)
	return GanacheImageViewerGanacheImageViewerRenderingAttributesViewControllerFromID(rv)
}

func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangeAlphaChannelEnabled(enabled objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changeAlphaChannelEnabled:"), enabled)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangeAlphaChannelMapping(mapping objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changeAlphaChannelMapping:"), mapping)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangeBlueChannelEnabled(enabled objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changeBlueChannelEnabled:"), enabled)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangeBlueChannelMapping(mapping objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changeBlueChannelMapping:"), mapping)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangeColorSpace(space objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changeColorSpace:"), space)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangeGreenChannelEnabled(enabled objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changeGreenChannelEnabled:"), enabled)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangeGreenChannelMapping(mapping objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changeGreenChannelMapping:"), mapping)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangePremultipliedAlpha(alpha objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changePremultipliedAlpha:"), alpha)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangeRedChannelEnabled(enabled objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changeRedChannelEnabled:"), enabled)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangeRedChannelMapping(mapping objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changeRedChannelMapping:"), mapping)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChangeWantsExtendedDynamicRangeContent(content objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("changeWantsExtendedDynamicRangeContent:"), content)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ControlTextDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("controlTextDidChange:"), change)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) PopoverShouldDetach(detach objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("popoverShouldDetach:"), detach)
	return rv
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) UpdateCombineWithSender(sender objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("updateCombineWithSender:"), sender)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) UpdateTonemappingStrategy(strategy objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("updateTonemappingStrategy:"), strategy)
}

func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) AlphaChannelEnabledView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaChannelEnabledView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetAlphaChannelEnabledView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaChannelEnabledView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) AlphaChannelMappingView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaChannelMappingView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetAlphaChannelMappingView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaChannelMappingView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) AlphaHistogramView() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("alphaHistogramView"))
	return rv
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetAlphaHistogramView(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaHistogramView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) AlphaMaxValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaMaxValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetAlphaMaxValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaMaxValueView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) AlphaMinValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaMinValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetAlphaMinValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaMinValueView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) AlphaTargetImageView() appkit.NSImageView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaTargetImageView"))
	return appkit.NSImageViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetAlphaTargetImageView(value appkit.NSImageView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaTargetImageView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) AlphaTitleView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("alphaTitleView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetAlphaTitleView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAlphaTitleView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) BlueChannelEnabledView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueChannelEnabledView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetBlueChannelEnabledView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueChannelEnabledView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) BlueChannelMappingView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueChannelMappingView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetBlueChannelMappingView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueChannelMappingView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) BlueHistogramView() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("blueHistogramView"))
	return rv
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetBlueHistogramView(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueHistogramView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) BlueMaxValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueMaxValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetBlueMaxValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueMaxValueView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) BlueMinValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueMinValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetBlueMinValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueMinValueView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) BlueTargetImageView() appkit.NSImageView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueTargetImageView"))
	return appkit.NSImageViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetBlueTargetImageView(value appkit.NSImageView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueTargetImageView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) BlueTitleView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("blueTitleView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetBlueTitleView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBlueTitleView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChannelMappingGridView() appkit.NSGridView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("channelMappingGridView"))
	return appkit.NSGridViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetChannelMappingGridView(value appkit.NSGridView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setChannelMappingGridView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ChannelMappingHLine() appkit.NSBox {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("channelMappingHLine"))
	return appkit.NSBoxFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetChannelMappingHLine(value appkit.NSBox) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setChannelMappingHLine:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) ColorSpaceView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("colorSpaceView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetColorSpaceView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setColorSpaceView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) CombineRGBToneMappingView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("combineRGBToneMappingView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetCombineRGBToneMappingView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCombineRGBToneMappingView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) GreenChannelEnabledView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenChannelEnabledView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetGreenChannelEnabledView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenChannelEnabledView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) GreenChannelMappingView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenChannelMappingView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetGreenChannelMappingView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenChannelMappingView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) GreenHistogramView() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("greenHistogramView"))
	return rv
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetGreenHistogramView(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenHistogramView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) GreenMaxValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenMaxValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetGreenMaxValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenMaxValueView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) GreenMinValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenMinValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetGreenMinValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenMinValueView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) GreenTargetImageView() appkit.NSImageView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenTargetImageView"))
	return appkit.NSImageViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetGreenTargetImageView(value appkit.NSImageView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenTargetImageView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) GreenTitleView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("greenTitleView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetGreenTitleView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGreenTitleView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) PremultipliedAlphaView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("premultipliedAlphaView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetPremultipliedAlphaView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPremultipliedAlphaView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) RedChannelEnabledView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redChannelEnabledView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetRedChannelEnabledView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedChannelEnabledView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) RedChannelMappingView() appkit.NSPopUpButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redChannelMappingView"))
	return appkit.NSPopUpButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetRedChannelMappingView(value appkit.NSPopUpButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedChannelMappingView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) RedHistogramView() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("redHistogramView"))
	return rv
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetRedHistogramView(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedHistogramView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) RedMaxValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redMaxValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetRedMaxValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedMaxValueView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) RedMinValueView() appkit.NSTextField {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redMinValueView"))
	return appkit.NSTextFieldFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetRedMinValueView(value appkit.NSTextField) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedMinValueView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) RedTargetImageView() appkit.NSImageView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redTargetImageView"))
	return appkit.NSImageViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetRedTargetImageView(value appkit.NSImageView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedTargetImageView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) RedTitleView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("redTitleView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetRedTitleView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRedTitleView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) TonemappingGridView() appkit.NSGridView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tonemappingGridView"))
	return appkit.NSGridViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetTonemappingGridView(value appkit.NSGridView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTonemappingGridView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) TonemappingHLine() appkit.NSBox {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tonemappingHLine"))
	return appkit.NSBoxFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetTonemappingHLine(value appkit.NSBox) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTonemappingHLine:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) TonemappingStrategyView() appkit.NSSegmentedControl {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tonemappingStrategyView"))
	return appkit.NSSegmentedControlFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetTonemappingStrategyView(value appkit.NSSegmentedControl) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTonemappingStrategyView:"), value)
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) WantsExtendedDynamicRangeContentView() appkit.NSButton {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("wantsExtendedDynamicRangeContentView"))
	return appkit.NSButtonFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesViewController) SetWantsExtendedDynamicRangeContentView(value appkit.NSButton) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsExtendedDynamicRangeContentView:"), value)
}
