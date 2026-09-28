// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationLink] class.
var (
	_PDFAnnotationLinkClass     PDFAnnotationLinkClass
	_PDFAnnotationLinkClassOnce sync.Once
)

func getPDFAnnotationLinkClass() PDFAnnotationLinkClass {
	_PDFAnnotationLinkClassOnce.Do(func() {
		_PDFAnnotationLinkClass = PDFAnnotationLinkClass{class: objc.GetClass("PDFAnnotationLink")}
	})
	return _PDFAnnotationLinkClass
}

// GetPDFAnnotationLinkClass returns the class object for PDFAnnotationLink.
func GetPDFAnnotationLinkClass() PDFAnnotationLinkClass {
	return getPDFAnnotationLinkClass()
}

type PDFAnnotationLinkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationLinkClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationLinkClass) Alloc() PDFAnnotationLink {
	rv := objc.Send[PDFAnnotationLink](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Overview
//
// A PDFAnnotationLink object represents either a hypertext link to another
// location in the document (specified as a PDFDestination object) or a URL.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationLink
type PDFAnnotationLink struct {
	PDFAnnotation
}

// PDFAnnotationLinkFromID constructs a [PDFAnnotationLink] from an objc.ID.
func PDFAnnotationLinkFromID(id objc.ID) PDFAnnotationLink {
	return PDFAnnotationLink{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationLink adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationLink] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationLink
type IPDFAnnotationLink interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationLink) Init() PDFAnnotationLink {
	rv := objc.Send[PDFAnnotationLink](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationLink) Autorelease() PDFAnnotationLink {
	rv := objc.Send[PDFAnnotationLink](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationLink creates a new PDFAnnotationLink instance.
func NewPDFAnnotationLink() PDFAnnotationLink {
	class := getPDFAnnotationLinkClass()
	rv := objc.Send[PDFAnnotationLink](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationLinkWithBounds(bounds corefoundation.CGRect) PDFAnnotationLink {
	instance := getPDFAnnotationLinkClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationLinkFromID(rv)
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
func NewPDFAnnotationLinkWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationLink {
	instance := getPDFAnnotationLinkClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationLinkFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationLinkWithCoder(coder foundation.INSCoder) PDFAnnotationLink {
	instance := getPDFAnnotationLinkClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationLinkFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationLinkWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationLink {
	instance := getPDFAnnotationLinkClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationLinkFromID(rv)
}
