// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationPopup] class.
var (
	_PDFAnnotationPopupClass     PDFAnnotationPopupClass
	_PDFAnnotationPopupClassOnce sync.Once
)

func getPDFAnnotationPopupClass() PDFAnnotationPopupClass {
	_PDFAnnotationPopupClassOnce.Do(func() {
		_PDFAnnotationPopupClass = PDFAnnotationPopupClass{class: objc.GetClass("PDFAnnotationPopup")}
	})
	return _PDFAnnotationPopupClass
}

// GetPDFAnnotationPopupClass returns the class object for PDFAnnotationPopup.
func GetPDFAnnotationPopupClass() PDFAnnotationPopupClass {
	return getPDFAnnotationPopupClass()
}

type PDFAnnotationPopupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationPopupClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationPopupClass) Alloc() PDFAnnotationPopup {
	rv := objc.Send[PDFAnnotationPopup](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// A [PDFAnnotationPopup] object provides user interactivity on a PDF page in
// the form of a pop-up menu.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationPopup
type PDFAnnotationPopup struct {
	PDFAnnotation
}

// PDFAnnotationPopupFromID constructs a [PDFAnnotationPopup] from an objc.ID.
//
// A [PDFAnnotationPopup] object provides user interactivity on a PDF page in
// the form of a pop-up menu.
func PDFAnnotationPopupFromID(id objc.ID) PDFAnnotationPopup {
	return PDFAnnotationPopup{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationPopup adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationPopup] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationPopup
type IPDFAnnotationPopup interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationPopup) Init() PDFAnnotationPopup {
	rv := objc.Send[PDFAnnotationPopup](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationPopup) Autorelease() PDFAnnotationPopup {
	rv := objc.Send[PDFAnnotationPopup](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationPopup creates a new PDFAnnotationPopup instance.
func NewPDFAnnotationPopup() PDFAnnotationPopup {
	class := getPDFAnnotationPopupClass()
	rv := objc.Send[PDFAnnotationPopup](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationPopupWithBounds(bounds corefoundation.CGRect) PDFAnnotationPopup {
	instance := getPDFAnnotationPopupClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationPopupFromID(rv)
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
func NewPDFAnnotationPopupWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationPopup {
	instance := getPDFAnnotationPopupClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationPopupFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationPopupWithCoder(coder foundation.INSCoder) PDFAnnotationPopup {
	instance := getPDFAnnotationPopupClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationPopupFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationPopupWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationPopup {
	instance := getPDFAnnotationPopupClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationPopupFromID(rv)
}
