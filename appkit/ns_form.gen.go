// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NSForm] class.
var (
	_NSFormClass     NSFormClass
	_NSFormClassOnce sync.Once
)

func getNSFormClass() NSFormClass {
	_NSFormClassOnce.Do(func() {
		_NSFormClass = NSFormClass{class: objc.GetClass("NSForm")}
	})
	return _NSFormClass
}

// GetNSFormClass returns the class object for NSForm.
func GetNSFormClass() NSFormClass {
	return getNSFormClass()
}

type NSFormClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSFormClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSFormClass) Alloc() NSForm {
	rv := objc.Send[NSForm](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An [NSForm] object is a vertical matrix of [NSFormCell] objects to
// implement the fields.
//
// See: https://developer.apple.com/documentation/AppKit/NSForm
type NSForm struct {
	NSMatrix
}

// NSFormFromID constructs a [NSForm] from an objc.ID.
//
// An [NSForm] object is a vertical matrix of [NSFormCell] objects to
// implement the fields.
func NSFormFromID(id objc.ID) NSForm {
	return NSForm{NSMatrix: NSMatrixFromID(id)}
}

// NOTE: NSForm adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSForm] class.
//
// See: https://developer.apple.com/documentation/AppKit/NSForm
type INSForm interface {
	INSMatrix
}

// Init initializes the instance.
func (f NSForm) Init() NSForm {
	rv := objc.Send[NSForm](f.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (f NSForm) Autorelease() NSForm {
	rv := objc.Send[NSForm](f.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSForm creates a new NSForm instance.
func NewNSForm() NSForm {
	class := getNSFormClass()
	rv := objc.Send[NSForm](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSForm] instead.
//
//go:fix inline
func NewForm() NSForm {
	return NewNSForm()
}

// Initializes a control with data in an unarchiver.
//
// See: https://developer.apple.com/documentation/AppKit/NSControl/init(coder:)
func NewNSFormWithCoder(coder foundation.INSCoder) NSForm {
	instance := getNSFormClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSFormFromID(rv)
}

// Deprecated: Use [NewNSFormWithCoder] instead.
//
//go:fix inline
func NewFormWithCoder(coder foundation.INSCoder) NSForm {
	return NewNSFormWithCoder(coder)
}

// Initializes a newly allocated matrix with the specified frame.
//
// frameRect: The frame with which to initialize the matrix.
//
// # Return Value
//
// The [NSMatrix], initialized with default parameters. The new [NSMatrix]
// contains no rows or columns. The default mode is [NSRadioModeMatrix]. The
// default cell class is [NSActionCell].
//
// # Discussion
//
// .
//
// See: https://developer.apple.com/documentation/AppKit/NSMatrix/init(frame:)
func NewNSFormWithFrame(frameRect corefoundation.CGRect) NSForm {
	instance := getNSFormClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frameRect)
	return NSFormFromID(rv)
}

// Deprecated: Use [NewNSFormWithFrame] instead.
//
//go:fix inline
func NewFormWithFrame(frameRect corefoundation.CGRect) NSForm {
	return NewNSFormWithFrame(frameRect)
}

// Initializes and returns a newly allocated matrix of the specified size
// using cells of the given class.
//
// frameRect: The matrix’s frame.
//
// mode: The tracking mode for the matrix; this can be one of the modes described in
// [NSMatrix.Mode].
//
// factoryId: The class to use for any cells that the matrix creates and uses. This can
// be obtained by sending a `class` message to the desired subclass of
// [NSCell].
//
// rowsHigh: The number of rows in the matrix.
//
// colsWide: The number of columns in the matrix.
//
// # Return Value
//
// The initialized instance of [NSMatrix].
//
// # Discussion
//
// This method is the designated initializer for matrices that add cells by
// creating instances of an [NSCell] subclass.
//
// See: https://developer.apple.com/documentation/AppKit/NSMatrix/init(frame:mode:cellClass:numberOfRows:numberOfColumns:)
//
// [NSMatrix.Mode]: https://developer.apple.com/documentation/AppKit/NSMatrix/Mode-swift.enum
func NewNSFormWithFrameModeCellClassNumberOfRowsNumberOfColumns(frameRect corefoundation.CGRect, mode NSMatrixMode, factoryId objc.Class, rowsHigh int, colsWide int) NSForm {
	instance := getNSFormClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrame:mode:cellClass:numberOfRows:numberOfColumns:"), frameRect, mode, factoryId, rowsHigh, colsWide)
	return NSFormFromID(rv)
}

// Deprecated: Use [NewNSFormWithFrameModeCellClassNumberOfRowsNumberOfColumns] instead.
//
//go:fix inline
func NewFormWithFrameModeCellClassNumberOfRowsNumberOfColumns(frameRect corefoundation.CGRect, mode NSMatrixMode, factoryId objc.Class, rowsHigh int, colsWide int) NSForm {
	return NewNSFormWithFrameModeCellClassNumberOfRowsNumberOfColumns(frameRect, mode, factoryId, rowsHigh, colsWide)
}

// Initializes and returns a newly allocated matrix of the specified size
// using the given cell as a prototype.
//
// frameRect: The matrix’s frame.
//
// mode: The tracking mode for the matrix; this can be one of the modes described in
// [NSMatrix.Mode].
//
// cell: An instance of a subclass of [NSCell], which the new matrix copies when it
// creates new cells.
//
// rowsHigh: The number of rows in the matrix.
//
// colsWide: The number of columns in the matrix.
//
// # Discussion
//
// This method is the designated initializer for matrices that add cells by
// copying an instance of an [NSCell] subclass.
//
// See: https://developer.apple.com/documentation/AppKit/NSMatrix/init(frame:mode:prototype:numberOfRows:numberOfColumns:)
//
// [NSMatrix.Mode]: https://developer.apple.com/documentation/AppKit/NSMatrix/Mode-swift.enum
func NewNSFormWithFrameModePrototypeNumberOfRowsNumberOfColumns(frameRect corefoundation.CGRect, mode NSMatrixMode, cell INSCell, rowsHigh int, colsWide int) NSForm {
	instance := getNSFormClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithFrame:mode:prototype:numberOfRows:numberOfColumns:"), frameRect, mode, cell, rowsHigh, colsWide)
	return NSFormFromID(rv)
}

// Deprecated: Use [NewNSFormWithFrameModePrototypeNumberOfRowsNumberOfColumns] instead.
//
//go:fix inline
func NewFormWithFrameModePrototypeNumberOfRowsNumberOfColumns(frameRect corefoundation.CGRect, mode NSMatrixMode, cell INSCell, rowsHigh int, colsWide int) NSForm {
	return NewNSFormWithFrameModePrototypeNumberOfRowsNumberOfColumns(frameRect, mode, cell, rowsHigh, colsWide)
}
