// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZMacOSRestoreImage] class.
var (
	_VZMacOSRestoreImageClass     VZMacOSRestoreImageClass
	_VZMacOSRestoreImageClassOnce sync.Once
)

func getVZMacOSRestoreImageClass() VZMacOSRestoreImageClass {
	_VZMacOSRestoreImageClassOnce.Do(func() {
		_VZMacOSRestoreImageClass = VZMacOSRestoreImageClass{class: objc.GetClass("VZMacOSRestoreImage")}
	})
	return _VZMacOSRestoreImageClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacOSRestoreImageClass returns the class object for VZMacOSRestoreImage.
func GetVZMacOSRestoreImageClass() VZMacOSRestoreImageClass {
	return getVZMacOSRestoreImageClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacOSRestoreImageClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacOSRestoreImageClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacOSRestoreImage extends [publicapi.VZMacOSRestoreImage] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacOSRestoreImage{VZMacOSRestoreImage: x}
//
// # Methods
//
//   - [VZMacOSRestoreImage._configurations]
//   - [VZMacOSRestoreImage.CanConfigurations]
//   - [VZMacOSRestoreImage.Configurations]
type VZMacOSRestoreImage struct {
	publicapi.VZMacOSRestoreImage
}

var _ publicapi.IVZMacOSRestoreImage = VZMacOSRestoreImage{}

func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) _fetchAvailableImagesWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_fetchAvailableImagesWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FetchAvailableImagesWithCompletionHandler is an exported wrapper for the private method _fetchAvailableImagesWithCompletionHandler.
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) FetchAvailableImagesWithCompletionHandler(handler ErrorHandler) error {
	if !objc.RespondsToSelector(objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_fetchAvailableImagesWithCompletionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fetchAvailableImagesWithCompletionHandler:"}
		return err
	}
	_VZMacOSRestoreImageClass._fetchAvailableImagesWithCompletionHandler(handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanFetchAvailableImagesWithCompletionHandler reports whether the receiver responds to the private selector _fetchAvailableImagesWithCompletionHandler:.
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) CanFetchAvailableImagesWithCompletionHandler() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_fetchAvailableImagesWithCompletionHandler:"))
}
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) _fetchLatestSupportedWithOptionsCompletionHandler(options objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_fetchLatestSupportedWithOptions:completionHandler:"), options, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FetchLatestSupportedWithOptionsCompletionHandler is an exported wrapper for the private method _fetchLatestSupportedWithOptionsCompletionHandler.
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) FetchLatestSupportedWithOptionsCompletionHandler(options objectivec.IObject, handler ErrorHandler) error {
	if !objc.RespondsToSelector(objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_fetchLatestSupportedWithOptions:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fetchLatestSupportedWithOptions:completionHandler:"}
		return err
	}
	_VZMacOSRestoreImageClass._fetchLatestSupportedWithOptionsCompletionHandler(options, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanFetchLatestSupportedWithOptionsCompletionHandler reports whether the receiver responds to the private selector _fetchLatestSupportedWithOptions:completionHandler:.
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) CanFetchLatestSupportedWithOptionsCompletionHandler() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_fetchLatestSupportedWithOptions:completionHandler:"))
}
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) _loadCatalogWithOptionsCompletionHandler(options objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_loadCatalogWithOptions:completionHandler:"), options, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// LoadCatalogWithOptionsCompletionHandler is an exported wrapper for the private method _loadCatalogWithOptionsCompletionHandler.
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) LoadCatalogWithOptionsCompletionHandler(options objectivec.IObject, handler ErrorHandler) error {
	if !objc.RespondsToSelector(objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_loadCatalogWithOptions:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadCatalogWithOptions:completionHandler:"}
		return err
	}
	_VZMacOSRestoreImageClass._loadCatalogWithOptionsCompletionHandler(options, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanLoadCatalogWithOptionsCompletionHandler reports whether the receiver responds to the private selector _loadCatalogWithOptions:completionHandler:.
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) CanLoadCatalogWithOptionsCompletionHandler() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_loadCatalogWithOptions:completionHandler:"))
}
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) _loadFileURLDeviceClassParserCompletionHandler(url foundation.NSURL, parser objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_loadFileURL:deviceClassParser:completionHandler:"), url, parser, _block2)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// LoadFileURLDeviceClassParserCompletionHandler is an exported wrapper for the private method _loadFileURLDeviceClassParserCompletionHandler.
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) LoadFileURLDeviceClassParserCompletionHandler(url foundation.NSURL, parser objectivec.IObject, handler ErrorHandler) error {
	if !objc.RespondsToSelector(objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_loadFileURL:deviceClassParser:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadFileURL:deviceClassParser:completionHandler:"}
		return err
	}
	_VZMacOSRestoreImageClass._loadFileURLDeviceClassParserCompletionHandler(url, parser, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanLoadFileURLDeviceClassParserCompletionHandler reports whether the receiver responds to the private selector _loadFileURL:deviceClassParser:completionHandler:.
func (_VZMacOSRestoreImageClass VZMacOSRestoreImageClass) CanLoadFileURLDeviceClassParserCompletionHandler() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacOSRestoreImageClass.class), objc.Sel("_loadFileURL:deviceClassParser:completionHandler:"))
}

func (v VZMacOSRestoreImage) _configurations() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_configurations"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanConfigurations reports whether the receiver responds to the private selector _configurations.
func (v VZMacOSRestoreImage) CanConfigurations() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_configurations"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Configurations is an exported wrapper for the private property _configurations.
func (v VZMacOSRestoreImage) Configurations() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_configurations")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_configurations"}
	}
	return v._configurations(), nil
}

// _fetchAvailableImages is a synchronous wrapper around [VZMacOSRestoreImage._fetchAvailableImagesWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (vc VZMacOSRestoreImageClass) _fetchAvailableImages(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	vc._fetchAvailableImagesWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _fetchLatestSupportedWithOptions is a synchronous wrapper around [VZMacOSRestoreImage._fetchLatestSupportedWithOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (vc VZMacOSRestoreImageClass) _fetchLatestSupportedWithOptions(ctx context.Context, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	vc._fetchLatestSupportedWithOptionsCompletionHandler(options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _loadCatalogWithOptions is a synchronous wrapper around [VZMacOSRestoreImage._loadCatalogWithOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (vc VZMacOSRestoreImageClass) _loadCatalogWithOptions(ctx context.Context, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	vc._loadCatalogWithOptionsCompletionHandler(options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _loadFileURLDeviceClassParser is a synchronous wrapper around [VZMacOSRestoreImage._loadFileURLDeviceClassParserCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (vc VZMacOSRestoreImageClass) _loadFileURLDeviceClassParser(ctx context.Context, url foundation.NSURL, parser objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	vc._loadFileURLDeviceClassParserCompletionHandler(url, parser, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
