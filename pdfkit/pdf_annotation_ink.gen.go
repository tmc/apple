// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationInk] class.
var (
	_PDFAnnotationInkClass     PDFAnnotationInkClass
	_PDFAnnotationInkClassOnce sync.Once
)

func getPDFAnnotationInkClass() PDFAnnotationInkClass {
	_PDFAnnotationInkClassOnce.Do(func() {
		_PDFAnnotationInkClass = PDFAnnotationInkClass{class: objc.GetClass("PDFAnnotationInk")}
	})
	return _PDFAnnotationInkClass
}

// GetPDFAnnotationInkClass returns the class object for PDFAnnotationInk.
func GetPDFAnnotationInkClass() PDFAnnotationInkClass {
	return getPDFAnnotationInkClass()
}

type PDFAnnotationInkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationInkClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationInkClass) Alloc() PDFAnnotationInk {
	rv := objc.Send[PDFAnnotationInk](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Overview
//
// A [PDFAnnotationInk] object displays one or more disjoint Bezier paths on a
// page. This is typically used to represent a freehand jotting or
// “scribble” of handwritten text.
//
// The [PDFBorder.LineWidth] and [PDFBorder.Style] properties of the
// annotation’s associated [PDFBorder] object determines the stroke
// thickness and style. The [PDFAnnotation.Color] property of the
// [PDFAnnotation] class determines the stroke color.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationInk
type PDFAnnotationInk struct {
	PDFAnnotation
}

// PDFAnnotationInkFromID constructs a [PDFAnnotationInk] from an objc.ID.
func PDFAnnotationInkFromID(id objc.ID) PDFAnnotationInk {
	return PDFAnnotationInk{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationInk adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationInk] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationInk
type IPDFAnnotationInk interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationInk) Init() PDFAnnotationInk {
	rv := objc.Send[PDFAnnotationInk](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationInk) Autorelease() PDFAnnotationInk {
	rv := objc.Send[PDFAnnotationInk](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationInk creates a new PDFAnnotationInk instance.
func NewPDFAnnotationInk() PDFAnnotationInk {
	class := getPDFAnnotationInkClass()
	rv := objc.Send[PDFAnnotationInk](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationInkWithBounds(bounds corefoundation.CGRect) PDFAnnotationInk {
	instance := getPDFAnnotationInkClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationInkFromID(rv)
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
func NewPDFAnnotationInkWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationInk {
	instance := getPDFAnnotationInkClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationInkFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationInkWithCoder(coder foundation.INSCoder) PDFAnnotationInk {
	instance := getPDFAnnotationInkClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationInkFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationInkWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationInk {
	instance := getPDFAnnotationInkClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationInkFromID(rv)
}
