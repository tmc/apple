// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationText] class.
var (
	_PDFAnnotationTextClass     PDFAnnotationTextClass
	_PDFAnnotationTextClassOnce sync.Once
)

func getPDFAnnotationTextClass() PDFAnnotationTextClass {
	_PDFAnnotationTextClassOnce.Do(func() {
		_PDFAnnotationTextClass = PDFAnnotationTextClass{class: objc.GetClass("PDFAnnotationText")}
	})
	return _PDFAnnotationTextClass
}

// GetPDFAnnotationTextClass returns the class object for PDFAnnotationText.
func GetPDFAnnotationTextClass() PDFAnnotationTextClass {
	return getPDFAnnotationTextClass()
}

type PDFAnnotationTextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationTextClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationTextClass) Alloc() PDFAnnotationText {
	rv := objc.Send[PDFAnnotationText](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// A [PDFAnnotationText] object displays as an icon (such as a “sticky
// note”) attached to a specified point in the PDF document.
//
// # Overview
//
// Each [PDFAnnotationText] object has a [PDFAnnotationPopup] object
// associated with it. In its closed state, the annotation appears as an icon.
// In its open state, it displays as a pop-up window containing the text of
// the note. Note that your application must do the work to put up a window
// containing the text in response to a [PDFViewAnnotationHitNotification].
// Currently, text annotations do not scale and rotate with the page.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationText
//
// [PDFViewAnnotationHitNotification]: https://developer.apple.com/documentation/PDFKit/PDFViewAnnotationHitNotification
type PDFAnnotationText struct {
	PDFAnnotation
}

// PDFAnnotationTextFromID constructs a [PDFAnnotationText] from an objc.ID.
//
// A [PDFAnnotationText] object displays as an icon (such as a “sticky
// note”) attached to a specified point in the PDF document.
func PDFAnnotationTextFromID(id objc.ID) PDFAnnotationText {
	return PDFAnnotationText{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationText adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationText] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationText
type IPDFAnnotationText interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationText) Init() PDFAnnotationText {
	rv := objc.Send[PDFAnnotationText](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationText) Autorelease() PDFAnnotationText {
	rv := objc.Send[PDFAnnotationText](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationText creates a new PDFAnnotationText instance.
func NewPDFAnnotationText() PDFAnnotationText {
	class := getPDFAnnotationTextClass()
	rv := objc.Send[PDFAnnotationText](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Creates a PDF annotation object.
//
// bounds: The bounding box of the annotation in page-space coordinates.
//
// # Return Value
//
// An initialized [PDFAnnotation] instance, or [NULL] if the object can’t
// initialize.
//
// # Discussion
//
// Subclasses of [PDFAnnotation] use this method to initialize annotation
// instances. Provide `bounds` in page-space coordinates. Invoking “ directly
// on a [PDFAnnotation] object creates an illegal [NULL] type.
//
// Page space is a 72 dpi coordinate system with the origin at the lower-left
// corner of the current page.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(bounds:)
func NewPDFAnnotationTextWithBounds(bounds corefoundation.CGRect) PDFAnnotationText {
	instance := getPDFAnnotationTextClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationTextFromID(rv)
}

// Creates a PDF annotation with the specified bounds, type, and optional
// properties.
//
// bounds: The bounding box of the annotation, in page-space coordinates.
//
// annotationType: The subtype of the annotation, such as text, link, or line.
//
// properties: A dictionary that contains properties of the annotation.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(bounds:forType:withProperties:)
func NewPDFAnnotationTextWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationText {
	instance := getPDFAnnotationTextClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationTextFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationTextWithCoder(coder foundation.INSCoder) PDFAnnotationText {
	instance := getPDFAnnotationTextClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationTextFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationTextWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationText {
	instance := getPDFAnnotationTextClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationTextFromID(rv)
}
