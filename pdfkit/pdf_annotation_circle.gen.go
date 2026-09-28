// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationCircle] class.
var (
	_PDFAnnotationCircleClass     PDFAnnotationCircleClass
	_PDFAnnotationCircleClassOnce sync.Once
)

func getPDFAnnotationCircleClass() PDFAnnotationCircleClass {
	_PDFAnnotationCircleClassOnce.Do(func() {
		_PDFAnnotationCircleClass = PDFAnnotationCircleClass{class: objc.GetClass("PDFAnnotationCircle")}
	})
	return _PDFAnnotationCircleClass
}

// GetPDFAnnotationCircleClass returns the class object for PDFAnnotationCircle.
func GetPDFAnnotationCircleClass() PDFAnnotationCircleClass {
	return getPDFAnnotationCircleClass()
}

type PDFAnnotationCircleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationCircleClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationCircleClass) Alloc() PDFAnnotationCircle {
	rv := objc.Send[PDFAnnotationCircle](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Overview
//
// A PDFAnnotationCircle object displays an ellipse on a page. Circle
// annotations are like square annotations (instances of the
// PDFAnnotationSquare class) apart from the shape.
//
// The [PDFBorder.LineWidth] and [PDFBorder.Style] properties of the
// annotation’s associated [PDFBorder] object determines the stroke
// thickness and style. The [PDFAnnotation.Color] property of the
// [PDFAnnotation] class determines the stroke color.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationCircle
type PDFAnnotationCircle struct {
	PDFAnnotation
}

// PDFAnnotationCircleFromID constructs a [PDFAnnotationCircle] from an objc.ID.
func PDFAnnotationCircleFromID(id objc.ID) PDFAnnotationCircle {
	return PDFAnnotationCircle{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationCircle adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationCircle] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationCircle
type IPDFAnnotationCircle interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationCircle) Init() PDFAnnotationCircle {
	rv := objc.Send[PDFAnnotationCircle](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationCircle) Autorelease() PDFAnnotationCircle {
	rv := objc.Send[PDFAnnotationCircle](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationCircle creates a new PDFAnnotationCircle instance.
func NewPDFAnnotationCircle() PDFAnnotationCircle {
	class := getPDFAnnotationCircleClass()
	rv := objc.Send[PDFAnnotationCircle](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationCircleWithBounds(bounds corefoundation.CGRect) PDFAnnotationCircle {
	instance := getPDFAnnotationCircleClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationCircleFromID(rv)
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
func NewPDFAnnotationCircleWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationCircle {
	instance := getPDFAnnotationCircleClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationCircleFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationCircleWithCoder(coder foundation.INSCoder) PDFAnnotationCircle {
	instance := getPDFAnnotationCircleClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationCircleFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationCircleWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationCircle {
	instance := getPDFAnnotationCircleClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationCircleFromID(rv)
}
