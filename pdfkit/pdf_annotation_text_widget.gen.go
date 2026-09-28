// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationTextWidget] class.
var (
	_PDFAnnotationTextWidgetClass     PDFAnnotationTextWidgetClass
	_PDFAnnotationTextWidgetClassOnce sync.Once
)

func getPDFAnnotationTextWidgetClass() PDFAnnotationTextWidgetClass {
	_PDFAnnotationTextWidgetClassOnce.Do(func() {
		_PDFAnnotationTextWidgetClass = PDFAnnotationTextWidgetClass{class: objc.GetClass("PDFAnnotationTextWidget")}
	})
	return _PDFAnnotationTextWidgetClass
}

// GetPDFAnnotationTextWidgetClass returns the class object for PDFAnnotationTextWidget.
func GetPDFAnnotationTextWidgetClass() PDFAnnotationTextWidgetClass {
	return getPDFAnnotationTextWidgetClass()
}

type PDFAnnotationTextWidgetClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationTextWidgetClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationTextWidgetClass) Alloc() PDFAnnotationTextWidget {
	rv := objc.Send[PDFAnnotationTextWidget](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// A [PDFAnnotationTextWidget] object allows you to manage the appearance and
// content of text fields.
//
// # Overview
//
// [PDFAnnotationTextWidget] objects support interactive forms in a PDF
// document. This object is comparable to an editable [NSTextField] in Cocoa
// or an edit text view in Carbon.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationTextWidget
type PDFAnnotationTextWidget struct {
	PDFAnnotation
}

// PDFAnnotationTextWidgetFromID constructs a [PDFAnnotationTextWidget] from an objc.ID.
//
// A [PDFAnnotationTextWidget] object allows you to manage the appearance and
// content of text fields.
func PDFAnnotationTextWidgetFromID(id objc.ID) PDFAnnotationTextWidget {
	return PDFAnnotationTextWidget{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationTextWidget adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationTextWidget] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationTextWidget
type IPDFAnnotationTextWidget interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationTextWidget) Init() PDFAnnotationTextWidget {
	rv := objc.Send[PDFAnnotationTextWidget](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationTextWidget) Autorelease() PDFAnnotationTextWidget {
	rv := objc.Send[PDFAnnotationTextWidget](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationTextWidget creates a new PDFAnnotationTextWidget instance.
func NewPDFAnnotationTextWidget() PDFAnnotationTextWidget {
	class := getPDFAnnotationTextWidgetClass()
	rv := objc.Send[PDFAnnotationTextWidget](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationTextWidgetWithBounds(bounds corefoundation.CGRect) PDFAnnotationTextWidget {
	instance := getPDFAnnotationTextWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationTextWidgetFromID(rv)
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
func NewPDFAnnotationTextWidgetWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationTextWidget {
	instance := getPDFAnnotationTextWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationTextWidgetFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationTextWidgetWithCoder(coder foundation.INSCoder) PDFAnnotationTextWidget {
	instance := getPDFAnnotationTextWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationTextWidgetFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationTextWidgetWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationTextWidget {
	instance := getPDFAnnotationTextWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationTextWidgetFromID(rv)
}
