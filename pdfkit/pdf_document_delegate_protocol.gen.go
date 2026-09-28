// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// The delegate for the [PDFDocument] object.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate
type PDFDocumentDelegate interface {
	objectivec.IObject
}

// PDFDocumentDelegateObject wraps an existing Objective-C object that conforms to the PDFDocumentDelegate protocol.
type PDFDocumentDelegateObject struct {
	objectivec.Object
}

func (o PDFDocumentDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// PDFDocumentDelegateObjectFromID constructs a [PDFDocumentDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func PDFDocumentDelegateObjectFromID(id objc.ID) PDFDocumentDelegateObject {
	return PDFDocumentDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Called when the [PDFDocumentDidUnlockNotification] notification is posted.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate/documentDidUnlock(_:)
func (o PDFDocumentDelegateObject) DocumentDidUnlock(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("documentDidUnlock:"), notification)
}

// Called for every match found during a find operation.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate/didMatchString(_:)
func (o PDFDocumentDelegateObject) DidMatchString(instance IPDFSelection) {
	objc.Send[struct{}](o.ID, objc.Sel("didMatchString:"), instance)
}

// Called when the [PDFDocumentDidBeginFindNotification] notification is
// posted.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate/documentDidBeginDocumentFind(_:)
func (o PDFDocumentDelegateObject) DocumentDidBeginDocumentFind(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("documentDidBeginDocumentFind:"), notification)
}

// Called when the [PDFDocumentDidBeginPageFindNotification] notification is
// posted.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate/documentDidBeginPageFind(_:)
func (o PDFDocumentDelegateObject) DocumentDidBeginPageFind(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("documentDidBeginPageFind:"), notification)
}

// Called when the [PDFDocumentDidEndFindNotification] notification is posted.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate/documentDidEndDocumentFind(_:)
func (o PDFDocumentDelegateObject) DocumentDidEndDocumentFind(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("documentDidEndDocumentFind:"), notification)
}

// Called when the [PDFDocumentDidEndPageFindNotification] notification is
// posted.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate/documentDidEndPageFind(_:)
func (o PDFDocumentDelegateObject) DocumentDidEndPageFind(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("documentDidEndPageFind:"), notification)
}

// Called when the [PDFDocumentDidFindMatchNotification] notification is
// posted.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate/documentDidFindMatch(_:)
func (o PDFDocumentDelegateObject) DocumentDidFindMatch(notification foundation.NSNotification) {
	objc.Send[struct{}](o.ID, objc.Sel("documentDidFindMatch:"), notification)
}

// Returns a [PDFPage] subclass for a page object.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate/classForPage()
func (o PDFDocumentDelegateObject) ClassForPage() objc.Class {
	rv := objc.Send[objc.Class](o.ID, objc.Sel("classForPage"))
	return rv
}

// Returns a [PDFAnnotation] subclass for a class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate/class(forAnnotationClass:)
func (o PDFDocumentDelegateObject) ClassForAnnotationClass(annotationClass objc.Class) objc.Class {
	rv := objc.Send[objc.Class](o.ID, objc.Sel("classForAnnotationClass:"), annotationClass)
	return rv
}

// Returns a [PDFAnnotation] subclass for an annotation type.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFDocumentDelegate/class(forAnnotationType:)
func (o PDFDocumentDelegateObject) ClassForAnnotationType(annotationType string) objc.Class {
	rv := objc.Send[objc.Class](o.ID, objc.Sel("classForAnnotationType:"), objc.String(annotationType))
	return rv
}

// PDFDocumentDelegateConfig holds optional typed callbacks for [PDFDocumentDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/pdfkit/pdfdocumentdelegate
type PDFDocumentDelegateConfig struct {

	// Managing Document Security
	// DocumentDidUnlock — Called when the [PDFDocumentDidUnlockNotification] notification is posted.
	DocumentDidUnlock func(notification foundation.NSNotification)

	// Getting Document Search Notifications
	// DidMatchString — Called for every match found during a find operation.
	DidMatchString func(instance PDFSelection)
	// DocumentDidBeginDocumentFind — Called when the [PDFDocumentDidBeginFindNotification] notification is posted.
	DocumentDidBeginDocumentFind func(notification foundation.NSNotification)
	// DocumentDidBeginPageFind — Called when the [PDFDocumentDidBeginPageFindNotification] notification is posted.
	DocumentDidBeginPageFind func(notification foundation.NSNotification)
	// DocumentDidEndDocumentFind — Called when the [PDFDocumentDidEndFindNotification] notification is posted.
	DocumentDidEndDocumentFind func(notification foundation.NSNotification)
	// DocumentDidEndPageFind — Called when the [PDFDocumentDidEndPageFindNotification] notification is posted.
	DocumentDidEndPageFind func(notification foundation.NSNotification)
	// DocumentDidFindMatch — Called when the [PDFDocumentDidFindMatchNotification] notification is posted.
	DocumentDidFindMatch func(notification foundation.NSNotification)

	// Wrapping Document Elements
	// ClassForPage — Returns a [PDFPage] subclass for a page object.
	ClassForPage func() objc.Class

	// Other Methods
	// ClassForAnnotationClass — Returns a [PDFAnnotation] subclass for a class.
	ClassForAnnotationClass func(annotationClass objc.Class) objc.Class
}

// NewPDFDocumentDelegate creates an Objective-C object implementing the [PDFDocumentDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [PDFDocumentDelegateObject] satisfies the [PDFDocumentDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/pdfkit/pdfdocumentdelegate
func NewPDFDocumentDelegate(config PDFDocumentDelegateConfig) PDFDocumentDelegateObject {
	instance, err := delegateClassPDFDocumentDelegate.New(&config, []bool{
		config.DocumentDidUnlock != nil,
		config.DidMatchString != nil,
		config.DocumentDidBeginDocumentFind != nil,
		config.DocumentDidBeginPageFind != nil,
		config.DocumentDidEndDocumentFind != nil,
		config.DocumentDidEndPageFind != nil,
		config.DocumentDidFindMatch != nil,
		config.ClassForPage != nil,
		config.ClassForAnnotationClass != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewPDFDocumentDelegate: %v", err))
	}
	return PDFDocumentDelegateObjectFromID(instance)
}

// delegateClassPDFDocumentDelegate holds the Objective-C classes behind
// [NewPDFDocumentDelegate]. Its methods are shared by every object and find the
// object's [PDFDocumentDelegateConfig] with [objc.DelegateConfig].
var delegateClassPDFDocumentDelegate = objc.NewDelegateClass("PDFDocumentDelegate",
	objc.DelegateMethod{
		Selector: "documentDidUnlock:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFDocumentDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DocumentDidUnlock == nil {
				return
			}
			fn := _delegateConfig.DocumentDidUnlock
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFDocumentDelegate", "documentDidUnlock:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "didMatchString:",
		Fn: func(self objc.ID, _cmd objc.SEL, instanceID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFDocumentDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidMatchString == nil {
				return
			}
			fn := _delegateConfig.DidMatchString
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFDocumentDelegate", "didMatchString:")
				}
			}()
			instance := PDFSelectionFromID(instanceID)
			fn(instance)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "documentDidBeginDocumentFind:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFDocumentDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DocumentDidBeginDocumentFind == nil {
				return
			}
			fn := _delegateConfig.DocumentDidBeginDocumentFind
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFDocumentDelegate", "documentDidBeginDocumentFind:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "documentDidBeginPageFind:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFDocumentDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DocumentDidBeginPageFind == nil {
				return
			}
			fn := _delegateConfig.DocumentDidBeginPageFind
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFDocumentDelegate", "documentDidBeginPageFind:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "documentDidEndDocumentFind:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFDocumentDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DocumentDidEndDocumentFind == nil {
				return
			}
			fn := _delegateConfig.DocumentDidEndDocumentFind
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFDocumentDelegate", "documentDidEndDocumentFind:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "documentDidEndPageFind:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFDocumentDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DocumentDidEndPageFind == nil {
				return
			}
			fn := _delegateConfig.DocumentDidEndPageFind
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFDocumentDelegate", "documentDidEndPageFind:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "documentDidFindMatch:",
		Fn: func(self objc.ID, _cmd objc.SEL, notificationID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFDocumentDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DocumentDidFindMatch == nil {
				return
			}
			fn := _delegateConfig.DocumentDidFindMatch
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFDocumentDelegate", "documentDidFindMatch:")
				}
			}()
			notification := foundation.NSNotificationFromID(notificationID)
			fn(notification)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "classForPage",
		Fn: func(self objc.ID, _cmd objc.SEL) (_delegateResult objc.Class) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFDocumentDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ClassForPage == nil {
				return
			}
			fn := _delegateConfig.ClassForPage
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFDocumentDelegate", "classForPage")
				}
			}()
			_delegateResult = fn()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "classForAnnotationClass:",
		Fn: func(self objc.ID, _cmd objc.SEL, annotationClass objc.Class) (_delegateResult objc.Class) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*PDFDocumentDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ClassForAnnotationClass == nil {
				return
			}
			fn := _delegateConfig.ClassForAnnotationClass
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("PDFDocumentDelegate", "classForAnnotationClass:")
				}
			}()
			_delegateResult = fn(annotationClass)
			_delegateDone = true
			return _delegateResult
		},
	},
)
