// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationMarkup] class.
var (
	_PDFAnnotationMarkupClass     PDFAnnotationMarkupClass
	_PDFAnnotationMarkupClassOnce sync.Once
)

func getPDFAnnotationMarkupClass() PDFAnnotationMarkupClass {
	_PDFAnnotationMarkupClassOnce.Do(func() {
		_PDFAnnotationMarkupClass = PDFAnnotationMarkupClass{class: objc.GetClass("PDFAnnotationMarkup")}
	})
	return _PDFAnnotationMarkupClass
}

// GetPDFAnnotationMarkupClass returns the class object for PDFAnnotationMarkup.
func GetPDFAnnotationMarkupClass() PDFAnnotationMarkupClass {
	return getPDFAnnotationMarkupClass()
}

type PDFAnnotationMarkupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationMarkupClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationMarkupClass) Alloc() PDFAnnotationMarkup {
	rv := objc.Send[PDFAnnotationMarkup](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// A [PDFAnnotationMarkup] object appears as highlighting, underlining, or a
// strikethrough style applied to the text of a document.
//
// # Overview
//
// The [PDFBorder.LineWidth] and [PDFBorder.Style] properties of the
// annotation’s associated [PDFBorder] object determines the stroke
// thickness and style. The [PDFAnnotation.Color] property of the
// [PDFAnnotation] class determines the stroke color.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationMarkup
type PDFAnnotationMarkup struct {
	PDFAnnotation
}

// PDFAnnotationMarkupFromID constructs a [PDFAnnotationMarkup] from an objc.ID.
//
// A [PDFAnnotationMarkup] object appears as highlighting, underlining, or a
// strikethrough style applied to the text of a document.
func PDFAnnotationMarkupFromID(id objc.ID) PDFAnnotationMarkup {
	return PDFAnnotationMarkup{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationMarkup adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationMarkup] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationMarkup
type IPDFAnnotationMarkup interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationMarkup) Init() PDFAnnotationMarkup {
	rv := objc.Send[PDFAnnotationMarkup](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationMarkup) Autorelease() PDFAnnotationMarkup {
	rv := objc.Send[PDFAnnotationMarkup](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationMarkup creates a new PDFAnnotationMarkup instance.
func NewPDFAnnotationMarkup() PDFAnnotationMarkup {
	class := getPDFAnnotationMarkupClass()
	rv := objc.Send[PDFAnnotationMarkup](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationMarkupWithBounds(bounds corefoundation.CGRect) PDFAnnotationMarkup {
	instance := getPDFAnnotationMarkupClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationMarkupFromID(rv)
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
func NewPDFAnnotationMarkupWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationMarkup {
	instance := getPDFAnnotationMarkupClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationMarkupFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationMarkupWithCoder(coder foundation.INSCoder) PDFAnnotationMarkup {
	instance := getPDFAnnotationMarkupClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationMarkupFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationMarkupWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationMarkup {
	instance := getPDFAnnotationMarkupClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationMarkupFromID(rv)
}
