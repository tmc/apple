// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The delegate for the [PDFView] object.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFViewDelegate
type PDFViewDelegate interface {
	objectivec.IObject
}

// PDFViewDelegateObject wraps an existing Objective-C object that conforms to the PDFViewDelegate protocol.
type PDFViewDelegateObject struct {
	objectivec.Object
}

func (o PDFViewDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// PDFViewDelegateObjectFromID constructs a [PDFViewDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func PDFViewDelegateObjectFromID(id objc.ID) PDFViewDelegateObject {
	return PDFViewDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Performs a find operation.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFViewDelegate/pdfViewPerformFind(_:)
func (o PDFViewDelegateObject) PDFViewPerformFind(sender IPDFView) {
	objc.Send[struct{}](o.ID, objc.Sel("PDFViewPerformFind:"), sender)
}

// Performs a go-to operation.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFViewDelegate/pdfViewPerformGo(toPage:)
func (o PDFViewDelegateObject) PDFViewPerformGoToPage(sender IPDFView) {
	objc.Send[struct{}](o.ID, objc.Sel("PDFViewPerformGoToPage:"), sender)
}

// Prints the current document.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFViewDelegate/pdfViewPerformPrint(_:)
func (o PDFViewDelegateObject) PDFViewPerformPrint(sender IPDFView) {
	objc.Send[struct{}](o.ID, objc.Sel("PDFViewPerformPrint:"), sender)
}

// Opens a specified page.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFViewDelegate/pdfViewOpenPDF(_:forRemoteGoToAction:)
func (o PDFViewDelegateObject) PDFViewOpenPDFForRemoteGoToAction(sender IPDFView, action IPDFActionRemoteGoTo) {
	objc.Send[struct{}](o.ID, objc.Sel("PDFViewOpenPDF:forRemoteGoToAction:"), sender, action)
}

// Overrides changes to the scale factor.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFViewDelegate/pdfViewWillChangeScaleFactor(_:toScale:)
func (o PDFViewDelegateObject) PDFViewWillChangeScaleFactorToScale(sender IPDFView, scaler float64) float64 {
	rv := objc.Send[float64](o.ID, objc.Sel("PDFViewWillChangeScaleFactor:toScale:"), sender, scaler)
	return rv
}

// Handle clicks on URL links in a view.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFViewDelegate/pdfViewWillClick(onLink:with:)
func (o PDFViewDelegateObject) PDFViewWillClickOnLinkWithURL(sender IPDFView, url foundation.NSURL) {
	objc.Send[struct{}](o.ID, objc.Sel("PDFViewWillClickOnLink:withURL:"), sender, url)
}

// Overrides the job title used when the [PDFView] is printed.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFViewDelegate/pdfViewPrintJobTitle(_:)
func (o PDFViewDelegateObject) PDFViewPrintJobTitle(sender IPDFView) string {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("PDFViewPrintJobTitle:"), sender)
	return foundation.NSStringFromID(rv).String()
}

// See: https://developer.apple.com/documentation/PDFKit/PDFViewDelegate/pdfViewParentViewController()
func (o PDFViewDelegateObject) PDFViewParentViewController() objc.ID {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("PDFViewParentViewController"))
	return rv
}

// PDFViewDelegateConfig holds optional typed callbacks for [PDFViewDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/pdfkit/pdfviewdelegate
type PDFViewDelegateConfig struct {

	// Other Methods
	// PDFViewPerformFind — Performs a find operation.
	PDFViewPerformFind func(sender PDFView)
	// PDFViewPerformGoToPage — Performs a go-to operation.
	PDFViewPerformGoToPage func(sender PDFView)
	// PDFViewPerformPrint — Prints the current document.
	PDFViewPerformPrint func(sender PDFView)
	// PDFViewOpenPDFForRemoteGoToAction — Opens a specified page.
	PDFViewOpenPDFForRemoteGoToAction func(sender PDFView, action PDFActionRemoteGoTo)
	// PDFViewWillClickOnLinkWithURL — Handle clicks on URL links in a view.
	PDFViewWillClickOnLinkWithURL func(sender PDFView, url foundation.NSURL)
}

// NewPDFViewDelegate creates an Objective-C object implementing the [PDFViewDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [PDFViewDelegateObject] satisfies the [PDFViewDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/pdfkit/pdfviewdelegate
func NewPDFViewDelegate(config PDFViewDelegateConfig) PDFViewDelegateObject {
	instance, err := delegateClassPDFViewDelegate.New(&config, []bool{
		config.PDFViewPerformFind != nil,
		config.PDFViewPerformGoToPage != nil,
		config.PDFViewPerformPrint != nil,
		config.PDFViewOpenPDFForRemoteGoToAction != nil,
		config.PDFViewWillClickOnLinkWithURL != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewPDFViewDelegate: %v", err))
	}
	return PDFViewDelegateObjectFromID(instance)
}

// delegateClassPDFViewDelegate holds the Objective-C classes behind
// [NewPDFViewDelegate]. Its methods are shared by every object and find the
// object's [PDFViewDelegateConfig] with [objc.DelegateConfig].
var delegateClassPDFViewDelegate = objc.NewDelegateClass("PDFViewDelegate",
	objc.DelegateMethod{
		Selector: "PDFViewPerformFind:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PDFViewPerformFind == nil {
				return
			}
			fn := _delegateConfig.PDFViewPerformFind
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFViewDelegate", "PDFViewPerformFind:")
				}
			}()
			sender := PDFViewFromID(senderID)
			fn(sender)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "PDFViewPerformGoToPage:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PDFViewPerformGoToPage == nil {
				return
			}
			fn := _delegateConfig.PDFViewPerformGoToPage
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFViewDelegate", "PDFViewPerformGoToPage:")
				}
			}()
			sender := PDFViewFromID(senderID)
			fn(sender)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "PDFViewPerformPrint:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PDFViewPerformPrint == nil {
				return
			}
			fn := _delegateConfig.PDFViewPerformPrint
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFViewDelegate", "PDFViewPerformPrint:")
				}
			}()
			sender := PDFViewFromID(senderID)
			fn(sender)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "PDFViewOpenPDF:forRemoteGoToAction:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, actionID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PDFViewOpenPDFForRemoteGoToAction == nil {
				return
			}
			fn := _delegateConfig.PDFViewOpenPDFForRemoteGoToAction
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFViewDelegate", "PDFViewOpenPDF:forRemoteGoToAction:")
				}
			}()
			sender := PDFViewFromID(senderID)
			action := PDFActionRemoteGoToFromID(actionID)
			fn(sender, action)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "PDFViewWillClickOnLink:withURL:",
		Fn: func(self objc.ID, _cmd objc.SEL, senderID objc.ID, urlID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PDFViewWillClickOnLinkWithURL == nil {
				return
			}
			fn := _delegateConfig.PDFViewWillClickOnLinkWithURL
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFViewDelegate", "PDFViewWillClickOnLink:withURL:")
				}
			}()
			sender := PDFViewFromID(senderID)
			url := foundation.NSURLFromID(urlID)
			fn(sender, url)
			_delegateDone = true
		},
	},
)
