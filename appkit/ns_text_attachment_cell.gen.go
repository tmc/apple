// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NSTextAttachmentCell] class.
var (
	_NSTextAttachmentCellClass     NSTextAttachmentCellClass
	_NSTextAttachmentCellClassOnce sync.Once
)

func getNSTextAttachmentCellClass() NSTextAttachmentCellClass {
	_NSTextAttachmentCellClassOnce.Do(func() {
		_NSTextAttachmentCellClass = NSTextAttachmentCellClass{class: objc.GetClass("NSTextAttachmentCell")}
	})
	return _NSTextAttachmentCellClass
}

// GetNSTextAttachmentCellClass returns the class object for NSTextAttachmentCell.
func GetNSTextAttachmentCellClass() NSTextAttachmentCellClass {
	return getNSTextAttachmentCellClass()
}

type NSTextAttachmentCellClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSTextAttachmentCellClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSTextAttachmentCellClass) Alloc() NSTextAttachmentCell {
	rv := objc.Send[NSTextAttachmentCell](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object that implements the functionality of the text attachment cell
// protocol.
//
// # Overview
//
// This specification describes only those methods whose implementations have
// features that are particular to this class. For a general discussion of the
// protocol’s methods, see [NSTextAttachmentCellProtocol].
//
// See: https://developer.apple.com/documentation/AppKit/NSTextAttachmentCell-swift.class
type NSTextAttachmentCell struct {
	NSCell
}

// NSTextAttachmentCellFromID constructs a [NSTextAttachmentCell] from an objc.ID.
//
// An object that implements the functionality of the text attachment cell
// protocol.
func NSTextAttachmentCellFromID(id objc.ID) NSTextAttachmentCell {
	return NSTextAttachmentCell{NSCell: NSCellFromID(id)}
}

// NOTE: NSTextAttachmentCell adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSTextAttachmentCell] class.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextAttachmentCell-swift.class
type INSTextAttachmentCell interface {
	INSCell

	// Returns the text attachment object that owns the cell.
	Attachment() INSTextAttachment
	// Returns the text position where you draw the attachment cell’s image, relative to the current point established in the glyph layout.
	CellBaselineOffset() corefoundation.CGPoint
	// Handles a mouse-down event on the image at the specified character position.
	TrackMouseInRectOfViewAtCharacterIndexUntilMouseUp(theEvent INSEvent, cellFrame corefoundation.CGRect, controlView INSView, charIndex uint, flag bool) bool
	// Returns a Boolean value that indicates whether the attachment handles mouse events occurring over its image.
	WantsToTrackMouse() bool
}

// Init initializes the instance.
func (t NSTextAttachmentCell) Init() NSTextAttachmentCell {
	rv := objc.Send[NSTextAttachmentCell](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t NSTextAttachmentCell) Autorelease() NSTextAttachmentCell {
	rv := objc.Send[NSTextAttachmentCell](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSTextAttachmentCell creates a new NSTextAttachmentCell instance.
func NewNSTextAttachmentCell() NSTextAttachmentCell {
	class := getNSTextAttachmentCellClass()
	rv := objc.Send[NSTextAttachmentCell](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSTextAttachmentCell] instead.
//
//go:fix inline
func NewTextAttachmentCell() NSTextAttachmentCell {
	return NewNSTextAttachmentCell()
}

// Returns an [NSCell] object initialized with the specified image and set to
// have the cell’s default menu.
//
// image: The image to use for the cell. If this parameter is `nil`, no image is set.
//
// # Return Value
//
// An initialized [NSCell] object, or `nil` if the cell could not be
// initialized.
//
// # Discussion
//
// This is one of four designated initializers you must implement when
// subclassing. See [NSCell] for the complete list.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/init(imageCell:)
func NewNSTextAttachmentCellImageCell(image INSImage) NSTextAttachmentCell {
	instance := getNSTextAttachmentCellClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initImageCell:"), image)
	return NSTextAttachmentCellFromID(rv)
}

// Deprecated: Use [NewNSTextAttachmentCellImageCell] instead.
//
//go:fix inline
func NewTextAttachmentCellImageCell(image INSImage) NSTextAttachmentCell {
	return NewNSTextAttachmentCellImageCell(image)
}

// Returns an NSCell object initialized with the specified string and set to
// have the cell’s default menu.
//
// string: The initial string to use for the cell.
//
// # Return Value
//
// An initialized [NSCell] object, or `nil` if the cell could not be
// initialized.
//
// # Discussion
//
// If no field editor (a shared [NSText] object) has been created for all
// [NSCell] objects, one is created.
//
// This is one of four designated initializers you must implement when
// subclassing. See [NSCell] for the complete list.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/init(textCell:)
func NewNSTextAttachmentCellTextCell(string_ string) NSTextAttachmentCell {
	instance := getNSTextAttachmentCellClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initTextCell:"), objc.String(string_))
	return NSTextAttachmentCellFromID(rv)
}

// Deprecated: Use [NewNSTextAttachmentCellTextCell] instead.
//
//go:fix inline
func NewTextAttachmentCellTextCell(string_ string) NSTextAttachmentCell {
	return NewNSTextAttachmentCellTextCell(string_)
}

// See: https://developer.apple.com/documentation/AppKit/NSCell/init(coder:)
func NewNSTextAttachmentCellWithCoder(coder foundation.INSCoder) NSTextAttachmentCell {
	instance := getNSTextAttachmentCellClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSTextAttachmentCellFromID(rv)
}

// Deprecated: Use [NewNSTextAttachmentCellWithCoder] instead.
//
//go:fix inline
func NewTextAttachmentCellWithCoder(coder foundation.INSCoder) NSTextAttachmentCell {
	return NewNSTextAttachmentCellWithCoder(coder)
}

// Returns the text attachment object that owns the cell.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextAttachmentCellProtocol/attachment
func (t NSTextAttachmentCell) Attachment() INSTextAttachment {
	rv := objc.Send[objc.ID](t.ID, objc.Sel("attachment"))
	return NSTextAttachmentFromID(rv)
}

// Returns the text position where you draw the attachment cell’s image,
// relative to the current point established in the glyph layout.
//
// # Discussion
//
// The image should be drawn so its lower-left corner lies on this point.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextAttachmentCellProtocol/cellBaselineOffset()
func (t NSTextAttachmentCell) CellBaselineOffset() corefoundation.CGPoint {
	rv := objc.Send[corefoundation.CGPoint](t.ID, objc.Sel("cellBaselineOffset"))
	return corefoundation.CGPoint(rv)
}

// Handles a mouse-down event on the image at the specified character
// position.
//
// theEvent: The mouse-down event.
//
// cellFrame: The region of an [NSTextView] in which to track further mouse events.
//
// controlView: The view that received the event. Typically, this view is an [NSTextView]
// object and is focused.
//
// charIndex: The position in the text at which the attachment appears.
//
// flag: A Boolean value that indicates whether to track the mouse until a mouse-up
// event occurs. If this parameter is false, stop tracking when a
// mouse-dragged event occurs outside of `cellFrame`.
//
// # Return Value
//
// true if the cell successfully finished tracking the mouse, or false if
// tracking was unsuccessful.
//
// # Discussion
//
// The [NSTextAttachmentCell] implementation of this method calls upon
// `aTextView`’s delegate to handle the event. If `theEvent` is a mouse-up
// event for a double click, the text attachment cell calls the
// [TextViewDoubleClickedOnCellInRectAtIndex] method of its delegate and
// returns true. Otherwise, depending on whether the user clicks or drags the
// cell, it sends the delegate a [TextViewClickedOnCellInRectAtIndex]: or a
// [TextViewDraggedCellInRectEventAtIndex] message and returns true. The
// [NSTextAttachmentCell] implementation returns false only if `flag` is false
// and the mouse is dragged outside of `cellFrame`. The delegate methods are
// invoked only if the delegate responds.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextAttachmentCellProtocol/trackMouse(with:in:of:atCharacterIndex:untilMouseUp:)
func (t NSTextAttachmentCell) TrackMouseInRectOfViewAtCharacterIndexUntilMouseUp(theEvent INSEvent, cellFrame corefoundation.CGRect, controlView INSView, charIndex uint, flag bool) bool {
	rv := objc.Send[bool](t.ID, objc.Sel("trackMouse:inRect:ofView:atCharacterIndex:untilMouseUp:"), theEvent, cellFrame, controlView, charIndex, flag)
	return rv
}

// Returns a Boolean value that indicates whether the attachment handles mouse
// events occurring over its image.
//
// # Discussion
//
// The default implementation of this method returns true. The [NSView]
// containing the cell should invoke this method before sending a
// [TrackMouseInRectOfViewUntilMouseUp] message.
//
// For an attachment in an attributed string, if the attachment cell returns
// false, its attachment character should be selected rather than the cell
// being asked to track the mouse. This results in the attachment icon
// behaving as any regular glyph in text.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextAttachmentCellProtocol/wantsToTrackMouse()
func (t NSTextAttachmentCell) WantsToTrackMouse() bool {
	rv := objc.Send[bool](t.ID, objc.Sel("wantsToTrackMouse"))
	return rv
}

// Protocol methods for NSTextAttachmentCellProtocol

// Returns the text attachment object that owns the cell.
//
// See: https://developer.apple.com/documentation/AppKit/NSTextAttachmentCellProtocol/attachment
func (o NSTextAttachmentCell) SetAttachment(value INSTextAttachment) {
	objc.Send[struct{}](o.ID, objc.Sel("setAttachment:"), value)
}
