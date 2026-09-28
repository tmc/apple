// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationSquare] class.
var (
	_PDFAnnotationSquareClass     PDFAnnotationSquareClass
	_PDFAnnotationSquareClassOnce sync.Once
)

func getPDFAnnotationSquareClass() PDFAnnotationSquareClass {
	_PDFAnnotationSquareClassOnce.Do(func() {
		_PDFAnnotationSquareClass = PDFAnnotationSquareClass{class: objc.GetClass("PDFAnnotationSquare")}
	})
	return _PDFAnnotationSquareClass
}

// GetPDFAnnotationSquareClass returns the class object for PDFAnnotationSquare.
func GetPDFAnnotationSquareClass() PDFAnnotationSquareClass {
	return getPDFAnnotationSquareClass()
}

type PDFAnnotationSquareClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationSquareClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationSquareClass) Alloc() PDFAnnotationSquare {
	rv := objc.Send[PDFAnnotationSquare](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// A rectangle annotation on a page.
//
// # Overview
//
// The [PDFBorder.LineWidth] and [PDFBorder.Style] properties of the
// annotation’s associated [PDFBorder] object determines the stroke
// thickness and style. The [PDFAnnotation.Color] property of the
// [PDFAnnotation] class determines the stroke color.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationSquare
type PDFAnnotationSquare struct {
	PDFAnnotation
}

// PDFAnnotationSquareFromID constructs a [PDFAnnotationSquare] from an objc.ID.
//
// A rectangle annotation on a page.
func PDFAnnotationSquareFromID(id objc.ID) PDFAnnotationSquare {
	return PDFAnnotationSquare{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationSquare adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationSquare] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationSquare
type IPDFAnnotationSquare interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationSquare) Init() PDFAnnotationSquare {
	rv := objc.Send[PDFAnnotationSquare](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationSquare) Autorelease() PDFAnnotationSquare {
	rv := objc.Send[PDFAnnotationSquare](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationSquare creates a new PDFAnnotationSquare instance.
func NewPDFAnnotationSquare() PDFAnnotationSquare {
	class := getPDFAnnotationSquareClass()
	rv := objc.Send[PDFAnnotationSquare](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationSquareWithBounds(bounds corefoundation.CGRect) PDFAnnotationSquare {
	instance := getPDFAnnotationSquareClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationSquareFromID(rv)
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
func NewPDFAnnotationSquareWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationSquare {
	instance := getPDFAnnotationSquareClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationSquareFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationSquareWithCoder(coder foundation.INSCoder) PDFAnnotationSquare {
	instance := getPDFAnnotationSquareClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationSquareFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationSquareWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationSquare {
	instance := getPDFAnnotationSquareClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationSquareFromID(rv)
}
