// Code generated from Apple documentation for PDFKit. DO NOT EDIT.

package pdfkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PDFAnnotationChoiceWidget] class.
var (
	_PDFAnnotationChoiceWidgetClass     PDFAnnotationChoiceWidgetClass
	_PDFAnnotationChoiceWidgetClassOnce sync.Once
)

func getPDFAnnotationChoiceWidgetClass() PDFAnnotationChoiceWidgetClass {
	_PDFAnnotationChoiceWidgetClassOnce.Do(func() {
		_PDFAnnotationChoiceWidgetClass = PDFAnnotationChoiceWidgetClass{class: objc.GetClass("PDFAnnotationChoiceWidget")}
	})
	return _PDFAnnotationChoiceWidgetClass
}

// GetPDFAnnotationChoiceWidgetClass returns the class object for PDFAnnotationChoiceWidget.
func GetPDFAnnotationChoiceWidgetClass() PDFAnnotationChoiceWidgetClass {
	return getPDFAnnotationChoiceWidgetClass()
}

type PDFAnnotationChoiceWidgetClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PDFAnnotationChoiceWidgetClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PDFAnnotationChoiceWidgetClass) Alloc() PDFAnnotationChoiceWidget {
	rv := objc.Send[PDFAnnotationChoiceWidget](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// A [PDFAnnotationChoiceWidget] object provides user interactivity on a page
// of a PDF document, in the form of pop-up menus and lists.
//
// # Overview
//
// [PDFAnnotationChoiceWidget] inherits general annotation behavior from the
// [PDFAnnotation] class. If you use a [PDFAnnotationChoiceWidget] object,
// your application must handle hit testing, unless you are simply using
// [PDFView] to display content. This is because [PDFView] automatically
// handles hit testing for you.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationChoiceWidget
type PDFAnnotationChoiceWidget struct {
	PDFAnnotation
}

// PDFAnnotationChoiceWidgetFromID constructs a [PDFAnnotationChoiceWidget] from an objc.ID.
//
// A [PDFAnnotationChoiceWidget] object provides user interactivity on a page
// of a PDF document, in the form of pop-up menus and lists.
func PDFAnnotationChoiceWidgetFromID(id objc.ID) PDFAnnotationChoiceWidget {
	return PDFAnnotationChoiceWidget{PDFAnnotation: PDFAnnotationFromID(id)}
}

// NOTE: PDFAnnotationChoiceWidget adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [PDFAnnotationChoiceWidget] class.
//
// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotationChoiceWidget
type IPDFAnnotationChoiceWidget interface {
	IPDFAnnotation
}

// Init initializes the instance.
func (p PDFAnnotationChoiceWidget) Init() PDFAnnotationChoiceWidget {
	rv := objc.Send[PDFAnnotationChoiceWidget](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PDFAnnotationChoiceWidget) Autorelease() PDFAnnotationChoiceWidget {
	rv := objc.Send[PDFAnnotationChoiceWidget](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPDFAnnotationChoiceWidget creates a new PDFAnnotationChoiceWidget instance.
func NewPDFAnnotationChoiceWidget() PDFAnnotationChoiceWidget {
	class := getPDFAnnotationChoiceWidgetClass()
	rv := objc.Send[PDFAnnotationChoiceWidget](objc.ID(class.class), objc.Sel("new"))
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
func NewPDFAnnotationChoiceWidgetWithBounds(bounds corefoundation.CGRect) PDFAnnotationChoiceWidget {
	instance := getPDFAnnotationChoiceWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:"), bounds)
	return PDFAnnotationChoiceWidgetFromID(rv)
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
func NewPDFAnnotationChoiceWidgetWithBoundsForTypeWithProperties(bounds corefoundation.CGRect, annotationType PDFAnnotationSubtype, properties foundation.INSDictionary) PDFAnnotationChoiceWidget {
	instance := getPDFAnnotationChoiceWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithBounds:forType:withProperties:"), bounds, annotationType, properties)
	return PDFAnnotationChoiceWidgetFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(coder:)
func NewPDFAnnotationChoiceWidgetWithCoder(coder foundation.INSCoder) PDFAnnotationChoiceWidget {
	instance := getPDFAnnotationChoiceWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PDFAnnotationChoiceWidgetFromID(rv)
}

// See: https://developer.apple.com/documentation/PDFKit/PDFAnnotation/init(dictionary:for:)
func NewPDFAnnotationChoiceWidgetWithDictionaryForPage(dictionary foundation.INSDictionary, page IPDFPage) PDFAnnotationChoiceWidget {
	instance := getPDFAnnotationChoiceWidgetClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDictionary:forPage:"), dictionary, page)
	return PDFAnnotationChoiceWidgetFromID(rv)
}
