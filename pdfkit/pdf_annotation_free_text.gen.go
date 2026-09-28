// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationFreeText] class.
var (
	_PDFAnnotationFreeTextClass     PDFAnnotationFreeTextClass
	_PDFAnnotationFreeTextClassOnce sync.Once
)

func getPDFAnnotationFreeTextClass() PDFAnnotationFreeTextClass {
	_PDFAnnotationFreeTextClassOnce.Do(func() {
		_PDFAnnotationFreeTextClass = PDFAnnotationFreeTextClass{class: objc.GetClass("PDFAnnotationFreeText")}
	})
	return _PDFAnnotationFreeTextClass
}

// GetPDFAnnotationFreeTextClass returns the class object for PDFAnnotationFreeText.
func GetPDFAnnotationFreeTextClass() PDFAnnotationFreeTextClass {
	return getPDFAnnotationFreeTextClass()
}

type PDFAnnotationFreeTextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationFreeTextClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationFreeTextClass) Alloc() PDFAnnotationFreeText {
	rv := objc.Send[PDFAnnotationFreeText](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// A [PDFAnnotationFreeText] object displays text on a page.
//
// # Overview
//
// Unlike a [PDFAnnotationText] object, a [PDFAnnotationFreeText] object has
// no open or closed state; its text is always visible. The text annotation
// performed in Preview uses [PDFAnnotationFreeText].
//
// The [PDFAnnotation] class’s [PDFAnnotation.Contents] property lets you
// get and set the textual content for a [PDFAnnotationFreeText] object.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationFreeText
type PDFAnnotationFreeText struct {
	PDFAnnotation
}

// PDFAnnotationFreeTextFromID constructs a [PDFAnnotationFreeText] from an objc.ID.
//
// A [PDFAnnotationFreeText] object displays text on a page.
func PDFAnnotationFreeTextFromID(id objc.ID) PDFAnnotationFreeText {
	return PDFAnnotationFreeText{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationFreeText adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationFreeText] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationFreeText
type IPDFAnnotationFreeText interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationFreeText) Init() PDFAnnotationFreeText {
	rv := objc.Send[PDFAnnotationFreeText](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationFreeText) Autorelease() PDFAnnotationFreeText {
	rv := objc.Send[PDFAnnotationFreeText](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationFreeText creates a new PDFAnnotationFreeText instance.
func NewPDFAnnotationFreeText() PDFAnnotationFreeText {
	class := getPDFAnnotationFreeTextClass()
	rv := objc.Send[PDFAnnotationFreeText](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationFreeTextWithBounds(bounds corefoundation.CGRect) PDFAnnotationFreeText {
	instance := getPDFAnnotationFreeTextClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationFreeTextFromID(rv)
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
func NewPDFAnnotationFreeTextWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationFreeText {
	instance := getPDFAnnotationFreeTextClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationFreeTextFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationFreeTextWithCoder(coder foundation.INSCoder) PDFAnnotationFreeText {
	instance := getPDFAnnotationFreeTextClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationFreeTextFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationFreeTextWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationFreeText {
	instance := getPDFAnnotationFreeTextClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationFreeTextFromID(rv)
}
