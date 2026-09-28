// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationStamp] class.
var (
	_PDFAnnotationStampClass     PDFAnnotationStampClass
	_PDFAnnotationStampClassOnce sync.Once
)

func getPDFAnnotationStampClass() PDFAnnotationStampClass {
	_PDFAnnotationStampClassOnce.Do(func() {
		_PDFAnnotationStampClass = PDFAnnotationStampClass{class: objc.GetClass("PDFAnnotationStamp")}
	})
	return _PDFAnnotationStampClass
}

// GetPDFAnnotationStampClass returns the class object for PDFAnnotationStamp.
func GetPDFAnnotationStampClass() PDFAnnotationStampClass {
	return getPDFAnnotationStampClass()
}

type PDFAnnotationStampClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationStampClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationStampClass) Alloc() PDFAnnotationStamp {
	rv := objc.Send[PDFAnnotationStamp](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// A [PDFAnnotationStamp] object allows you to display a word or phrase, such
// as “Confidential,” in a PDF page.
//
// # Overview
//
// A [PDFAnnotationStamp] object should have an appearance stream associated
// with it; otherwise, nothing useful is rendered.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationStamp
type PDFAnnotationStamp struct {
	PDFAnnotation
}

// PDFAnnotationStampFromID constructs a [PDFAnnotationStamp] from an objc.ID.
//
// A [PDFAnnotationStamp] object allows you to display a word or phrase, such
// as “Confidential,” in a PDF page.
func PDFAnnotationStampFromID(id objc.ID) PDFAnnotationStamp {
	return PDFAnnotationStamp{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationStamp adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationStamp] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationStamp
type IPDFAnnotationStamp interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationStamp) Init() PDFAnnotationStamp {
	rv := objc.Send[PDFAnnotationStamp](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationStamp) Autorelease() PDFAnnotationStamp {
	rv := objc.Send[PDFAnnotationStamp](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationStamp creates a new PDFAnnotationStamp instance.
func NewPDFAnnotationStamp() PDFAnnotationStamp {
	class := getPDFAnnotationStampClass()
	rv := objc.Send[PDFAnnotationStamp](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationStampWithBounds(bounds corefoundation.CGRect) PDFAnnotationStamp {
	instance := getPDFAnnotationStampClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationStampFromID(rv)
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
func NewPDFAnnotationStampWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationStamp {
	instance := getPDFAnnotationStampClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationStampFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationStampWithCoder(coder foundation.INSCoder) PDFAnnotationStamp {
	instance := getPDFAnnotationStampClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationStampFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationStampWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationStamp {
	instance := getPDFAnnotationStampClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationStampFromID(rv)
}
