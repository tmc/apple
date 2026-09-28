// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationLine] class.
var (
	_PDFAnnotationLineClass     PDFAnnotationLineClass
	_PDFAnnotationLineClassOnce sync.Once
)

func getPDFAnnotationLineClass() PDFAnnotationLineClass {
	_PDFAnnotationLineClassOnce.Do(func() {
		_PDFAnnotationLineClass = PDFAnnotationLineClass{class: objc.GetClass("PDFAnnotationLine")}
	})
	return _PDFAnnotationLineClass
}

// GetPDFAnnotationLineClass returns the class object for PDFAnnotationLine.
func GetPDFAnnotationLineClass() PDFAnnotationLineClass {
	return getPDFAnnotationLineClass()
}

type PDFAnnotationLineClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationLineClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationLineClass) Alloc() PDFAnnotationLine {
	rv := objc.Send[PDFAnnotationLine](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// A [PDFAnnotationLine] object displays a single line on a page.
//
// # Overview
//
// The [PDFBorder.LineWidth] and [PDFBorder.Style] properties of the
// annotation’s associated [PDFBorder] object determines the stroke
// thickness and style. The [PDFAnnotation.Color] property of the
// [PDFAnnotation] class determines the stroke color.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationLine
type PDFAnnotationLine struct {
	PDFAnnotation
}

// PDFAnnotationLineFromID constructs a [PDFAnnotationLine] from an objc.ID.
//
// A [PDFAnnotationLine] object displays a single line on a page.
func PDFAnnotationLineFromID(id objc.ID) PDFAnnotationLine {
	return PDFAnnotationLine{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationLine adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationLine] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationLine
type IPDFAnnotationLine interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationLine) Init() PDFAnnotationLine {
	rv := objc.Send[PDFAnnotationLine](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationLine) Autorelease() PDFAnnotationLine {
	rv := objc.Send[PDFAnnotationLine](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationLine creates a new PDFAnnotationLine instance.
func NewPDFAnnotationLine() PDFAnnotationLine {
	class := getPDFAnnotationLineClass()
	rv := objc.Send[PDFAnnotationLine](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationLineWithBounds(bounds corefoundation.CGRect) PDFAnnotationLine {
	instance := getPDFAnnotationLineClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationLineFromID(rv)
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
func NewPDFAnnotationLineWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationLine {
	instance := getPDFAnnotationLineClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationLineFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationLineWithCoder(coder foundation.INSCoder) PDFAnnotationLine {
	instance := getPDFAnnotationLineClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationLineFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationLineWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationLine {
	instance := getPDFAnnotationLineClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationLineFromID(rv)
}
