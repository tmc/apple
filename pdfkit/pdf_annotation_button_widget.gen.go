// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationButtonWidget] class.
var (
	_PDFAnnotationButtonWidgetClass     PDFAnnotationButtonWidgetClass
	_PDFAnnotationButtonWidgetClassOnce sync.Once
)

func getPDFAnnotationButtonWidgetClass() PDFAnnotationButtonWidgetClass {
	_PDFAnnotationButtonWidgetClassOnce.Do(func() {
		_PDFAnnotationButtonWidgetClass = PDFAnnotationButtonWidgetClass{class: objc.GetClass("PDFAnnotationButtonWidget")}
	})
	return _PDFAnnotationButtonWidgetClass
}

// GetPDFAnnotationButtonWidgetClass returns the class object for PDFAnnotationButtonWidget.
func GetPDFAnnotationButtonWidgetClass() PDFAnnotationButtonWidgetClass {
	return getPDFAnnotationButtonWidgetClass()
}

type PDFAnnotationButtonWidgetClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationButtonWidgetClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationButtonWidgetClass) Alloc() PDFAnnotationButtonWidget {
	rv := objc.Send[PDFAnnotationButtonWidget](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// A [PDFAnnotationButtonWidget] object provides user interactivity on a page
// of a PDF document. There are three types of buttons available: push button,
// radio button, and checkbox.
//
// # Overview
//
// [PDFAnnotationButtonWidget] inherits general annotation behavior from the
// [PDFAnnotation] class. If you use a [PDFAnnotationButtonWidget] object,
// your application must handle hit testing, unless you are simply using
// [PDFView] to display content. This is because [PDFView] automatically
// handles hit testing for you.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationButtonWidget
type PDFAnnotationButtonWidget struct {
	PDFAnnotation
}

// PDFAnnotationButtonWidgetFromID constructs a [PDFAnnotationButtonWidget] from an objc.ID.
//
// A [PDFAnnotationButtonWidget] object provides user interactivity on a page
// of a PDF document. There are three types of buttons available: push button,
// radio button, and checkbox.
func PDFAnnotationButtonWidgetFromID(id objc.ID) PDFAnnotationButtonWidget {
	return PDFAnnotationButtonWidget{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationButtonWidget adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationButtonWidget] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationButtonWidget
type IPDFAnnotationButtonWidget interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationButtonWidget) Init() PDFAnnotationButtonWidget {
	rv := objc.Send[PDFAnnotationButtonWidget](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationButtonWidget) Autorelease() PDFAnnotationButtonWidget {
	rv := objc.Send[PDFAnnotationButtonWidget](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationButtonWidget creates a new PDFAnnotationButtonWidget instance.
func NewPDFAnnotationButtonWidget() PDFAnnotationButtonWidget {
	class := getPDFAnnotationButtonWidgetClass()
	rv := objc.Send[PDFAnnotationButtonWidget](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationButtonWidgetWithBounds(bounds corefoundation.CGRect) PDFAnnotationButtonWidget {
	instance := getPDFAnnotationButtonWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationButtonWidgetFromID(rv)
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
func NewPDFAnnotationButtonWidgetWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationButtonWidget {
	instance := getPDFAnnotationButtonWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationButtonWidgetFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationButtonWidgetWithCoder(coder foundation.INSCoder) PDFAnnotationButtonWidget {
	instance := getPDFAnnotationButtonWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationButtonWidgetFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationButtonWidgetWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationButtonWidget {
	instance := getPDFAnnotationButtonWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationButtonWidgetFromID(rv)
}
