// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSCell] class.
var (
	_NSCellClass     NSCellClass
	_NSCellClassOnce sync.Once
)

func getNSCellClass() NSCellClass {
	_NSCellClassOnce.Do(func() {
		_NSCellClass = NSCellClass{class: objc.GetClass("NSCell")}
	})
	return _NSCellClass
}

// GetNSCellClass returns the class object for NSCell.
func GetNSCellClass() NSCellClass {
	return getNSCellClass()
}

type NSCellClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSCellClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSCellClass) Alloc() NSCell {
	rv := objc.Send[NSCell](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A mechanism for displaying text or images in a view object without the
// overhead of a full [NSView] subclass.
//
// # Overview
//
// Cells are used by most of the [NSControl] classes to implement their
// internal workings.
//
// # Designated Initializers
//
// When subclassing [NSCell] you must implement all of the designated
// initializers. Those methods include [NSTokenFieldCell.Init],
// [NSTextAttachmentCell.InitWithCoder], [NSTextAttachmentCell.InitTextCell],
// and [NSTokenFieldCell.InitImageCell].
//
// # Initializing a Cell
//
//   - [NSCell.InitImageCell]: Returns an [NSCell] object initialized with the specified image and set to have the cell’s default menu.
//   - [NSCell.InitTextCell]: Returns an NSCell object initialized with the specified string and set to have the cell’s default menu.
//
// # Managing Cell Values
//
//   - [NSCell.ObjectValue]: The cell’s value as an Objective-C object.
//   - [NSCell.SetObjectValue]
//   - [NSCell.HasValidObjectValue]: A Boolean value that indicates whether the cell has a valid object value.
//   - [NSCell.IntValue]: The cell’s value as an integer.
//   - [NSCell.SetIntValue]
//   - [NSCell.IntegerValue]: The cell’s value as an integer value.
//   - [NSCell.SetIntegerValue]
//   - [NSCell.StringValue]: The cell’s value as a string.
//   - [NSCell.SetStringValue]
//   - [NSCell.DoubleValue]: The cell’s value as a double-precision floating-point number.
//   - [NSCell.SetDoubleValue]
//   - [NSCell.FloatValue]: The cell’s value as a single-precision floating-point number.
//   - [NSCell.SetFloatValue]
//
// # Managing Cell Attributes
//
//   - [NSCell.SetCellAttributeTo]: Sets the value for the specified cell attribute.
//   - [NSCell.CellAttribute]: Returns the value for the specified cell attribute.
//   - [NSCell.Type]: The type of the cell.
//   - [NSCell.SetType]
//   - [NSCell.IsEnabled]: A Boolean value indicating whether the cell is currently enabled.
//   - [NSCell.SetEnabled]
//   - [NSCell.AllowsUndo]: A Boolean value indicating whether the cell assumes responsibility for undo operations.
//   - [NSCell.SetAllowsUndo]
//
// # Managing Display Attributes
//
//   - [NSCell.IsBezeled]: A Boolean value indicating whether the cell has a bezeled border.
//   - [NSCell.SetBezeled]
//   - [NSCell.IsBordered]: A Boolean value indicating whether the cell draws itself outlined with a plain border.
//   - [NSCell.SetBordered]
//   - [NSCell.IsOpaque]: A Boolean value indicating whether the cell is completely opaque.
//   - [NSCell.ControlTint]: The cell’s control tint.
//   - [NSCell.SetControlTint]
//   - [NSCell.BackgroundStyle]: The cell’s background style.
//   - [NSCell.SetBackgroundStyle]
//   - [NSCell.InteriorBackgroundStyle]: The cell’s interior background style.
//
// # Managing Cell State
//
//   - [NSCell.AllowsMixedState]: A Boolean value indicating whether the cell supports three states instead of two.
//   - [NSCell.SetAllowsMixedState]
//   - [NSCell.NextState]: The cell’s next state.
//   - [NSCell.SetNextState]: Changes cell’s state to the next value in the sequence.
//   - [NSCell.State]: The cell’s current state.
//   - [NSCell.SetState]
//
// # Modifying Textual Attributes
//
//   - [NSCell.IsEditable]: A Boolean value indicating whether the cell is editable.
//   - [NSCell.SetEditable]
//   - [NSCell.IsSelectable]: A Boolean value indicating whether the cell’s text can be selected.
//   - [NSCell.SetSelectable]
//   - [NSCell.IsScrollable]: A Boolean value indicating whether excess text scrolls past the cell’s bounds.
//   - [NSCell.SetScrollable]
//   - [NSCell.Alignment]: The alignment of the cell’s text.
//   - [NSCell.SetAlignment]
//   - [NSCell.Font]: The font that the cell uses to display text.
//   - [NSCell.SetFont]
//   - [NSCell.LineBreakMode]: The line break mode to use when drawing text in the cell.
//   - [NSCell.SetLineBreakMode]
//   - [NSCell.TruncatesLastVisibleLine]: A Boolean value indicating whether the cell truncates text that does not fit within the cell’s bounds.
//   - [NSCell.SetTruncatesLastVisibleLine]
//   - [NSCell.Wraps]: A Boolean value indicating whether the cell wraps text whose length that exceeds the cell’s frame.
//   - [NSCell.SetWraps]
//   - [NSCell.BaseWritingDirection]: The initial writing direction used to determine the actual writing direction for text.
//   - [NSCell.SetBaseWritingDirection]
//   - [NSCell.AttributedStringValue]: The cell’s value as an attributed string.
//   - [NSCell.SetAttributedStringValue]
//   - [NSCell.AllowsEditingTextAttributes]: A Boolean value indicating whether the cell allows the editing of its content’s text attributes by the user.
//   - [NSCell.SetAllowsEditingTextAttributes]
//   - [NSCell.ImportsGraphics]: A Boolean value indicating whether the cell supports the importation of images into its text.
//   - [NSCell.SetImportsGraphics]
//   - [NSCell.SetUpFieldEditorAttributes]: Configures the textual and background attributes of the receiver’s field editor.
//   - [NSCell.Title]: The cell’s title text.
//   - [NSCell.SetTitle]
//
// # Managing the Target and Action
//
//   - [NSCell.Action]: The action performed by the cell.
//   - [NSCell.SetAction]
//   - [NSCell.Target]: The object that receives the cell’s action messages.
//   - [NSCell.SetTarget]
//   - [NSCell.IsContinuous]: A Boolean value indicating whether the cell sends its action message continuously during mouse tracking.
//   - [NSCell.SetContinuous]
//   - [NSCell.SendActionOn]: Sets the conditions on which the receiver sends action messages to its target.
//
// # Managing the Image
//
//   - [NSCell.Image]: The image displayed by the cell, if any.
//   - [NSCell.SetImage]
//
// # Managing the Tag
//
//   - [NSCell.Tag]: A tag for identifying the cell.
//   - [NSCell.SetTag]
//
// # Formatting and Validating Data
//
//   - [NSCell.Formatter]: The cell’s formatter object.
//   - [NSCell.SetFormatter]
//
// # Managing Menus
//
//   - [NSCell.Menu]: The cell’s contextual menu.
//   - [NSCell.SetMenu]
//   - [NSCell.MenuForEventInRectOfView]: Returns the menu associated with the cell and related to the specified event and frame.
//
// # Comparing Cells
//
//   - [NSCell.Compare]: Compares the string values of the receiver another cell, disregarding case.
//
// # Respond to Keyboard Events
//
//   - [NSCell.AcceptsFirstResponder]: A Boolean value indicating whether the cell accepts first responder status.
//   - [NSCell.ShowsFirstResponder]: A Boolean value indicating whether the cell provides a visual indication that it is the first responder.
//   - [NSCell.SetShowsFirstResponder]
//   - [NSCell.RefusesFirstResponder]: A Boolean value indicating whether the cell refuses the first responder status.
//   - [NSCell.SetRefusesFirstResponder]
//   - [NSCell.PerformClick]: Simulates a single mouse click on the receiver.
//
// # Deriving Values
//
//   - [NSCell.TakeObjectValueFrom]: Sets the value of the receiver’s cell to the object value obtained from the specified object.
//   - [NSCell.TakeIntegerValueFrom]: Sets the value of the receiver’s cell to an integer value obtained from the specified object.
//   - [NSCell.TakeIntValueFrom]: Sets the value of the receiver’s cell to an integer value obtained from the specified object.
//   - [NSCell.TakeStringValueFrom]: Sets the value of the receiver’s cell to the string value obtained from the specified object.
//   - [NSCell.TakeDoubleValueFrom]: Sets the value of the receiver’s cell to a double-precision floating-point value obtained from the specified object.
//   - [NSCell.TakeFloatValueFrom]: Sets the value of the receiver’s cell to a single-precision floating-point value obtained from the specified object.
//
// # Representing an Object
//
//   - [NSCell.RepresentedObject]: The object represented by the cell.
//   - [NSCell.SetRepresentedObject]
//
// # Tracking the Mouse
//
//   - [NSCell.TrackMouseInRectOfViewUntilMouseUp]: Initiates the mouse tracking behavior in a cell.
//   - [NSCell.StartTrackingAtInView]: Begins tracking mouse events within the receiver.
//   - [NSCell.ContinueTrackingAtInView]: Returns a Boolean value that indicates whether mouse tracking should continue in the receiving cell.
//   - [NSCell.StopTrackingAtInViewMouseIsUp]: Stops tracking mouse events within the receiver.
//   - [NSCell.MouseDownFlags]: The modifier flags for the last (left) mouse-down event.
//   - [NSCell.GetPeriodicDelayInterval]: Returns the initial delay and repeat values for continuous sending of action messages to target objects.
//
// # Hit Testing
//
//   - [NSCell.HitTestForEventInRectOfView]: Returns hit testing information for the receiver.
//
// # Managing the Cursor
//
//   - [NSCell.ResetCursorRectInView]: Sets the receiver to show the I-beam cursor while it tracks the mouse.
//
// # Handling Keyboard Alternatives
//
//   - [NSCell.KeyEquivalent]: The key equivalent associated with clicking the cell.
//
// # Dragging Cells
//
//   - [NSCell.DraggingImageComponentsWithFrameInView]: Generates dragging image components with the specified frame in the view.
//
// # Managing Focus Rings
//
//   - [NSCell.DrawFocusRingMaskWithFrameInView]: Draws the focus ring for the control.
//   - [NSCell.FocusRingMaskBoundsForFrameInView]: Returns the bounds of the focus ring mask.
//   - [NSCell.FocusRingType]: The type of focus ring to use with the associated view.
//   - [NSCell.SetFocusRingType]
//
// # Determining Cell Size
//
//   - [NSCell.CalcDrawInfo]: Recalculates the cell geometry.
//   - [NSCell.CellSize]: The minimum size needed to display the cell.
//   - [NSCell.CellSizeForBounds]: Returns the minimum size needed to display the receiver, constraining it to the specified rectangle.
//   - [NSCell.DrawingRectForBounds]: Returns the rectangle within which the receiver draws itself
//   - [NSCell.ImageRectForBounds]: Returns the rectangle in which the receiver draws its image.
//   - [NSCell.TitleRectForBounds]: Returns the rectangle in which the receiver draws its title text.
//   - [NSCell.ControlSize]: The size of the cell.
//   - [NSCell.SetControlSize]
//
// # Drawing and Highlighting
//
//   - [NSCell.DrawWithFrameInView]: Draws the receiver’s border and then draws the interior of the cell.
//   - [NSCell.HighlightColorWithFrameInView]: Returns the color the receiver uses when drawing the selection highlight.
//   - [NSCell.DrawInteriorWithFrameInView]: Draws the interior portion of the receiver, which includes the image or text portion but does not include the border.
//   - [NSCell.ControlView]: The view associated with the cell.
//   - [NSCell.SetControlView]
//   - [NSCell.HighlightWithFrameInView]: Redraws the receiver with the specified highlight setting.
//   - [NSCell.IsHighlighted]: A Boolean value indicating whether the cell has a highlighted appearance.
//   - [NSCell.SetHighlighted]
//
// # Editing and Selecting Text
//
//   - [NSCell.EditWithFrameInViewEditorDelegateEvent]: Begins editing of the receiver’s text using the specified field editor.
//   - [NSCell.SelectWithFrameInViewEditorDelegateStartLength]: Selects the specified text range in the cell’s field editor.
//   - [NSCell.SendsActionOnEndEditing]: A Boolean value indicating whether the cell’s control object sends its action message when the user finishes editing the cell’s text.
//   - [NSCell.SetSendsActionOnEndEditing]
//   - [NSCell.EndEditing]: Ends the editing of text in the receiver using the specified field editor.
//   - [NSCell.WantsNotificationForMarkedText]: A Boolean value indicating whether the cell’s field editor should post text change notifications.
//   - [NSCell.FieldEditorForView]: Returns a custom field editor for editing in the view.
//   - [NSCell.UsesSingleLineMode]: A Boolean value indicating whether the cell restricts layout and rendering of text to a single line.
//   - [NSCell.SetUsesSingleLineMode]
//
// # Managing Expansion Frames
//
//   - [NSCell.ExpansionFrameWithFrameInView]: Returns the expansion cell frame for the receiver.
//   - [NSCell.DrawWithExpansionFrameInView]: Instructs the receiver to draw in an expansion frame.
//
// # User Interface Layout Direction
//
//   - [NSCell.UserInterfaceLayoutDirection]: The layout direction of the user interface.
//   - [NSCell.SetUserInterfaceLayoutDirection]
//
// # Initializers
//
//   - [NSCell.InitWithCoder]
//
// See: https://developer.apple.com/documentation/AppKit/NSCell
type NSCell struct {
	objectivec.Object
}

// NSCellFromID constructs a [NSCell] from an objc.ID.
//
// A mechanism for displaying text or images in a view object without the
// overhead of a full [NSView] subclass.
func NSCellFromID(id objc.ID) NSCell {
	return NSCell{objectivec.Object{ID: id}}
}

// NOTE: NSCell adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSCell] class.
//
// # Initializing a Cell
//
//   - [INSCell.InitImageCell]: Returns an [NSCell] object initialized with the specified image and set to have the cell’s default menu.
//   - [INSCell.InitTextCell]: Returns an NSCell object initialized with the specified string and set to have the cell’s default menu.
//
// # Managing Cell Values
//
//   - [INSCell.ObjectValue]: The cell’s value as an Objective-C object.
//   - [INSCell.SetObjectValue]
//   - [INSCell.HasValidObjectValue]: A Boolean value that indicates whether the cell has a valid object value.
//   - [INSCell.IntValue]: The cell’s value as an integer.
//   - [INSCell.SetIntValue]
//   - [INSCell.IntegerValue]: The cell’s value as an integer value.
//   - [INSCell.SetIntegerValue]
//   - [INSCell.StringValue]: The cell’s value as a string.
//   - [INSCell.SetStringValue]
//   - [INSCell.DoubleValue]: The cell’s value as a double-precision floating-point number.
//   - [INSCell.SetDoubleValue]
//   - [INSCell.FloatValue]: The cell’s value as a single-precision floating-point number.
//   - [INSCell.SetFloatValue]
//
// # Managing Cell Attributes
//
//   - [INSCell.SetCellAttributeTo]: Sets the value for the specified cell attribute.
//   - [INSCell.CellAttribute]: Returns the value for the specified cell attribute.
//   - [INSCell.Type]: The type of the cell.
//   - [INSCell.SetType]
//   - [INSCell.IsEnabled]: A Boolean value indicating whether the cell is currently enabled.
//   - [INSCell.SetEnabled]
//   - [INSCell.AllowsUndo]: A Boolean value indicating whether the cell assumes responsibility for undo operations.
//   - [INSCell.SetAllowsUndo]
//
// # Managing Display Attributes
//
//   - [INSCell.IsBezeled]: A Boolean value indicating whether the cell has a bezeled border.
//   - [INSCell.SetBezeled]
//   - [INSCell.IsBordered]: A Boolean value indicating whether the cell draws itself outlined with a plain border.
//   - [INSCell.SetBordered]
//   - [INSCell.IsOpaque]: A Boolean value indicating whether the cell is completely opaque.
//   - [INSCell.ControlTint]: The cell’s control tint.
//   - [INSCell.SetControlTint]
//   - [INSCell.BackgroundStyle]: The cell’s background style.
//   - [INSCell.SetBackgroundStyle]
//   - [INSCell.InteriorBackgroundStyle]: The cell’s interior background style.
//
// # Managing Cell State
//
//   - [INSCell.AllowsMixedState]: A Boolean value indicating whether the cell supports three states instead of two.
//   - [INSCell.SetAllowsMixedState]
//   - [INSCell.NextState]: The cell’s next state.
//   - [INSCell.SetNextState]: Changes cell’s state to the next value in the sequence.
//   - [INSCell.State]: The cell’s current state.
//   - [INSCell.SetState]
//
// # Modifying Textual Attributes
//
//   - [INSCell.IsEditable]: A Boolean value indicating whether the cell is editable.
//   - [INSCell.SetEditable]
//   - [INSCell.IsSelectable]: A Boolean value indicating whether the cell’s text can be selected.
//   - [INSCell.SetSelectable]
//   - [INSCell.IsScrollable]: A Boolean value indicating whether excess text scrolls past the cell’s bounds.
//   - [INSCell.SetScrollable]
//   - [INSCell.Alignment]: The alignment of the cell’s text.
//   - [INSCell.SetAlignment]
//   - [INSCell.Font]: The font that the cell uses to display text.
//   - [INSCell.SetFont]
//   - [INSCell.LineBreakMode]: The line break mode to use when drawing text in the cell.
//   - [INSCell.SetLineBreakMode]
//   - [INSCell.TruncatesLastVisibleLine]: A Boolean value indicating whether the cell truncates text that does not fit within the cell’s bounds.
//   - [INSCell.SetTruncatesLastVisibleLine]
//   - [INSCell.Wraps]: A Boolean value indicating whether the cell wraps text whose length that exceeds the cell’s frame.
//   - [INSCell.SetWraps]
//   - [INSCell.BaseWritingDirection]: The initial writing direction used to determine the actual writing direction for text.
//   - [INSCell.SetBaseWritingDirection]
//   - [INSCell.AttributedStringValue]: The cell’s value as an attributed string.
//   - [INSCell.SetAttributedStringValue]
//   - [INSCell.AllowsEditingTextAttributes]: A Boolean value indicating whether the cell allows the editing of its content’s text attributes by the user.
//   - [INSCell.SetAllowsEditingTextAttributes]
//   - [INSCell.ImportsGraphics]: A Boolean value indicating whether the cell supports the importation of images into its text.
//   - [INSCell.SetImportsGraphics]
//   - [INSCell.SetUpFieldEditorAttributes]: Configures the textual and background attributes of the receiver’s field editor.
//   - [INSCell.Title]: The cell’s title text.
//   - [INSCell.SetTitle]
//
// # Managing the Target and Action
//
//   - [INSCell.Action]: The action performed by the cell.
//   - [INSCell.SetAction]
//   - [INSCell.Target]: The object that receives the cell’s action messages.
//   - [INSCell.SetTarget]
//   - [INSCell.IsContinuous]: A Boolean value indicating whether the cell sends its action message continuously during mouse tracking.
//   - [INSCell.SetContinuous]
//   - [INSCell.SendActionOn]: Sets the conditions on which the receiver sends action messages to its target.
//
// # Managing the Image
//
//   - [INSCell.Image]: The image displayed by the cell, if any.
//   - [INSCell.SetImage]
//
// # Managing the Tag
//
//   - [INSCell.Tag]: A tag for identifying the cell.
//   - [INSCell.SetTag]
//
// # Formatting and Validating Data
//
//   - [INSCell.Formatter]: The cell’s formatter object.
//   - [INSCell.SetFormatter]
//
// # Managing Menus
//
//   - [INSCell.Menu]: The cell’s contextual menu.
//   - [INSCell.SetMenu]
//   - [INSCell.MenuForEventInRectOfView]: Returns the menu associated with the cell and related to the specified event and frame.
//
// # Comparing Cells
//
//   - [INSCell.Compare]: Compares the string values of the receiver another cell, disregarding case.
//
// # Respond to Keyboard Events
//
//   - [INSCell.AcceptsFirstResponder]: A Boolean value indicating whether the cell accepts first responder status.
//   - [INSCell.ShowsFirstResponder]: A Boolean value indicating whether the cell provides a visual indication that it is the first responder.
//   - [INSCell.SetShowsFirstResponder]
//   - [INSCell.RefusesFirstResponder]: A Boolean value indicating whether the cell refuses the first responder status.
//   - [INSCell.SetRefusesFirstResponder]
//   - [INSCell.PerformClick]: Simulates a single mouse click on the receiver.
//
// # Deriving Values
//
//   - [INSCell.TakeObjectValueFrom]: Sets the value of the receiver’s cell to the object value obtained from the specified object.
//   - [INSCell.TakeIntegerValueFrom]: Sets the value of the receiver’s cell to an integer value obtained from the specified object.
//   - [INSCell.TakeIntValueFrom]: Sets the value of the receiver’s cell to an integer value obtained from the specified object.
//   - [INSCell.TakeStringValueFrom]: Sets the value of the receiver’s cell to the string value obtained from the specified object.
//   - [INSCell.TakeDoubleValueFrom]: Sets the value of the receiver’s cell to a double-precision floating-point value obtained from the specified object.
//   - [INSCell.TakeFloatValueFrom]: Sets the value of the receiver’s cell to a single-precision floating-point value obtained from the specified object.
//
// # Representing an Object
//
//   - [INSCell.RepresentedObject]: The object represented by the cell.
//   - [INSCell.SetRepresentedObject]
//
// # Tracking the Mouse
//
//   - [INSCell.TrackMouseInRectOfViewUntilMouseUp]: Initiates the mouse tracking behavior in a cell.
//   - [INSCell.StartTrackingAtInView]: Begins tracking mouse events within the receiver.
//   - [INSCell.ContinueTrackingAtInView]: Returns a Boolean value that indicates whether mouse tracking should continue in the receiving cell.
//   - [INSCell.StopTrackingAtInViewMouseIsUp]: Stops tracking mouse events within the receiver.
//   - [INSCell.MouseDownFlags]: The modifier flags for the last (left) mouse-down event.
//   - [INSCell.GetPeriodicDelayInterval]: Returns the initial delay and repeat values for continuous sending of action messages to target objects.
//
// # Hit Testing
//
//   - [INSCell.HitTestForEventInRectOfView]: Returns hit testing information for the receiver.
//
// # Managing the Cursor
//
//   - [INSCell.ResetCursorRectInView]: Sets the receiver to show the I-beam cursor while it tracks the mouse.
//
// # Handling Keyboard Alternatives
//
//   - [INSCell.KeyEquivalent]: The key equivalent associated with clicking the cell.
//
// # Dragging Cells
//
//   - [INSCell.DraggingImageComponentsWithFrameInView]: Generates dragging image components with the specified frame in the view.
//
// # Managing Focus Rings
//
//   - [INSCell.DrawFocusRingMaskWithFrameInView]: Draws the focus ring for the control.
//   - [INSCell.FocusRingMaskBoundsForFrameInView]: Returns the bounds of the focus ring mask.
//   - [INSCell.FocusRingType]: The type of focus ring to use with the associated view.
//   - [INSCell.SetFocusRingType]
//
// # Determining Cell Size
//
//   - [INSCell.CalcDrawInfo]: Recalculates the cell geometry.
//   - [INSCell.CellSize]: The minimum size needed to display the cell.
//   - [INSCell.CellSizeForBounds]: Returns the minimum size needed to display the receiver, constraining it to the specified rectangle.
//   - [INSCell.DrawingRectForBounds]: Returns the rectangle within which the receiver draws itself
//   - [INSCell.ImageRectForBounds]: Returns the rectangle in which the receiver draws its image.
//   - [INSCell.TitleRectForBounds]: Returns the rectangle in which the receiver draws its title text.
//   - [INSCell.ControlSize]: The size of the cell.
//   - [INSCell.SetControlSize]
//
// # Drawing and Highlighting
//
//   - [INSCell.DrawWithFrameInView]: Draws the receiver’s border and then draws the interior of the cell.
//   - [INSCell.HighlightColorWithFrameInView]: Returns the color the receiver uses when drawing the selection highlight.
//   - [INSCell.DrawInteriorWithFrameInView]: Draws the interior portion of the receiver, which includes the image or text portion but does not include the border.
//   - [INSCell.ControlView]: The view associated with the cell.
//   - [INSCell.SetControlView]
//   - [INSCell.HighlightWithFrameInView]: Redraws the receiver with the specified highlight setting.
//   - [INSCell.IsHighlighted]: A Boolean value indicating whether the cell has a highlighted appearance.
//   - [INSCell.SetHighlighted]
//
// # Editing and Selecting Text
//
//   - [INSCell.EditWithFrameInViewEditorDelegateEvent]: Begins editing of the receiver’s text using the specified field editor.
//   - [INSCell.SelectWithFrameInViewEditorDelegateStartLength]: Selects the specified text range in the cell’s field editor.
//   - [INSCell.SendsActionOnEndEditing]: A Boolean value indicating whether the cell’s control object sends its action message when the user finishes editing the cell’s text.
//   - [INSCell.SetSendsActionOnEndEditing]
//   - [INSCell.EndEditing]: Ends the editing of text in the receiver using the specified field editor.
//   - [INSCell.WantsNotificationForMarkedText]: A Boolean value indicating whether the cell’s field editor should post text change notifications.
//   - [INSCell.FieldEditorForView]: Returns a custom field editor for editing in the view.
//   - [INSCell.UsesSingleLineMode]: A Boolean value indicating whether the cell restricts layout and rendering of text to a single line.
//   - [INSCell.SetUsesSingleLineMode]
//
// # Managing Expansion Frames
//
//   - [INSCell.ExpansionFrameWithFrameInView]: Returns the expansion cell frame for the receiver.
//   - [INSCell.DrawWithExpansionFrameInView]: Instructs the receiver to draw in an expansion frame.
//
// # User Interface Layout Direction
//
//   - [INSCell.UserInterfaceLayoutDirection]: The layout direction of the user interface.
//   - [INSCell.SetUserInterfaceLayoutDirection]
//
// # Initializers
//
//   - [INSCell.InitWithCoder]
//
// See: https://developer.apple.com/documentation/AppKit/NSCell
type INSCell interface {
	objectivec.IObject

	// Topic: Initializing a Cell

	// Returns an [NSCell] object initialized with the specified image and set to have the cell’s default menu.
	InitImageCell(image INSImage) NSCell
	// Returns an NSCell object initialized with the specified string and set to have the cell’s default menu.
	InitTextCell(string_ string) NSCell

	// Topic: Managing Cell Values

	// The cell’s value as an Objective-C object.
	ObjectValue() objectivec.IObject
	SetObjectValue(value objectivec.IObject)
	// A Boolean value that indicates whether the cell has a valid object value.
	HasValidObjectValue() bool
	// The cell’s value as an integer.
	IntValue() int32
	SetIntValue(value int32)
	// The cell’s value as an integer value.
	IntegerValue() int
	SetIntegerValue(value int)
	// The cell’s value as a string.
	StringValue() string
	SetStringValue(value string)
	// The cell’s value as a double-precision floating-point number.
	DoubleValue() float64
	SetDoubleValue(value float64)
	// The cell’s value as a single-precision floating-point number.
	FloatValue() float32
	SetFloatValue(value float32)

	// Topic: Managing Cell Attributes

	// Sets the value for the specified cell attribute.
	SetCellAttributeTo(parameter NSCellAttribute, value int)
	// Returns the value for the specified cell attribute.
	CellAttribute(parameter NSCellAttribute) int
	// The type of the cell.
	Type() NSCellType
	SetType(value NSCellType)
	// A Boolean value indicating whether the cell is currently enabled.
	IsEnabled() bool
	SetEnabled(value bool)
	// A Boolean value indicating whether the cell assumes responsibility for undo operations.
	AllowsUndo() bool
	SetAllowsUndo(value bool)

	// Topic: Managing Display Attributes

	// A Boolean value indicating whether the cell has a bezeled border.
	IsBezeled() bool
	SetBezeled(value bool)
	// A Boolean value indicating whether the cell draws itself outlined with a plain border.
	IsBordered() bool
	SetBordered(value bool)
	// A Boolean value indicating whether the cell is completely opaque.
	IsOpaque() bool
	// The cell’s control tint.
	ControlTint() NSControlTint
	SetControlTint(value NSControlTint)
	// The cell’s background style.
	BackgroundStyle() NSBackgroundStyle
	SetBackgroundStyle(value NSBackgroundStyle)
	// The cell’s interior background style.
	InteriorBackgroundStyle() NSBackgroundStyle

	// Topic: Managing Cell State

	// A Boolean value indicating whether the cell supports three states instead of two.
	AllowsMixedState() bool
	SetAllowsMixedState(value bool)
	// The cell’s next state.
	NextState() int
	// Changes cell’s state to the next value in the sequence.
	SetNextState()
	// The cell’s current state.
	State() NSControlStateValue
	SetState(value NSControlStateValue)

	// Topic: Modifying Textual Attributes

	// A Boolean value indicating whether the cell is editable.
	IsEditable() bool
	SetEditable(value bool)
	// A Boolean value indicating whether the cell’s text can be selected.
	IsSelectable() bool
	SetSelectable(value bool)
	// A Boolean value indicating whether excess text scrolls past the cell’s bounds.
	IsScrollable() bool
	SetScrollable(value bool)
	// The alignment of the cell’s text.
	Alignment() NSTextAlignment
	SetAlignment(value NSTextAlignment)
	// The font that the cell uses to display text.
	Font() INSFont
	SetFont(value INSFont)
	// The line break mode to use when drawing text in the cell.
	LineBreakMode() NSLineBreakMode
	SetLineBreakMode(value NSLineBreakMode)
	// A Boolean value indicating whether the cell truncates text that does not fit within the cell’s bounds.
	TruncatesLastVisibleLine() bool
	SetTruncatesLastVisibleLine(value bool)
	// A Boolean value indicating whether the cell wraps text whose length that exceeds the cell’s frame.
	Wraps() bool
	SetWraps(value bool)
	// The initial writing direction used to determine the actual writing direction for text.
	BaseWritingDirection() NSWritingDirection
	SetBaseWritingDirection(value NSWritingDirection)
	// The cell’s value as an attributed string.
	AttributedStringValue() foundation.NSAttributedString
	SetAttributedStringValue(value foundation.NSAttributedString)
	// A Boolean value indicating whether the cell allows the editing of its content’s text attributes by the user.
	AllowsEditingTextAttributes() bool
	SetAllowsEditingTextAttributes(value bool)
	// A Boolean value indicating whether the cell supports the importation of images into its text.
	ImportsGraphics() bool
	SetImportsGraphics(value bool)
	// Configures the textual and background attributes of the receiver’s field editor.
	SetUpFieldEditorAttributes(textObj INSText) INSText
	// The cell’s title text.
	Title() string
	SetTitle(value string)

	// Topic: Managing the Target and Action

	// The action performed by the cell.
	Action() objc.SEL
	SetAction(value objc.SEL)
	// The object that receives the cell’s action messages.
	Target() objectivec.IObject
	SetTarget(value objectivec.IObject)
	// A Boolean value indicating whether the cell sends its action message continuously during mouse tracking.
	IsContinuous() bool
	SetContinuous(value bool)
	// Sets the conditions on which the receiver sends action messages to its target.
	SendActionOn(mask NSEventMask) int

	// Topic: Managing the Image

	// The image displayed by the cell, if any.
	Image() INSImage
	SetImage(value INSImage)

	// Topic: Managing the Tag

	// A tag for identifying the cell.
	Tag() int
	SetTag(value int)

	// Topic: Formatting and Validating Data

	// The cell’s formatter object.
	Formatter() foundation.Formatter
	SetFormatter(value foundation.Formatter)

	// Topic: Managing Menus

	// The cell’s contextual menu.
	Menu() INSMenu
	SetMenu(value INSMenu)
	// Returns the menu associated with the cell and related to the specified event and frame.
	MenuForEventInRectOfView(event INSEvent, cellFrame corefoundation.CGRect, view INSView) INSMenu

	// Topic: Comparing Cells

	// Compares the string values of the receiver another cell, disregarding case.
	Compare(otherCell objectivec.IObject) foundation.ComparisonResult

	// Topic: Respond to Keyboard Events

	// A Boolean value indicating whether the cell accepts first responder status.
	AcceptsFirstResponder() bool
	// A Boolean value indicating whether the cell provides a visual indication that it is the first responder.
	ShowsFirstResponder() bool
	SetShowsFirstResponder(value bool)
	// A Boolean value indicating whether the cell refuses the first responder status.
	RefusesFirstResponder() bool
	SetRefusesFirstResponder(value bool)
	// Simulates a single mouse click on the receiver.
	PerformClick(sender objectivec.IObject)

	// Topic: Deriving Values

	// Sets the value of the receiver’s cell to the object value obtained from the specified object.
	TakeObjectValueFrom(sender objectivec.IObject)
	// Sets the value of the receiver’s cell to an integer value obtained from the specified object.
	TakeIntegerValueFrom(sender objectivec.IObject)
	// Sets the value of the receiver’s cell to an integer value obtained from the specified object.
	TakeIntValueFrom(sender objectivec.IObject)
	// Sets the value of the receiver’s cell to the string value obtained from the specified object.
	TakeStringValueFrom(sender objectivec.IObject)
	// Sets the value of the receiver’s cell to a double-precision floating-point value obtained from the specified object.
	TakeDoubleValueFrom(sender objectivec.IObject)
	// Sets the value of the receiver’s cell to a single-precision floating-point value obtained from the specified object.
	TakeFloatValueFrom(sender objectivec.IObject)

	// Topic: Representing an Object

	// The object represented by the cell.
	RepresentedObject() objectivec.IObject
	SetRepresentedObject(value objectivec.IObject)

	// Topic: Tracking the Mouse

	// Initiates the mouse tracking behavior in a cell.
	TrackMouseInRectOfViewUntilMouseUp(event INSEvent, cellFrame corefoundation.CGRect, controlView INSView, flag bool) bool
	// Begins tracking mouse events within the receiver.
	StartTrackingAtInView(startPoint corefoundation.CGPoint, controlView INSView) bool
	// Returns a Boolean value that indicates whether mouse tracking should continue in the receiving cell.
	ContinueTrackingAtInView(lastPoint corefoundation.CGPoint, currentPoint corefoundation.CGPoint, controlView INSView) bool
	// Stops tracking mouse events within the receiver.
	StopTrackingAtInViewMouseIsUp(lastPoint corefoundation.CGPoint, stopPoint corefoundation.CGPoint, controlView INSView, flag bool)
	// The modifier flags for the last (left) mouse-down event.
	MouseDownFlags() int
	// Returns the initial delay and repeat values for continuous sending of action messages to target objects.
	GetPeriodicDelayInterval(delay *float32, interval *float32)

	// Topic: Hit Testing

	// Returns hit testing information for the receiver.
	HitTestForEventInRectOfView(event INSEvent, cellFrame corefoundation.CGRect, controlView INSView) NSCellHitResult

	// Topic: Managing the Cursor

	// Sets the receiver to show the I-beam cursor while it tracks the mouse.
	ResetCursorRectInView(cellFrame corefoundation.CGRect, controlView INSView)

	// Topic: Handling Keyboard Alternatives

	// The key equivalent associated with clicking the cell.
	KeyEquivalent() string

	// Topic: Dragging Cells

	// Generates dragging image components with the specified frame in the view.
	DraggingImageComponentsWithFrameInView(frame corefoundation.CGRect, view INSView) []NSDraggingImageComponent

	// Topic: Managing Focus Rings

	// Draws the focus ring for the control.
	DrawFocusRingMaskWithFrameInView(cellFrame corefoundation.CGRect, controlView INSView)
	// Returns the bounds of the focus ring mask.
	FocusRingMaskBoundsForFrameInView(cellFrame corefoundation.CGRect, controlView INSView) corefoundation.CGRect
	// The type of focus ring to use with the associated view.
	FocusRingType() NSFocusRingType
	SetFocusRingType(value NSFocusRingType)

	// Topic: Determining Cell Size

	// Recalculates the cell geometry.
	CalcDrawInfo(rect corefoundation.CGRect)
	// The minimum size needed to display the cell.
	CellSize() corefoundation.CGSize
	// Returns the minimum size needed to display the receiver, constraining it to the specified rectangle.
	CellSizeForBounds(rect corefoundation.CGRect) corefoundation.CGSize
	// Returns the rectangle within which the receiver draws itself
	DrawingRectForBounds(rect corefoundation.CGRect) corefoundation.CGRect
	// Returns the rectangle in which the receiver draws its image.
	ImageRectForBounds(rect corefoundation.CGRect) corefoundation.CGRect
	// Returns the rectangle in which the receiver draws its title text.
	TitleRectForBounds(rect corefoundation.CGRect) corefoundation.CGRect
	// The size of the cell.
	ControlSize() NSControlSize
	SetControlSize(value NSControlSize)

	// Topic: Drawing and Highlighting

	// Draws the receiver’s border and then draws the interior of the cell.
	DrawWithFrameInView(cellFrame corefoundation.CGRect, controlView INSView)
	// Returns the color the receiver uses when drawing the selection highlight.
	HighlightColorWithFrameInView(cellFrame corefoundation.CGRect, controlView INSView) INSColor
	// Draws the interior portion of the receiver, which includes the image or text portion but does not include the border.
	DrawInteriorWithFrameInView(cellFrame corefoundation.CGRect, controlView INSView)
	// The view associated with the cell.
	ControlView() INSView
	SetControlView(value INSView)
	// Redraws the receiver with the specified highlight setting.
	HighlightWithFrameInView(flag bool, cellFrame corefoundation.CGRect, controlView INSView)
	// A Boolean value indicating whether the cell has a highlighted appearance.
	IsHighlighted() bool
	SetHighlighted(value bool)

	// Topic: Editing and Selecting Text

	// Begins editing of the receiver’s text using the specified field editor.
	EditWithFrameInViewEditorDelegateEvent(rect corefoundation.CGRect, controlView INSView, textObj INSText, delegate objectivec.IObject, event INSEvent)
	// Selects the specified text range in the cell’s field editor.
	SelectWithFrameInViewEditorDelegateStartLength(rect corefoundation.CGRect, controlView INSView, textObj INSText, delegate objectivec.IObject, selStart int, selLength int)
	// A Boolean value indicating whether the cell’s control object sends its action message when the user finishes editing the cell’s text.
	SendsActionOnEndEditing() bool
	SetSendsActionOnEndEditing(value bool)
	// Ends the editing of text in the receiver using the specified field editor.
	EndEditing(textObj INSText)
	// A Boolean value indicating whether the cell’s field editor should post text change notifications.
	WantsNotificationForMarkedText() bool
	// Returns a custom field editor for editing in the view.
	FieldEditorForView(controlView INSView) INSTextView
	// A Boolean value indicating whether the cell restricts layout and rendering of text to a single line.
	UsesSingleLineMode() bool
	SetUsesSingleLineMode(value bool)

	// Topic: Managing Expansion Frames

	// Returns the expansion cell frame for the receiver.
	ExpansionFrameWithFrameInView(cellFrame corefoundation.CGRect, view INSView) corefoundation.CGRect
	// Instructs the receiver to draw in an expansion frame.
	DrawWithExpansionFrameInView(cellFrame corefoundation.CGRect, view INSView)

	// Topic: User Interface Layout Direction

	// The layout direction of the user interface.
	UserInterfaceLayoutDirection() NSUserInterfaceLayoutDirection
	SetUserInterfaceLayoutDirection(value NSUserInterfaceLayoutDirection)

	// Topic: Initializers

	InitWithCoder(coder foundation.INSCoder) NSCell

	// Returns the activation point for the user interface element.
	AccessibilityActivationPoint() corefoundation.CGPoint
	// Returns the allowed values for the slider accessibility element.
	AccessibilityAllowedValues() []foundation.NSNumber
	// Returns the child accessibility element with the current focus.
	AccessibilityApplicationFocusedUIElement() objectivec.IObject
	// Returns the attributed substring for the specified range of characters.
	AccessibilityAttributedStringForRange(range_ foundation.NSRange) foundation.NSAttributedString
	AccessibilityAttributedUserInputLabels() []foundation.NSAttributedString
	// Returns the child accessibility element that represents the window’s cancel button.
	AccessibilityCancelButton() objectivec.IObject
	// Returns the cell at the specified column and row.
	AccessibilityCellForColumnRow(column int, row int) objectivec.IObject
	// Returns the child accessibility elements in the accessibility hierarchy.
	AccessibilityChildren() foundation.INSArray
	// Returns the array of child accessibility elements in order for linear navigation.
	AccessibilityChildrenInNavigationOrder() []objectivec.IObject
	// Returns the clear button for the search field.
	AccessibilityClearButton() objectivec.IObject
	// Returns the child accessibility element that represents the window’s close button.
	AccessibilityCloseButton() objectivec.IObject
	// Returns the number of columns in the accessibility element’s grid.
	AccessibilityColumnCount() int
	// Returns the column header accessibility elements for the table or outline.
	AccessibilityColumnHeaderUIElements() foundation.INSArray
	// Returns the column index range of the cell.
	AccessibilityColumnIndexRange() foundation.Range
	// Returns the column titles for the accessibility element.
	AccessibilityColumnTitles() foundation.INSArray
	// Returns the column accessibility elements for the table or outline.
	AccessibilityColumns() foundation.INSArray
	// Returns the contents of the current accessibility element.
	AccessibilityContents() foundation.INSArray
	// Returns the critical value for the level indicator.
	AccessibilityCriticalValue() objectivec.IObject
	// Returns the custom actions of the current accessibility element.
	AccessibilityCustomActions() []NSAccessibilityCustomAction
	// Returns the custom rotors of the current accessibility element.
	AccessibilityCustomRotors() []NSAccessibilityCustomRotor
	// Returns the decrement button for the stepper accessibility element.
	AccessibilityDecrementButton() objectivec.IObject
	// Returns the child accessibility element that represents the window’s default button.
	AccessibilityDefaultButton() objectivec.IObject
	// Returns the row disclosing the current row.
	AccessibilityDisclosedByRow() objectivec.IObject
	// Returns the rows that the current row discloses.
	AccessibilityDisclosedRows() objectivec.IObject
	// Returns the indention level for the row.
	AccessibilityDisclosureLevel() int
	// Returns the URL for the file that the accessibility element represents.
	AccessibilityDocument() string
	// Returns the icon for the app’s menu bar extra.
	AccessibilityExtrasMenuBar() objectivec.IObject
	// Returns the filename for the file that the accessibility element represents.
	AccessibilityFilename() string
	// Returns the child window with the current focus.
	AccessibilityFocusedWindow() objectivec.IObject
	// Returns the accessibility element’s frame in screen coordinates.
	AccessibilityFrame() corefoundation.CGRect
	// Returns the rectangle that encloses the specified range of characters.
	AccessibilityFrameForRange(range_ foundation.NSRange) corefoundation.CGRect
	// Returns the child accessibility element that represents the window’s full-screen button.
	AccessibilityFullScreenButton() objectivec.IObject
	// Returns the child accessibility element that represents the window’s grow area.
	AccessibilityGrowArea() objectivec.IObject
	// Returns the drag handle elements for the layout item element.
	AccessibilityHandles() foundation.INSArray
	// Returns the header for the table view.
	AccessibilityHeader() objectivec.IObject
	// Returns the help text for the accessibility element.
	AccessibilityHelp() string
	// Returns the horizontal scroll bar for the scroll view.
	AccessibilityHorizontalScrollBar() objectivec.IObject
	// Returns the description of the layout area’s horizontal units.
	AccessibilityHorizontalUnitDescription() string
	// Returns the units that the layout area uses for horizontal values.
	AccessibilityHorizontalUnits() NSAccessibilityUnits
	// Returns the accessibility element’s identity.
	AccessibilityIdentifier() string
	// Returns the increment button for the stepper accessibility element.
	AccessibilityIncrementButton() objectivec.IObject
	// Returns the index of the row or column that the accessibility element represents.
	AccessibilityIndex() int
	// Returns the line number that contains the insertion point.
	AccessibilityInsertionPointLineNumber() int
	// Returns a short description of the accessibility element.
	AccessibilityLabel() string
	// Returns the child label elements for the slider accessibility element.
	AccessibilityLabelUIElements() foundation.INSArray
	// Returns the value of the label accessibility element.
	AccessibilityLabelValue() float32
	// Converts the provided point in screen coordinates to a point in the layout area’s coordinate system.
	AccessibilityLayoutPointForScreenPoint(point corefoundation.CGPoint) corefoundation.CGPoint
	// Converts the provided size in screen coordinates to a size in the layout area’s coordinate system.
	AccessibilityLayoutSizeForScreenSize(size corefoundation.CGSize) corefoundation.CGSize
	// Returns the line number for the line that contains the specified character index.
	AccessibilityLineForIndex(index int) int
	// Returns the elements that have links with the accessibility element.
	AccessibilityLinkedUIElements() foundation.INSArray
	// Returns the app’s main window.
	AccessibilityMainWindow() objectivec.IObject
	// Returns the user interface element that functions as a marker group for the ruler accessibility element.
	AccessibilityMarkerGroupUIElement() objectivec.IObject
	// Returns the human-readable description of the marker type.
	AccessibilityMarkerTypeDescription() string
	// Returns the array of marker accessibility elements for the ruler.
	AccessibilityMarkerUIElements() foundation.INSArray
	// Returns the marker values for the ruler.
	AccessibilityMarkerValues() objectivec.IObject
	// Returns the maximum value for the accessibility element.
	AccessibilityMaxValue() objectivec.IObject
	// Returns the app’s menu bar.
	AccessibilityMenuBar() objectivec.IObject
	// Returns the minimum value for the accessibility element.
	AccessibilityMinValue() objectivec.IObject
	// Returns the child accessibility element that represents the window’s minimize button.
	AccessibilityMinimizeButton() objectivec.IObject
	// Returns the contents that follow the divider accessibility element.
	AccessibilityNextContents() foundation.INSArray
	// Returns the number of characters in the text.
	AccessibilityNumberOfCharacters() int
	// Returns the orientation of the accessibility element.
	AccessibilityOrientation() NSAccessibilityOrientation
	// Returns the overflow button for the toolbar.
	AccessibilityOverflowButton() objectivec.IObject
	// Returns the accessibility element’s parent in the accessibility hierarchy.
	AccessibilityParent() objectivec.IObject
	// Cancels the current operation.
	AccessibilityPerformCancel() bool
	// Simulates pressing Return in the accessibility element.
	AccessibilityPerformConfirm() bool
	// Decrements the accessibility element’s value.
	AccessibilityPerformDecrement() bool
	// Deletes the accessibility element’s value.
	AccessibilityPerformDelete() bool
	// Increments the accessibility element’s value.
	AccessibilityPerformIncrement() bool
	// Selects the accessibility element.
	AccessibilityPerformPick() bool
	// Simulates clicking the accessibility element.
	AccessibilityPerformPress() bool
	// Brings the window to the front.
	AccessibilityPerformRaise() bool
	// Displays the accessibility element’s alternative UI.
	AccessibilityPerformShowAlternateUI() bool
	// Returns to the accessibility element’s original UI.
	AccessibilityPerformShowDefaultUI() bool
	// Displays the menu accessibility element.
	AccessibilityPerformShowMenu() bool
	// Returns the placeholder value for the accessibility element.
	AccessibilityPlaceholderValue() string
	// Returns the contents that precede the divider accessibility element.
	AccessibilityPreviousContents() foundation.INSArray
	// Returns the child accessibility element that represents the window’s proxy icon.
	AccessibilityProxy() objectivec.IObject
	// Returns the rich text format (RTF) data that describes the specified range of characters.
	AccessibilityRTFForRange(range_ foundation.NSRange) foundation.NSData
	// Returns the range of characters for the glyph that includes the specified character.
	AccessibilityRangeForIndex(index int) foundation.Range
	// Returns the range of characters in the specified line.
	AccessibilityRangeForLine(line int) foundation.Range
	// Returns the range of characters for the glyph at the specified point.
	AccessibilityRangeForPosition(point corefoundation.CGPoint) foundation.Range
	// Returns the type of interface element that the accessibility element represents.
	AccessibilityRole() NSAccessibilityRole
	// Returns a localized, human-intelligible description of the accessibility element’s role, such as radio button.
	AccessibilityRoleDescription() string
	// Returns the number of rows in the accessibility element’s grid.
	AccessibilityRowCount() int
	// Returns the row header accessibility elements for the table or outline.
	AccessibilityRowHeaderUIElements() foundation.INSArray
	// Returns the row index range of the cell.
	AccessibilityRowIndexRange() foundation.Range
	// Returns the row accessibility elements for the table or outline.
	AccessibilityRows() foundation.INSArray
	// Returns the type of markers for the ruler.
	AccessibilityRulerMarkerType() NSAccessibilityRulerMarkerType
	// Converts the provided point in the layout area’s coordinates to a point in the screen’s coordinate system.
	AccessibilityScreenPointForLayoutPoint(point corefoundation.CGPoint) corefoundation.CGPoint
	// Converts the provided size in the layout area’s coordinates to a size in the screen’s coordinate system.
	AccessibilityScreenSizeForLayoutSize(size corefoundation.CGSize) corefoundation.CGSize
	// Returns the search button for the search field.
	AccessibilitySearchButton() objectivec.IObject
	// Returns the search menu for the search field.
	AccessibilitySearchMenu() objectivec.IObject
	// Returns the currently selected cells for the table.
	AccessibilitySelectedCells() foundation.INSArray
	// Returns the accessibility element’s currently selected children.
	AccessibilitySelectedChildren() foundation.INSArray
	// Returns the currently selected columns for the table or outline.
	AccessibilitySelectedColumns() foundation.INSArray
	// Returns the currently selected rows for the table or outline.
	AccessibilitySelectedRows() foundation.INSArray
	// Returns the currently selected text.
	AccessibilitySelectedText() string
	// Returns the range of the currently selected text.
	AccessibilitySelectedTextRange() foundation.Range
	// Returns an array of ranges for the currently selected text.
	AccessibilitySelectedTextRanges() []foundation.NSValue
	// Returns the list of elements that the accessibility element is a title for.
	AccessibilityServesAsTitleForUIElements() foundation.INSArray
	// Returns the range of characters that the accessibility element displays.
	AccessibilitySharedCharacterRange() foundation.Range
	// Returns the array of elements that shares the keyboard focus with the accessibility element.
	AccessibilitySharedFocusElements() foundation.INSArray
	// Returns the other elements that share text with the accessibility element.
	AccessibilitySharedTextUIElements() foundation.INSArray
	// Returns the menu currently displaying for the accessibility element.
	AccessibilityShownMenu() objectivec.IObject
	// Returns the accessibility element’s sort direction.
	AccessibilitySortDirection() NSAccessibilitySortDirection
	// Returns an array that contains the views and splitter bar from the split view.
	AccessibilitySplitters() foundation.INSArray
	// Returns the substring for the specified range.
	AccessibilityStringForRange(range_ foundation.NSRange) string
	// Returns a range of characters that all have the same style as the specified character.
	AccessibilityStyleRangeForIndex(index int) foundation.Range
	// Returns the specialized interface element type that the accessibility element represents.
	AccessibilitySubrole() NSAccessibilitySubrole
	// Returns the tab accessibility elements for the tab view.
	AccessibilityTabs() foundation.INSArray
	// Returns the title of the accessibility element—for example, a button’s visible text.
	AccessibilityTitle() string
	// Returns the static text element that represents the accessibility element’s title.
	AccessibilityTitleUIElement() objectivec.IObject
	// Returns the child accessibility element that represents the window’s toolbar button.
	AccessibilityToolbarButton() objectivec.IObject
	// Returns the top-level element that contains the accessibility element.
	AccessibilityTopLevelUIElement() objectivec.IObject
	// Returns the URL for the accessibility element.
	AccessibilityURL() foundation.NSURL
	// Returns the human-readable description of the ruler’s units.
	AccessibilityUnitDescription() string
	// Returns the units for the ruler.
	AccessibilityUnits() NSAccessibilityUnits
	AccessibilityUserInputLabels() []string
	// Returns the accessibility element’s value.
	AccessibilityValue() objectivec.IObject
	// Returns the human-readable description of the accessibility element’s value.
	AccessibilityValueDescription() string
	// Returns the vertical scroll bar for the scroll view.
	AccessibilityVerticalScrollBar() objectivec.IObject
	// Returns the description of the layout area’s vertical units.
	AccessibilityVerticalUnitDescription() string
	// Returns the units that the layout area uses for vertical values.
	AccessibilityVerticalUnits() NSAccessibilityUnits
	// Returns the visible cells for the table.
	AccessibilityVisibleCells() foundation.INSArray
	// Returns the range of visible characters in the document.
	AccessibilityVisibleCharacterRange() foundation.Range
	// Returns the accessibility element’s visible child accessibility elements.
	AccessibilityVisibleChildren() foundation.INSArray
	// Returns the visible columns for the table or outline.
	AccessibilityVisibleColumns() foundation.INSArray
	// Returns the visible rows for the table or outline.
	AccessibilityVisibleRows() foundation.INSArray
	// Returns the warning value for the level indicator.
	AccessibilityWarningValue() objectivec.IObject
	// Returns the window that contains the accessibility element.
	AccessibilityWindow() objectivec.IObject
	// Returns an array that contains all the app’s windows.
	AccessibilityWindows() foundation.INSArray
	// Returns the child accessibility element that represents the window’s zoom button.
	AccessibilityZoomButton() objectivec.IObject
	// A string that identifies the user interface item.
	Identifier() NSUserInterfaceItemIdentifier
	// Returns the Boolean value that determines whether the accessibility element’s alternative UI is currently visible.
	IsAccessibilityAlternateUIVisible() bool
	// Returns a Boolean value that determines whether the row is disclosing other rows.
	IsAccessibilityDisclosed() bool
	// Returns a Boolean value that indicates whether the accessibility element is in an edited state.
	IsAccessibilityEdited() bool
	// Returns a Boolean value that determines whether the accessibility element participates in the accessibility hierarchy.
	IsAccessibilityElement() bool
	// Returns a Boolean value that determines whether the accessibility element responds to user events.
	IsAccessibilityEnabled() bool
	// Returns a Boolean value that determines whether the accessibility element is in an expanded state.
	IsAccessibilityExpanded() bool
	// Returns a Boolean value that indicates whether the accessibility element has the keyboard focus.
	IsAccessibilityFocused() bool
	// Returns a Boolean value that determines whether the app is the frontmost app.
	IsAccessibilityFrontmost() bool
	// Returns a Boolean value that determines whether the app is in a hidden state.
	IsAccessibilityHidden() bool
	// Returns a Boolean value that determines whether the window is the app’s main window.
	IsAccessibilityMain() bool
	// Returns the Boolean value that determines whether the window is in a minimized state.
	IsAccessibilityMinimized() bool
	// Returns a Boolean value that determines whether the window is modal.
	IsAccessibilityModal() bool
	// Returns a Boolean value that determines whether the accessibility element’s grid is in row major order or in column major order.
	IsAccessibilityOrderedByRow() bool
	// Returns a Boolean value that determines whether the accessibility element contains protected content.
	IsAccessibilityProtectedContent() bool
	// Returns a Boolean value that determines whether the accessibility element must have content for successful submission of a form.
	IsAccessibilityRequired() bool
	// Returns a Boolean value that determines whether the accessibility element is currently in a selected state.
	IsAccessibilitySelected() bool
	// Returns a Boolean value that indicates whether assistive apps can invoke the specified selector on the accessibility element.
	IsAccessibilitySelectorAllowed(selector objc.SEL) bool
	// Sets the activation point for the user interface element.
	SetAccessibilityActivationPoint(accessibilityActivationPoint corefoundation.CGPoint)
	// Sets the allowed values for the slider accessibility element.
	SetAccessibilityAllowedValues(accessibilityAllowedValues []foundation.NSNumber)
	// Sets the Boolean value that determines whether the accessibility element’s alternative UI is currently visible.
	SetAccessibilityAlternateUIVisible(accessibilityAlternateUIVisible bool)
	// Sets the child accessibility element with the current focus.
	SetAccessibilityApplicationFocusedUIElement(accessibilityApplicationFocusedUIElement objectivec.IObject)
	SetAccessibilityAttributedUserInputLabels(accessibilityAttributedUserInputLabels []foundation.NSAttributedString)
	// Sets the child accessibility element that represents the window’s cancel button.
	SetAccessibilityCancelButton(accessibilityCancelButton objectivec.IObject)
	// Sets the child accessibility elements in the accessibility hierarchy.
	SetAccessibilityChildren(accessibilityChildren foundation.INSArray)
	// Sets the array of child accessibility elements in order for linear navigation.
	SetAccessibilityChildrenInNavigationOrder(accessibilityChildrenInNavigationOrder []objectivec.IObject)
	// Sets the clear button for the search field.
	SetAccessibilityClearButton(accessibilityClearButton objectivec.IObject)
	// Sets the child accessibility element that represents the window’s close button.
	SetAccessibilityCloseButton(accessibilityCloseButton objectivec.IObject)
	// Sets the number of columns in the accessibility element’s grid.
	SetAccessibilityColumnCount(accessibilityColumnCount int)
	// Sets the column header accessibility elements for the table or outline.
	SetAccessibilityColumnHeaderUIElements(accessibilityColumnHeaderUIElements foundation.INSArray)
	// Sets the column index range of the cell.
	SetAccessibilityColumnIndexRange(accessibilityColumnIndexRange foundation.NSRange)
	// Sets the column titles for the accessibility element.
	SetAccessibilityColumnTitles(accessibilityColumnTitles foundation.INSArray)
	// Sets the column accessibility elements for the table or outline.
	SetAccessibilityColumns(accessibilityColumns foundation.INSArray)
	// Sets the contents of the current accessibility element.
	SetAccessibilityContents(accessibilityContents foundation.INSArray)
	// Sets the critical value for the level indicator.
	SetAccessibilityCriticalValue(accessibilityCriticalValue objectivec.IObject)
	// Sets the custom actions of the current accessibility element.
	SetAccessibilityCustomActions(accessibilityCustomActions []NSAccessibilityCustomAction)
	// Sets the custom rotors of the current accessibility element.
	SetAccessibilityCustomRotors(accessibilityCustomRotors []NSAccessibilityCustomRotor)
	// Sets the decrement button for the stepper accessibility element.
	SetAccessibilityDecrementButton(accessibilityDecrementButton objectivec.IObject)
	// Sets the child accessibility element that represents the window’s default button.
	SetAccessibilityDefaultButton(accessibilityDefaultButton objectivec.IObject)
	// Sets a Boolean value that determines whether the row is disclosing other rows.
	SetAccessibilityDisclosed(accessibilityDisclosed bool)
	// Sets the row disclosing the current row.
	SetAccessibilityDisclosedByRow(accessibilityDisclosedByRow objectivec.IObject)
	// Sets the rows that the current row discloses.
	SetAccessibilityDisclosedRows(accessibilityDisclosedRows objectivec.IObject)
	// Sets the indention level for the row.
	SetAccessibilityDisclosureLevel(accessibilityDisclosureLevel int)
	// Sets the URL for the file that the accessibility element represents.
	SetAccessibilityDocument(accessibilityDocument string)
	// Sets a Boolean value that indicates whether the accessibility element is in an edited state.
	SetAccessibilityEdited(accessibilityEdited bool)
	// Sets a Boolean value that determines whether the accessibility element participates in the accessibility hierarchy.
	SetAccessibilityElement(accessibilityElement bool)
	// Sets a Boolean value that determines whether the accessibility element responds to user events.
	SetAccessibilityEnabled(accessibilityEnabled bool)
	// Sets a Boolean value that determines whether accessibility element is in an expanded state.
	SetAccessibilityExpanded(accessibilityExpanded bool)
	// Sets the icon for the app’s menu bar extra.
	SetAccessibilityExtrasMenuBar(accessibilityExtrasMenuBar objectivec.IObject)
	// Sets the filename for the file that the accessibility element represents.
	SetAccessibilityFilename(accessibilityFilename string)
	// Sets a Boolean value that determines whether the accessibility element has the keyboard focus.
	SetAccessibilityFocused(accessibilityFocused bool)
	// Sets the child window with the current focus.
	SetAccessibilityFocusedWindow(accessibilityFocusedWindow objectivec.IObject)
	// Sets the accessibility element’s frame in screen coordinates.
	SetAccessibilityFrame(accessibilityFrame corefoundation.CGRect)
	// Sets a Boolean value that determines whether the app is the frontmost app.
	SetAccessibilityFrontmost(accessibilityFrontmost bool)
	// Sets the child accessibility element that represents the window’s full-screen button.
	SetAccessibilityFullScreenButton(accessibilityFullScreenButton objectivec.IObject)
	// Sets the child accessibility element that represents the window’s grow area.
	SetAccessibilityGrowArea(accessibilityGrowArea objectivec.IObject)
	// Sets the drag handle accessibility elements for the layout item element.
	SetAccessibilityHandles(accessibilityHandles foundation.INSArray)
	// Sets the header for the table view.
	SetAccessibilityHeader(accessibilityHeader objectivec.IObject)
	// Sets the help text for the accessibility element.
	SetAccessibilityHelp(accessibilityHelp string)
	// Sets a Boolean value that determines whether the app is in a hidden state.
	SetAccessibilityHidden(accessibilityHidden bool)
	// Sets the horizontal scroll bar for the scroll view.
	SetAccessibilityHorizontalScrollBar(accessibilityHorizontalScrollBar objectivec.IObject)
	// Sets the description of the layout area’s horizontal units.
	SetAccessibilityHorizontalUnitDescription(accessibilityHorizontalUnitDescription string)
	// Sets the units that the layout area uses for horizontal values.
	SetAccessibilityHorizontalUnits(accessibilityHorizontalUnits NSAccessibilityUnits)
	// Sets the accessibility element’s identity.
	SetAccessibilityIdentifier(accessibilityIdentifier string)
	// Sets the increment button for the stepper accessibility element.
	SetAccessibilityIncrementButton(accessibilityIncrementButton objectivec.IObject)
	// Sets the index of the row or column that the accessibility element represents.
	SetAccessibilityIndex(accessibilityIndex int)
	// Sets the line number that contains the insertion point.
	SetAccessibilityInsertionPointLineNumber(accessibilityInsertionPointLineNumber int)
	// Sets a short description of the accessibility element.
	SetAccessibilityLabel(accessibilityLabel string)
	// Sets the child label elements for the slider accessibility element.
	SetAccessibilityLabelUIElements(accessibilityLabelUIElements foundation.INSArray)
	// Sets the value of the label accessibility element.
	SetAccessibilityLabelValue(accessibilityLabelValue float32)
	// Sets the elements that have links with the accessibility element.
	SetAccessibilityLinkedUIElements(accessibilityLinkedUIElements foundation.INSArray)
	// Sets a Boolean value that determines whether the window is the app’s main window.
	SetAccessibilityMain(accessibilityMain bool)
	// Sets the app’s main window.
	SetAccessibilityMainWindow(accessibilityMainWindow objectivec.IObject)
	// Sets the user interface element that functions as a marker group for the ruler accessibility element.
	SetAccessibilityMarkerGroupUIElement(accessibilityMarkerGroupUIElement objectivec.IObject)
	// Sets the human-readable description of the marker type.
	SetAccessibilityMarkerTypeDescription(accessibilityMarkerTypeDescription string)
	// Sets the array of marker accessibility elements for the ruler.
	SetAccessibilityMarkerUIElements(accessibilityMarkerUIElements foundation.INSArray)
	// Sets the marker values for the ruler.
	SetAccessibilityMarkerValues(accessibilityMarkerValues objectivec.IObject)
	// Sets the maximum value for the accessibility element.
	SetAccessibilityMaxValue(accessibilityMaxValue objectivec.IObject)
	// Sets the app’s menu bar.
	SetAccessibilityMenuBar(accessibilityMenuBar objectivec.IObject)
	// Sets the minimum value for the accessibility element.
	SetAccessibilityMinValue(accessibilityMinValue objectivec.IObject)
	// Sets the child accessibility element that represents the window’s minimize button.
	SetAccessibilityMinimizeButton(accessibilityMinimizeButton objectivec.IObject)
	// Sets the Boolean value that determines whether the window is in a minimized state.
	SetAccessibilityMinimized(accessibilityMinimized bool)
	// Sets a Boolean value that determines whether the window is modal.
	SetAccessibilityModal(accessibilityModal bool)
	// Sets the contents that follow the divider accessibility element.
	SetAccessibilityNextContents(accessibilityNextContents foundation.INSArray)
	// Sets the number of characters in the text.
	SetAccessibilityNumberOfCharacters(accessibilityNumberOfCharacters int)
	// Sets a Boolean value that determines whether the element’s grid is in row major order or in column major order.
	SetAccessibilityOrderedByRow(accessibilityOrderedByRow bool)
	// Sets the orientation of the accessibility element.
	SetAccessibilityOrientation(accessibilityOrientation NSAccessibilityOrientation)
	// Sets the overflow button for the toolbar.
	SetAccessibilityOverflowButton(accessibilityOverflowButton objectivec.IObject)
	// Sets the accessibility element’s parent in the accessibility hierarchy.
	SetAccessibilityParent(accessibilityParent objectivec.IObject)
	// Sets the placeholder value for the accessibility element.
	SetAccessibilityPlaceholderValue(accessibilityPlaceholderValue string)
	// Sets the contents that precede the divider accessibility element.
	SetAccessibilityPreviousContents(accessibilityPreviousContents foundation.INSArray)
	// Sets a Boolean value that determines whether the accessibility element contains protected content.
	SetAccessibilityProtectedContent(accessibilityProtectedContent bool)
	// Sets the child accessibility element that represents the window’s proxy icon.
	SetAccessibilityProxy(accessibilityProxy objectivec.IObject)
	// Sets a Boolean value that determines whether the accessibility element must have content for successful submission of a form.
	SetAccessibilityRequired(accessibilityRequired bool)
	// Sets the type of interface element that the accessibility element represents.
	SetAccessibilityRole(accessibilityRole NSAccessibilityRole)
	// Sets the localized, human-intelligible description of the accessibility element’s role, such as radio button.
	SetAccessibilityRoleDescription(accessibilityRoleDescription string)
	// Sets the number of rows in the accessibility element’s grid.
	SetAccessibilityRowCount(accessibilityRowCount int)
	// Sets the row header accessibility elements for the table or outline.
	SetAccessibilityRowHeaderUIElements(accessibilityRowHeaderUIElements foundation.INSArray)
	// Sets the row index range of the cell.
	SetAccessibilityRowIndexRange(accessibilityRowIndexRange foundation.NSRange)
	// Sets the row accessibility elements for the table or outline.
	SetAccessibilityRows(accessibilityRows foundation.INSArray)
	// Sets the type of markers for the ruler.
	SetAccessibilityRulerMarkerType(accessibilityRulerMarkerType NSAccessibilityRulerMarkerType)
	// Sets the search button for the search field.
	SetAccessibilitySearchButton(accessibilitySearchButton objectivec.IObject)
	// Sets the search menu for the search field.
	SetAccessibilitySearchMenu(accessibilitySearchMenu objectivec.IObject)
	// Sets a Boolean value that determines whether the accessibility element is currently in a selected state.
	SetAccessibilitySelected(accessibilitySelected bool)
	// Sets the currently selected cells for the table.
	SetAccessibilitySelectedCells(accessibilitySelectedCells foundation.INSArray)
	// Sets the accessibility element’s currently selected children.
	SetAccessibilitySelectedChildren(accessibilitySelectedChildren foundation.INSArray)
	// Sets the currently selected columns for the table or outline.
	SetAccessibilitySelectedColumns(accessibilitySelectedColumns foundation.INSArray)
	// Sets the currently selected rows for the table or outline.
	SetAccessibilitySelectedRows(accessibilitySelectedRows foundation.INSArray)
	// Sets the currently selected text.
	SetAccessibilitySelectedText(accessibilitySelectedText string)
	// Sets the range of the currently selected text.
	SetAccessibilitySelectedTextRange(accessibilitySelectedTextRange foundation.NSRange)
	// Sets an array of ranges for the currently selected text.
	SetAccessibilitySelectedTextRanges(accessibilitySelectedTextRanges []foundation.NSValue)
	// Sets the list of elements that the accessibility element is a title for.
	SetAccessibilityServesAsTitleForUIElements(accessibilityServesAsTitleForUIElements foundation.INSArray)
	// Sets the range of characters that the accessibility element displays.
	SetAccessibilitySharedCharacterRange(accessibilitySharedCharacterRange foundation.NSRange)
	// Sets the array of elements that shares the keyboard focus with the accessibility element.
	SetAccessibilitySharedFocusElements(accessibilitySharedFocusElements foundation.INSArray)
	// Sets the other elements that share text with the accessibility element.
	SetAccessibilitySharedTextUIElements(accessibilitySharedTextUIElements foundation.INSArray)
	// Sets the menu currently displaying for the accessibility element.
	SetAccessibilityShownMenu(accessibilityShownMenu objectivec.IObject)
	// Sets the accessibility element’s sort direction.
	SetAccessibilitySortDirection(accessibilitySortDirection NSAccessibilitySortDirection)
	// Sets the array that contains the views and splitter bar from the split view.
	SetAccessibilitySplitters(accessibilitySplitters foundation.INSArray)
	// Sets the specialized interface element type that the accessibility element represents.
	SetAccessibilitySubrole(accessibilitySubrole NSAccessibilitySubrole)
	// Sets the tab accessibility elements for the tab view.
	SetAccessibilityTabs(accessibilityTabs foundation.INSArray)
	// Sets the title of the accessibility element.
	SetAccessibilityTitle(accessibilityTitle string)
	// Sets the static text element that represents the accessibility element’s title.
	SetAccessibilityTitleUIElement(accessibilityTitleUIElement objectivec.IObject)
	// Sets the child accessibility element that represents the window’s toolbar button.
	SetAccessibilityToolbarButton(accessibilityToolbarButton objectivec.IObject)
	// Sets the top-level element that contains the accessibility element.
	SetAccessibilityTopLevelUIElement(accessibilityTopLevelUIElement objectivec.IObject)
	// Sets the URL for the accessibility element.
	SetAccessibilityURL(accessibilityURL foundation.NSURL)
	// Sets the human-readable description of the ruler’s units.
	SetAccessibilityUnitDescription(accessibilityUnitDescription string)
	// Sets the units used for the ruler.
	SetAccessibilityUnits(accessibilityUnits NSAccessibilityUnits)
	SetAccessibilityUserInputLabels(accessibilityUserInputLabels []string)
	// Sets the accessibility element’s value.
	SetAccessibilityValue(accessibilityValue objectivec.IObject)
	// Sets the human-readable description of the accessibility element’s value.
	SetAccessibilityValueDescription(accessibilityValueDescription string)
	// Sets the vertical scroll bar for the scroll view.
	SetAccessibilityVerticalScrollBar(accessibilityVerticalScrollBar objectivec.IObject)
	// Sets the description of the layout area’s vertical units.
	SetAccessibilityVerticalUnitDescription(accessibilityVerticalUnitDescription string)
	// Sets the units that the layout area uses for vertical values.
	SetAccessibilityVerticalUnits(accessibilityVerticalUnits NSAccessibilityUnits)
	// Sets the visible cells for the table.
	SetAccessibilityVisibleCells(accessibilityVisibleCells foundation.INSArray)
	// Sets the range of visible characters in the document.
	SetAccessibilityVisibleCharacterRange(accessibilityVisibleCharacterRange foundation.NSRange)
	// Sets the accessibility element’s visible child accessibility elements.
	SetAccessibilityVisibleChildren(accessibilityVisibleChildren foundation.INSArray)
	// Sets the visible columns for the table or outline.
	SetAccessibilityVisibleColumns(accessibilityVisibleColumns foundation.INSArray)
	// Sets the visible rows for the table or outline.
	SetAccessibilityVisibleRows(accessibilityVisibleRows foundation.INSArray)
	// Sets the warning value for the level indicator.
	SetAccessibilityWarningValue(accessibilityWarningValue objectivec.IObject)
	// Sets the window that contains the accessibility element.
	SetAccessibilityWindow(accessibilityWindow objectivec.IObject)
	// Sets the array that contains all the app’s windows.
	SetAccessibilityWindows(accessibilityWindows foundation.INSArray)
	// Sets the child accessibility element that represents the window’s zoom button.
	SetAccessibilityZoomButton(accessibilityZoomButton objectivec.IObject)
	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (c NSCell) Init() NSCell {
	rv := objc.Send[NSCell](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c NSCell) Autorelease() NSCell {
	rv := objc.Send[NSCell](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSCell creates a new NSCell instance.
func NewNSCell() NSCell {
	class := getNSCellClass()
	rv := objc.Send[NSCell](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSCell] instead.
//
//go:fix inline
func NewCell() NSCell {
	return NewNSCell()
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
func NewNSCellImageCell(image INSImage) NSCell {
	instance := getNSCellClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initImageCell:"), image)
	return NSCellFromID(rv)
}

// Deprecated: Use [NewNSCellImageCell] instead.
//
//go:fix inline
func NewCellImageCell(image INSImage) NSCell {
	return NewNSCellImageCell(image)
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
func NewNSCellTextCell(string_ string) NSCell {
	instance := getNSCellClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initTextCell:"), objc.String(string_))
	return NSCellFromID(rv)
}

// Deprecated: Use [NewNSCellTextCell] instead.
//
//go:fix inline
func NewCellTextCell(string_ string) NSCell {
	return NewNSCellTextCell(string_)
}

// See: https://developer.apple.com/documentation/AppKit/NSCell/init(coder:)
func NewNSCellWithCoder(coder foundation.INSCoder) NSCell {
	instance := getNSCellClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSCellFromID(rv)
}

// Deprecated: Use [NewNSCellWithCoder] instead.
//
//go:fix inline
func NewCellWithCoder(coder foundation.INSCoder) NSCell {
	return NewNSCellWithCoder(coder)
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
func (c NSCell) InitImageCell(image INSImage) NSCell {
	rv := objc.Send[NSCell](c.ID, objc.Sel("initImageCell:"), image)
	return rv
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
func (c NSCell) InitTextCell(string_ string) NSCell {
	rv := objc.Send[NSCell](c.ID, objc.Sel("initTextCell:"), objc.String(string_))
	return rv
}

// Sets the value for the specified cell attribute.
//
// parameter: The cell attribute whose value you want to set. Attributes include the
// receiver’s current state and whether it is disabled, editable, or
// highlighted.
//
// value: The new value for the attribute.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/setCellAttribute(_:to:)
func (c NSCell) SetCellAttributeTo(parameter NSCellAttribute, value int) {
	objc.Send[struct{}](c.ID, objc.Sel("setCellAttribute:to:"), parameter, value)
}

// Returns the value for the specified cell attribute.
//
// parameter: The cell attribute whose value you want to get. Attributes include the
// receiver’s current state and whether it is disabled, editable, or
// highlighted.
//
// # Return Value
//
// The value for the cell attribute specified by `aParameter`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/cellAttribute(_:)
func (c NSCell) CellAttribute(parameter NSCellAttribute) int {
	rv := objc.Send[int](c.ID, objc.Sel("cellAttribute:"), parameter)
	return rv
}

// Changes cell’s state to the next value in the sequence.
//
// # Discussion
//
// If a cell has three states, it cycles in this order: on, off, mixed, on,
// off, and so forth. If the cell has only two states, it toggles between
// them.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/setNextState()
func (c NSCell) SetNextState() {
	objc.Send[struct{}](c.ID, objc.Sel("setNextState"))
}

// Configures the textual and background attributes of the receiver’s field
// editor.
//
// textObj: The field editor to configure.
//
// # Return Value
//
// The configured field editor.
//
// # Discussion
//
// If the receiver is disabled, this method sets the text color to dark gray;
// otherwise the method sets it to the default color. If the receiver has a
// bezeled border, this method sets the background to the default color for
// text backgrounds; otherwise, the method sets it to the color of the
// receiver’s [NSControl] object.
//
// You should not use this method to substitute a new field editor.
// [NSCell.SetUpFieldEditorAttributes] is intended to modify the attributes of
// the text object (that is, the field editor) passed into it and return that
// text object. If you want to substitute your own field editor, use the
// [NSWindow.FieldEditorForObject] method or the
// [WindowWillReturnFieldEditorToObject] delegate method of [NSWindow].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/setUpFieldEditorAttributes(_:)
func (c NSCell) SetUpFieldEditorAttributes(textObj INSText) INSText {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("setUpFieldEditorAttributes:"), textObj)
	return NSTextFromID(rv)
}

// Sets the conditions on which the receiver sends action messages to its
// target.
//
// mask: A bit mask containing the conditions for sending the action. The only
// conditions that are actually checked are associated with the
// [NSLeftMouseDownMask], [NSLeftMouseUpMask], [NSLeftMouseDraggedMask], and
// [NSPeriodicMask] bits.
//
// # Return Value
//
// A bit mask containing the previous settings. This bit mask uses the same
// values as specified in the `mask` parameter.
//
// # Discussion
//
// You use this method during mouse tracking when the mouse button changes
// state, the mouse moves, or if the cell is marked to send its action
// continuously while tracking. Because of this, the only bits checked in
// `mask` are [NSLeftMouseDownMask], [NSLeftMouseUpMask],
// [NSLeftMouseDraggedMask], and [NSPeriodicMask], which are declared in the
// [NSEvent] class reference.
//
// You can use the [NSCell.Continuous] property to turn on the flag
// corresponding to [NSPeriodicMask] or [NSLeftMouseDraggedMask], whichever is
// appropriate to the given subclass of [NSCell].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/sendAction(on:)
//
// [NSLeftMouseDownMask]: https://developer.apple.com/documentation/AppKit/NSLeftMouseDownMask
// [NSLeftMouseDraggedMask]: https://developer.apple.com/documentation/AppKit/NSLeftMouseDraggedMask
// [NSLeftMouseUpMask]: https://developer.apple.com/documentation/AppKit/NSLeftMouseUpMask
// [NSPeriodicMask]: https://developer.apple.com/documentation/AppKit/NSPeriodicMask
//
// [NSLeftMouseDownMask]: https://developer.apple.com/documentation/AppKit/NSLeftMouseDownMask
// [NSLeftMouseDraggedMask]: https://developer.apple.com/documentation/AppKit/NSLeftMouseDraggedMask
// [NSLeftMouseUpMask]: https://developer.apple.com/documentation/AppKit/NSLeftMouseUpMask
// [NSPeriodicMask]: https://developer.apple.com/documentation/AppKit/NSPeriodicMask
func (c NSCell) SendActionOn(mask NSEventMask) int {
	rv := objc.Send[int](c.ID, objc.Sel("sendActionOn:"), mask)
	return rv
}

// Returns the menu associated with the cell and related to the specified
// event and frame.
//
// event: The event used to find the menu.
//
// cellFrame: The cell’s rectangle. This rectangle indicates the region containing the
// cursor.
//
// view: The view that manages the cell. This is usually the control object that
// owns the cell.
//
// # Return Value
//
// The menu associated with the cell and event parameters, or `nil` if no menu
// is set.
//
// # Discussion
//
// This method is usually invoked by the [NSControl] object (`aView`) managing
// the receiver. The default implementation gets the value of the
// [NSCell.Menu] property and returns `nil` if no menu has been set.
// Subclasses can override to customize the returned menu according to the
// event received and the area in which the mouse event occurs.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/menu(for:in:of:)
func (c NSCell) MenuForEventInRectOfView(event INSEvent, cellFrame corefoundation.CGRect, view INSView) INSMenu {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("menuForEvent:inRect:ofView:"), event, cellFrame, view)
	return NSMenuFromID(rv)
}

// Compares the string values of the receiver another cell, disregarding case.
//
// otherCell: The cell to compare against the receiver. This parameter must be of type
// [NSCell]; if it is not, this method raises [NSBadComparisonException].
//
// This value must not be `nil`. If the value is `nil`, the behavior is
// undefined and may change in future versions of macOS.
//
// # Return Value
//
// [NSOrderedAscending] if the string value of the receiver precedes the
// string value of `otherCell` in lexical ordering, [NSOrderedSame] if the
// string values are equivalent in lexical value, and [NSOrderedDescending]
// string value of the receiver follows the string value of `otherCell` in
// lexical ordering.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/compare(_:)
func (c NSCell) Compare(otherCell objectivec.IObject) foundation.ComparisonResult {
	rv := objc.Send[foundation.NSComparisonResult](c.ID, objc.Sel("compare:"), otherCell)
	return foundation.ComparisonResult(rv)
}

// Simulates a single mouse click on the receiver.
//
// sender: The object to use as the sender of the event (if the receiver’s control
// view is not valid). This object must be a subclass of [NSView].
//
// # Discussion
//
// This method performs the receiver’s action on its target. The receiver
// must be enabled to perform the action. If the receiver’s control view is
// valid, that view is used as the sender; otherwise, the value in `sender` is
// used.
//
// The receiver of this message must be a cell of type [NSActionCell]. This
// method raises an exception if the action message cannot be successfully
// sent.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/performClick(_:)
func (c NSCell) PerformClick(sender objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("performClick:"), sender)
}

// Sets the value of the receiver’s cell to the object value obtained from
// the specified object.
//
// sender: The object from which to take the value. This object must support the
// [NSCell.ObjectValue] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/takeObjectValueFrom(_:)
func (c NSCell) TakeObjectValueFrom(sender objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("takeObjectValueFrom:"), sender)
}

// Sets the value of the receiver’s cell to an integer value obtained from
// the specified object.
//
// sender: The object from which to take the value. This object must implement the
// [NSCell.IntegerValue] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/takeIntegerValueFrom(_:)
func (c NSCell) TakeIntegerValueFrom(sender objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("takeIntegerValueFrom:"), sender)
}

// Sets the value of the receiver’s cell to an integer value obtained from
// the specified object.
//
// sender: The object from which to take the value. This object must implement the
// [NSCell.IntValue] property.
//
// # Discussion
//
// Use the [NSCell.TakeIntegerValueFrom] method instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/takeIntValueFrom(_:)
func (c NSCell) TakeIntValueFrom(sender objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("takeIntValueFrom:"), sender)
}

// Sets the value of the receiver’s cell to the string value obtained from
// the specified object.
//
// sender: The object from which to take the value. This object must implement the
// [NSCell.StringValue] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/takeStringValueFrom(_:)
func (c NSCell) TakeStringValueFrom(sender objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("takeStringValueFrom:"), sender)
}

// Sets the value of the receiver’s cell to a double-precision
// floating-point value obtained from the specified object.
//
// sender: The object from which to take the value. This object must implement the
// [NSCell.DoubleValue] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/takeDoubleValueFrom(_:)
func (c NSCell) TakeDoubleValueFrom(sender objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("takeDoubleValueFrom:"), sender)
}

// Sets the value of the receiver’s cell to a single-precision
// floating-point value obtained from the specified object.
//
// sender: The object from which to take the value. This object must implement the
// [NSCell.FloatValue] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/takeFloatValueFrom(_:)
func (c NSCell) TakeFloatValueFrom(sender objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("takeFloatValueFrom:"), sender)
}

// Initiates the mouse tracking behavior in a cell.
//
// event: The event that caused the mouse tracking to occur.
//
// cellFrame: The receiver’s frame rectangle.
//
// controlView: The view containing the receiver. This is usually an [NSControl] object.
//
// flag: If true, mouse tracking continues until the user releases the mouse button.
// If false, tracking continues until the cursor leaves the tracking
// rectangle, specified by the `cellFrame` parameter, regardless of the mouse
// button state. See the discussion for more information.
//
// # Return Value
//
// true if the mouse tracking conditions are met, otherwise false.
//
// # Discussion
//
// This method is generally not overridden because the default implementation
// invokes other [NSCell] methods that can be overridden to handle specific
// events in a dragging session. This method’s return value depends on the
// `untilMouseUp` flag. If `untilMouseUp` is set to true, this method returns
// true if the mouse button goes up while the cursor is anywhere; false,
// otherwise. If `untilMouseUp` is set to false, this method returns true if
// the mouse button goes up while the cursor is within `cellFrame`; false,
// otherwise.
//
// This method first invokes [NSCell.StartTrackingAtInView]. If that method
// returns true, then as mouse-dragged events are intercepted,
// [NSCell.ContinueTrackingAtInView] is invoked until either the method
// returns false or the mouse is released. Finally,
// [NSCell.StopTrackingAtInViewMouseIsUp] is invoked if the mouse is released.
// If `untilMouseUp` is true, it’s invoked when the mouse button goes up
// while the cursor is anywhere. If `untilMouseUp` is false, it’s invoked
// when the mouse button goes up while the cursor is within `cellFrame`. You
// usually override one or more of these methods to respond to specific mouse
// events.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/trackMouse(with:in:of:untilMouseUp:)
func (c NSCell) TrackMouseInRectOfViewUntilMouseUp(event INSEvent, cellFrame corefoundation.CGRect, controlView INSView, flag bool) bool {
	rv := objc.Send[bool](c.ID, objc.Sel("trackMouse:inRect:ofView:untilMouseUp:"), event, cellFrame, controlView, flag)
	return rv
}

// Begins tracking mouse events within the receiver.
//
// startPoint: The initial location of the cursor.
//
// controlView: The [NSControl] object managing the receiver.
//
// # Return Value
//
// true if the receiver is set to respond continuously or set to respond when
// the mouse is dragged, otherwise false.
//
// # Discussion
//
// The [NSCell] implementation of [NSCell.TrackMouseInRectOfViewUntilMouseUp]
// invokes this method when tracking begins. Subclasses can override this
// method to implement special mouse-tracking behavior at the beginning of
// mouse tracking—for example, displaying a special cursor.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/startTracking(at:in:)
func (c NSCell) StartTrackingAtInView(startPoint corefoundation.CGPoint, controlView INSView) bool {
	rv := objc.Send[bool](c.ID, objc.Sel("startTrackingAt:inView:"), startPoint, controlView)
	return rv
}

// Returns a Boolean value that indicates whether mouse tracking should
// continue in the receiving cell.
//
// lastPoint: Contains either the initial location of the cursor when tracking began or
// the previous current point.
//
// currentPoint: The current location of the cursor.
//
// controlView: The [NSControl] object managing the receiver.
//
// # Return Value
//
// true if mouse tracking should continue, otherwise false.
//
// # Discussion
//
// This method is invoked in [NSCell.TrackMouseInRectOfViewUntilMouseUp]. The
// default implementation returns true if the cell is set to continuously send
// action messages to its target when the mouse button is down or the mouse is
// being dragged. Subclasses can override this method to provide more
// sophisticated tracking behavior.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/continueTracking(last:current:in:)
func (c NSCell) ContinueTrackingAtInView(lastPoint corefoundation.CGPoint, currentPoint corefoundation.CGPoint, controlView INSView) bool {
	rv := objc.Send[bool](c.ID, objc.Sel("continueTracking:at:inView:"), lastPoint, currentPoint, controlView)
	return rv
}

// Stops tracking mouse events within the receiver.
//
// lastPoint: Contains the previous position of the cursor.
//
// stopPoint: The current location of the cursor.
//
// controlView: The [NSControl] object managing the receiver.
//
// flag: If true, this method was invoked because the user released the mouse
// button; otherwise, if false, the cursor left the designated tracking
// rectangle.
//
// # Discussion
//
// The default [NSCell] implementation of
// [NSCell.TrackMouseInRectOfViewUntilMouseUp] invokes this method when the
// cursor has left the bounds of the receiver or the mouse button goes up. The
// default [NSCell] implementation of this method does nothing. Subclasses
// often override this method to provide customized tracking behavior. The
// following example increments the state of a tristate cell when the mouse
// button is clicked:
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/stopTracking(last:current:in:mouseIsUp:)
func (c NSCell) StopTrackingAtInViewMouseIsUp(lastPoint corefoundation.CGPoint, stopPoint corefoundation.CGPoint, controlView INSView, flag bool) {
	objc.Send[struct{}](c.ID, objc.Sel("stopTracking:at:inView:mouseIsUp:"), lastPoint, stopPoint, controlView, flag)
}

// Returns the initial delay and repeat values for continuous sending of
// action messages to target objects.
//
// delay: On input, a pointer to a floating-point variable. On output, the variable
// contains the current delay (measured in seconds) before messages are sent.
// This parameter must not be [NULL].
//
// interval: On input, a pointer to a floating point variable. On output, the variable
// contains the interval (measured in seconds) at which messages are sent.
// This parameter must not be [NULL].
//
// # Discussion
//
// The default implementation returns a delay of `0.2` and an interval of
// `0.025` seconds. Subclasses can override this method to supply their own
// delay and interval values.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/getPeriodicDelay(_:interval:)
func (c NSCell) GetPeriodicDelayInterval(delay *float32, interval *float32) {
	objc.Send[struct{}](c.ID, objc.Sel("getPeriodicDelay:interval:"), delay, interval)
}

// Returns hit testing information for the receiver.
//
// event: The current event.
//
// cellFrame: The cell’s frame.
//
// controlView: The control object in which the cell is located.
//
// # Return Value
//
// A constant that specifies the type of area in which the event
// occurred—see [NSCell.HitResult] for values.
//
// # Discussion
//
// You can use a bit-wise mask to look for a specific value when calling this
// method—see [NSCell.HitResult] for values.
//
// Generally, this method should be overridden by custom [NSCell] subclasses
// to return the correct result. Currently, it is called by some multi-cell
// views, such as [NSTableView].
//
// By default, [NSCell] looks at the cell type and does the following:
//
// - [NSImageCellType]: If the image exists and the event point is in the
// image returns [NSCellHitContentArea], otherwise [NSCellHitNone]. -
// [NSTextCellType] (also applies to [NSTextFieldCell]):
//
// If there is text: If the event point hits in the text, return
// [NSCellHitContentArea]. Additionally, if the cell is enabled return
// [NSCellHitContentArea] `|` [NSCellHitEditableTextArea].
//
// If there is not text: return [NSCellHitNone].
//
// - [NSNullCellType] (this is the default that applies to non text or image
// cells who don’t override [NSCell.HitTestForEventInRectOfView]):
//
// Return [NSCellHitContentArea] by default;
//
// If the cell not disabled, and it would track, return [NSCellHitContentArea]
// `|` [NSCellHitTrackableArea].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/hitTest(for:in:of:)
//
// [NSCell.HitResult]: https://developer.apple.com/documentation/AppKit/NSCell/HitResult
//
// [NSCell.HitResult]: https://developer.apple.com/documentation/AppKit/NSCell/HitResult
func (c NSCell) HitTestForEventInRectOfView(event INSEvent, cellFrame corefoundation.CGRect, controlView INSView) NSCellHitResult {
	rv := objc.Send[NSCellHitResult](c.ID, objc.Sel("hitTestForEvent:inRect:ofView:"), event, cellFrame, controlView)
	return NSCellHitResult(rv)
}

// Sets the receiver to show the I-beam cursor while it tracks the mouse.
//
// cellFrame: The rectangle in which to display the I-beam cursor.
//
// controlView: The control that manages the cell.
//
// # Discussion
//
// The receiver must be an enabled and selectable (or editable) text-type
// cell.
//
// This method is invoked by [NSView.ResetCursorRects] and in general you do
// not need to call this method unless you have a custom [NSView] that uses a
// cell.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/resetCursorRect(_:in:)
func (c NSCell) ResetCursorRectInView(cellFrame corefoundation.CGRect, controlView INSView) {
	objc.Send[struct{}](c.ID, objc.Sel("resetCursorRect:inView:"), cellFrame, controlView)
}

// Generates dragging image components with the specified frame in the view.
//
// frame: The bounding rectangle of the receiver.
//
// view: The view that manages the cell.
//
// # Return Value
//
// An array of [NSDraggingImageComponent] objects representing the cell.
//
// # Discussion
//
// The default implementation generates an image from the cell and return two
// components: one for [label] and another for [icon]. This is done by
// capturing the portion from the [NSCell.TitleRectForBounds] and
// [NSCell.ImageRectForBounds] methods respectively.
//
// This method can be subclassed and overridden to provide a custom set of
// [NSDraggingImageComponent] to create the drag image for the cell. This
// method is generally used by NSTableView/NSOutlineView.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/draggingImageComponents(withFrame:in:)
//
// [icon]: https://developer.apple.com/documentation/AppKit/NSDraggingItem/ImageComponentKey/icon
// [label]: https://developer.apple.com/documentation/AppKit/NSDraggingItem/ImageComponentKey/label
func (c NSCell) DraggingImageComponentsWithFrameInView(frame corefoundation.CGRect, view INSView) []NSDraggingImageComponent {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("draggingImageComponentsWithFrame:inView:"), frame, view)
	return objc.ConvertSlice(rv, func(id objc.ID) NSDraggingImageComponent {
		return NSDraggingImageComponentFromID(id)
	})
}

// Draws the focus ring for the control.
//
// cellFrame: The bounding rectangle of the receiver, or a portion of the bounding
// rectangle.
//
// controlView: The view that manages the cell.
//
// # Discussion
//
// Implemented by NSCell subclasses to draw the appropriate focus ring for the
// control The default implementation does nothing.
//
// The Application Kit automatically invokes this method when appropriate, to
// render the view’s focus ring. The view must be eligible to become its
// window’s [NSWindow.FirstResponder], by overriding
// [NSResponder.AcceptsFirstResponder] returning true.
//
// The focus ring is rendered using the style specified by the
// [NSCell.FocusRingType] property, which must not be [NSFocusRingTypeNone]
// unless you want to suppress drawing of the focus ring. An implementation of
// “ can assume that it is drawing in the view’s bounds, and that the fill
// and stroke colors have been set to an arbitrary fully opaque color. It
// needs only draw the desired focus ring shape or an image or other object
// whose outline defines the focus ring mask.
//
// This new OS X v10.7 focus ring API should no longer call
// [NSSetFocusRingStyle]() and perform it’s own drawing.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/drawFocusRingMask(withFrame:in:)
func (c NSCell) DrawFocusRingMaskWithFrameInView(cellFrame corefoundation.CGRect, controlView INSView) {
	objc.Send[struct{}](c.ID, objc.Sel("drawFocusRingMaskWithFrame:inView:"), cellFrame, controlView)
}

// Returns the bounds of the focus ring mask.
//
// cellFrame: The bounding rectangle of the receiver, or a portion of the bounding
// rectangle.
//
// controlView: The view that manages the cell.
//
// # Return Value
//
// Returns a rectangle encompassing the focus ring bounds in the `controlView`
// coordinate space.
//
// # Discussion
//
// Implemented by [NSCell] subclasses to allow the cell to provide the
// rectangular bounds of the focus ring mask for the cell.
//
// The default implementation returns an empty value. Subclasses are expected
// to implement this method if they intend to draw a focus ring.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/focusRingMaskBounds(forFrame:in:)
func (c NSCell) FocusRingMaskBoundsForFrameInView(cellFrame corefoundation.CGRect, controlView INSView) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](c.ID, objc.Sel("focusRingMaskBoundsForFrame:inView:"), cellFrame, controlView)
	return corefoundation.CGRect(rv)
}

// Recalculates the cell geometry.
//
// rect: The reference rectangle to use when calculating the cell information.
//
// # Discussion
//
// Objects (such as controls) that manage [NSCell] objects generally maintain
// a flag that informs them if any of their cells have been modified in such a
// way that the location or size of the cell should be recomputed. If so,
// [calcSize()] method of [NSControl] is automatically invoked prior to the
// display of the cell, and that method invokes the [NSCell.CalcDrawInfo]
// method of the cell.
//
// The default implementation of this method does nothing.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/calcDrawInfo(_:)
//
// [calcSize()]: https://developer.apple.com/documentation/AppKit/NSControl/calcSize()
func (c NSCell) CalcDrawInfo(rect corefoundation.CGRect) {
	objc.Send[struct{}](c.ID, objc.Sel("calcDrawInfo:"), rect)
}

// Returns the minimum size needed to display the receiver, constraining it to
// the specified rectangle.
//
// rect: The size of the cell, or the size of the `aRect` parameter if the cell is
// not a text or image cell. If the cell is an image cell but no image has
// been set, returns [NSZeroSize].
//
// # Discussion
//
// This method takes into account of the size of the image or text within a
// certain offset determined by the border type of the cell. If the receiver
// is of text type, the text is resized to fit within `aRect` (as much as
// `aRect` is within the bounds of the cell).
//
// To support constraint-based layout, when the content of a custom cell
// changes in such a way that the return value of this method would change,
// the cell needs to notify its control of the change by calling the
// control’s [NSControl.InvalidateIntrinsicContentSizeForCell] method.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/cellSize(forBounds:)
func (c NSCell) CellSizeForBounds(rect corefoundation.CGRect) corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](c.ID, objc.Sel("cellSizeForBounds:"), rect)
	return corefoundation.CGSize(rv)
}

// Returns the rectangle within which the receiver draws itself
//
// rect: The bounding rectangle of the receiver.
//
// # Return Value
//
// The rectangle in which the receiver draws itself. This rectangle is
// slightly inset from the one in `theRect`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/drawingRect(forBounds:)
func (c NSCell) DrawingRectForBounds(rect corefoundation.CGRect) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](c.ID, objc.Sel("drawingRectForBounds:"), rect)
	return corefoundation.CGRect(rv)
}

// Returns the rectangle in which the receiver draws its image.
//
// rect: The bounding rectangle of the receiver.
//
// # Return Value
//
// The rectangle in which the receiver draws its image. This rectangle is
// slightly offset from the one in `theRect`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/imageRect(forBounds:)
func (c NSCell) ImageRectForBounds(rect corefoundation.CGRect) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](c.ID, objc.Sel("imageRectForBounds:"), rect)
	return corefoundation.CGRect(rv)
}

// Returns the rectangle in which the receiver draws its title text.
//
// rect: The bounding rectangle of the receiver.
//
// # Return Value
//
// The rectangle in which the receiver draws its title text.
//
// # Discussion
//
// If the receiver is a text-type cell, this method resizes the drawing
// rectangle for the title (`theRect`) inward by a small offset to accommodate
// the cell border. If the receiver is not a text-type cell, the method does
// nothing.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/titleRect(forBounds:)
func (c NSCell) TitleRectForBounds(rect corefoundation.CGRect) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](c.ID, objc.Sel("titleRectForBounds:"), rect)
	return corefoundation.CGRect(rv)
}

// Draws the receiver’s border and then draws the interior of the cell.
//
// cellFrame: The bounding rectangle of the receiver.
//
// controlView: The control that manages the cell.
//
// # Discussion
//
// This method draws the cell in the currently focused view, which can be
// different from the `controlView` passed in. Taking advantage of this
// behavior is not recommended, however.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/draw(withFrame:in:)
func (c NSCell) DrawWithFrameInView(cellFrame corefoundation.CGRect, controlView INSView) {
	objc.Send[struct{}](c.ID, objc.Sel("drawWithFrame:inView:"), cellFrame, controlView)
}

// Returns the color the receiver uses when drawing the selection highlight.
//
// cellFrame: The bounding rectangle of the receiver.
//
// controlView: The control that manages the cell.
//
// # Return Value
//
// The color the receiver uses when drawing the selection highlight.
//
// # Discussion
//
// You should not assume that a cell would necessarily want to draw itself
// with the value returned from [NSColorClass.SelectedControlColor]. A cell
// may wish to draw with different a selection highlight color depending on
// such things as the key state of its `controlView`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/highlightColor(withFrame:in:)
func (c NSCell) HighlightColorWithFrameInView(cellFrame corefoundation.CGRect, controlView INSView) INSColor {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("highlightColorWithFrame:inView:"), cellFrame, controlView)
	return NSColorFromID(rv)
}

// Draws the interior portion of the receiver, which includes the image or
// text portion but does not include the border.
//
// cellFrame: The bounding rectangle of the receiver, or a portion of the bounding
// rectangle.
//
// controlView: The control that manages the cell.
//
// # Discussion
//
// Text-type [NSCell] objects display their contents in a rectangle slightly
// inset from `cellFrame` using a global [NSText] object. Image-type [NSCell]
// objects display their contents centered within `cellFrame`. If the proper
// attributes are set, this method also displays the dotted-line rectangle to
// indicate if the control is the first responder and highlights the cell.
// This method is invoked from the [NSControl.DrawCellInside] method of
// [NSControl] to visually update what the cell displays when its contents
// change. The drawing done by the [NSCell] implementation is minimal and
// becomes more complex in objects such as [NSButtonCell] and [NSSliderCell].
//
// This method draws the cell in the currently focused view, which can be
// different from the `controlView` passed in. Taking advantage of this is not
// recommended.
//
// Subclasses often override this method to provide more sophisticated drawing
// of cell contents. Because [NSCell.DrawWithFrameInView] invokes
// [NSCell.DrawInteriorWithFrameInView] after it draws the cell’s border, do
// not invoke [NSCell.DrawWithFrameInView] in your override implementation.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/drawInterior(withFrame:in:)
func (c NSCell) DrawInteriorWithFrameInView(cellFrame corefoundation.CGRect, controlView INSView) {
	objc.Send[struct{}](c.ID, objc.Sel("drawInteriorWithFrame:inView:"), cellFrame, controlView)
}

// Redraws the receiver with the specified highlight setting.
//
// flag: If true, the cell is redrawn with a highlight; otherwise, if false, the
// highlight is removed.
//
// cellFrame: The bounding rectangle of the receiver.
//
// controlView: The control that manages the cell.
//
// # Discussion
//
// Note that the [NSCell] highlighting does not appear when highlighted cells
// are printed (although instances of [NSTextFieldCell], [NSButtonCell], and
// others can print themselves highlighted). Generally, you cannot depend on
// highlighting being printed because implementations of this method may
// choose (or not choose) to use transparency.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/highlight(_:withFrame:in:)
func (c NSCell) HighlightWithFrameInView(flag bool, cellFrame corefoundation.CGRect, controlView INSView) {
	objc.Send[struct{}](c.ID, objc.Sel("highlight:withFrame:inView:"), flag, cellFrame, controlView)
}

// Begins editing of the receiver’s text using the specified field editor.
//
// rect: The bounding rectangle of the cell.
//
// controlView: The control that manages the cell.
//
// textObj: The field editor to use for editing the cell.
//
// delegate: The object to use as a delegate for the field editor (`textObj` parameter).
// This delegate object receives various [NSText] delegation and notification
// methods during the course of editing the cell’s contents.
//
// event: The [NSLeftMouseDown] event that initiated the editing behavior.
//
// # Discussion
//
// If the receiver isn’t a text-type [NSCell] object, no editing is
// performed. Otherwise, the field editor (`textObj`) is sized to `aRect` and
// its superview is set to `controlView`, so it exactly covers the receiver.
// The field editor is then activated and editing begins. It’s the
// responsibility of the delegate to end editing when responding to
// [TextShouldEndEditing]. Upon ending the editing session, the delegate
// should remove any data from the field editor.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/edit(withFrame:in:editor:delegate:event:)
func (c NSCell) EditWithFrameInViewEditorDelegateEvent(rect corefoundation.CGRect, controlView INSView, textObj INSText, delegate objectivec.IObject, event INSEvent) {
	objc.Send[struct{}](c.ID, objc.Sel("editWithFrame:inView:editor:delegate:event:"), rect, controlView, textObj, delegate, event)
}

// Selects the specified text range in the cell’s field editor.
//
// rect: The bounding rectangle of the cell.
//
// controlView: The control that manages the cell.
//
// textObj: The field editor to use for editing the cell.
//
// delegate: The object to use as a delegate for the field editor (`textObj` parameter).
// This delegate object receives various [NSText] delegation and notification
// methods during the course of editing the cell’s contents.
//
// selStart: The start of the text selection.
//
// selLength: The length of the text range.
//
// # Discussion
//
// This method is similar to [NSCell.EditWithFrameInViewEditorDelegateEvent],
// except that it can be invoked in any situation, not only on a mouse-down
// event. This method returns without doing anything if `controlView`,
// `textObj`, or the receiver is `nil`, or if the receiver has no font set for
// it.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/select(withFrame:in:editor:delegate:start:length:)
func (c NSCell) SelectWithFrameInViewEditorDelegateStartLength(rect corefoundation.CGRect, controlView INSView, textObj INSText, delegate objectivec.IObject, selStart int, selLength int) {
	objc.Send[struct{}](c.ID, objc.Sel("selectWithFrame:inView:editor:delegate:start:length:"), rect, controlView, textObj, delegate, selStart, selLength)
}

// Ends the editing of text in the receiver using the specified field editor.
//
// textObj: The field editor currently handling the editing of the cell’s content.
//
// # Discussion
//
// Ends any editing of text that began with a call to
// [NSCell.EditWithFrameInViewEditorDelegateEvent] or
// [NSCell.SelectWithFrameInViewEditorDelegateStartLength].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/endEditing(_:)
func (c NSCell) EndEditing(textObj INSText) {
	objc.Send[struct{}](c.ID, objc.Sel("endEditing:"), textObj)
}

// Returns a custom field editor for editing in the view.
//
// controlView: The view containing cells that require a custom field editor.
//
// # Return Value
//
// A custom field editor. The field editor must have [NSTextView.FieldEditor]
// set to true.
//
// # Discussion
//
// This is an override point for [NSCell] subclasses designed to use their own
// custom field editors. This message is sent to the selected cell of
// `aControlView` using the [NSWindow] method in
// [NSWindow.FieldEditorForObject].
//
// Returning non-`nil` from this method indicates skipping the standard field
// editor querying processes including [WindowWillReturnFieldEditorToObject]
// delegation.
//
// The default implementation returns `nil`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/fieldEditor(for:)
func (c NSCell) FieldEditorForView(controlView INSView) INSTextView {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("fieldEditorForView:"), controlView)
	return NSTextViewFromID(rv)
}

// Returns the expansion cell frame for the receiver.
//
// cellFrame: The frame for the receiver.
//
// view: The view in which the receiver will be drawn.
//
// # Return Value
//
// The expansion cell frame for the receiver. If the frame is not too small,
// return an empty rect ([NSZeroRect]), and no expansion tool tip view will be
// shown.
//
// # Discussion
//
// This method allows the cell to return an expansion cell frame if
// `cellFrame` is too small for the entire contents in the view. When the
// mouse is hovered over the cell in certain controls, the full cell contents
// are shown in a special floating tool tip view. By default, [NSCell] returns
// [NSZeroRect], while some subclasses (such as [NSTextFieldCell]) will return
// the proper frame when required.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/expansionFrame(withFrame:in:)
//
// [NSZeroRect]: https://developer.apple.com/documentation/Foundation/NSZeroRect
func (c NSCell) ExpansionFrameWithFrameInView(cellFrame corefoundation.CGRect, view INSView) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](c.ID, objc.Sel("expansionFrameWithFrame:inView:"), cellFrame, view)
	return corefoundation.CGRect(rv)
}

// Instructs the receiver to draw in an expansion frame.
//
// cellFrame: The frame in which to draw.
//
// view: The view in which to draw. This view may be different from the original
// view that the cell appeared in.
//
// # Discussion
//
// This method allows the cell to perform custom expansion tool tip drawing.
// By default, [NSCell] simply calls [NSCell.DrawWithFrameInView].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/draw(withExpansionFrame:in:)
func (c NSCell) DrawWithExpansionFrameInView(cellFrame corefoundation.CGRect, view INSView) {
	objc.Send[struct{}](c.ID, objc.Sel("drawWithExpansionFrame:inView:"), cellFrame, view)
}

// See: https://developer.apple.com/documentation/AppKit/NSCell/init(coder:)
func (c NSCell) InitWithCoder(coder foundation.INSCoder) NSCell {
	rv := objc.Send[NSCell](c.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// Returns the activation point for the user interface element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityActivationPoint()
func (c NSCell) AccessibilityActivationPoint() corefoundation.CGPoint {
	rv := objc.Send[corefoundation.CGPoint](c.ID, objc.Sel("accessibilityActivationPoint"))
	return corefoundation.CGPoint(rv)
}

// Returns the allowed values for the slider accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityAllowedValues()
func (c NSCell) AccessibilityAllowedValues() []foundation.NSNumber {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("accessibilityAllowedValues"))
	return objc.ConvertSlice(rv, func(id objc.ID) foundation.NSNumber {
		return foundation.NSNumberFromID(id)
	})
}

// Returns the child accessibility element with the current focus.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityApplicationFocusedUIElement()
func (c NSCell) AccessibilityApplicationFocusedUIElement() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityApplicationFocusedUIElement"))
	return objectivec.Object{ID: rv}
}

// Returns the attributed substring for the specified range of characters.
//
// range: The range of characters.
//
// # Return Value
//
// An attributed string representing the specified characters.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityAttributedString(for:)
func (c NSCell) AccessibilityAttributedStringForRange(range_ foundation.NSRange) foundation.NSAttributedString {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityAttributedStringForRange:"), range_)
	return foundation.NSAttributedStringFromID(rv)
}

// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityAttributedUserInputLabels()
func (c NSCell) AccessibilityAttributedUserInputLabels() []foundation.NSAttributedString {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("accessibilityAttributedUserInputLabels"))
	return objc.ConvertSlice(rv, func(id objc.ID) foundation.NSAttributedString {
		return foundation.NSAttributedStringFromID(id)
	})
}

// Returns the child accessibility element that represents the window’s
// cancel button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityCancelButton()
func (c NSCell) AccessibilityCancelButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityCancelButton"))
	return objectivec.Object{ID: rv}
}

// Returns the cell at the specified column and row.
//
// column: The column index.
//
// row: The row index.
//
// # Return Value
//
// The cell specified by the column and row indexes.
//
// # Discussion
//
// This property is required for all elements that function as cell-based
// tables.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityCell(forColumn:row:)
func (c NSCell) AccessibilityCellForColumnRow(column int, row int) objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityCellForColumn:row:"), column, row)
	return objectivec.Object{ID: rv}
}

// Returns the child accessibility elements in the accessibility hierarchy.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityChildren()
func (c NSCell) AccessibilityChildren() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityChildren"))
	return foundation.NSArrayFromID(rv)
}

// Returns the array of child accessibility elements in order for linear
// navigation.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityChildrenInNavigationOrder()
func (c NSCell) AccessibilityChildrenInNavigationOrder() []objectivec.IObject {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("accessibilityChildrenInNavigationOrder"))
	return objc.ConvertSlice(rv, func(id objc.ID) objectivec.IObject {
		return objectivec.Object{ID: id}
	})
}

// Returns the clear button for the search field.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityClearButton()
func (c NSCell) AccessibilityClearButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityClearButton"))
	return objectivec.Object{ID: rv}
}

// Returns the child accessibility element that represents the window’s
// close button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityCloseButton()
func (c NSCell) AccessibilityCloseButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityCloseButton"))
	return objectivec.Object{ID: rv}
}

// Returns the number of columns in the accessibility element’s grid.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityColumnCount()
func (c NSCell) AccessibilityColumnCount() int {
	rv := objc.Send[int](c.ID, objc.Sel("accessibilityColumnCount"))
	return rv
}

// Returns the column header accessibility elements for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityColumnHeaderUIElements()
func (c NSCell) AccessibilityColumnHeaderUIElements() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityColumnHeaderUIElements"))
	return foundation.NSArrayFromID(rv)
}

// Returns the column index range of the cell.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityColumnIndexRange()
func (c NSCell) AccessibilityColumnIndexRange() foundation.Range {
	rv := objc.Send[foundation.NSRange](c.ID, objc.Sel("accessibilityColumnIndexRange"))
	return foundation.Range(rv)
}

// Returns the column titles for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityColumnTitles()
func (c NSCell) AccessibilityColumnTitles() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityColumnTitles"))
	return foundation.NSArrayFromID(rv)
}

// Returns the column accessibility elements for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityColumns()
func (c NSCell) AccessibilityColumns() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityColumns"))
	return foundation.NSArrayFromID(rv)
}

// Returns the contents of the current accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityContents()
func (c NSCell) AccessibilityContents() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityContents"))
	return foundation.NSArrayFromID(rv)
}

// Returns the critical value for the level indicator.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityCriticalValue()
func (c NSCell) AccessibilityCriticalValue() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityCriticalValue"))
	return objectivec.Object{ID: rv}
}

// Returns the custom actions of the current accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityCustomActions()
func (c NSCell) AccessibilityCustomActions() []NSAccessibilityCustomAction {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("accessibilityCustomActions"))
	return objc.ConvertSlice(rv, func(id objc.ID) NSAccessibilityCustomAction {
		return NSAccessibilityCustomActionFromID(id)
	})
}

// Returns the custom rotors of the current accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityCustomRotors()
func (c NSCell) AccessibilityCustomRotors() []NSAccessibilityCustomRotor {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("accessibilityCustomRotors"))
	return objc.ConvertSlice(rv, func(id objc.ID) NSAccessibilityCustomRotor {
		return NSAccessibilityCustomRotorFromID(id)
	})
}

// Returns the decrement button for the stepper accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityDecrementButton()
func (c NSCell) AccessibilityDecrementButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityDecrementButton"))
	return objectivec.Object{ID: rv}
}

// Returns the child accessibility element that represents the window’s
// default button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityDefaultButton()
func (c NSCell) AccessibilityDefaultButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityDefaultButton"))
	return objectivec.Object{ID: rv}
}

// Returns the row disclosing the current row.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityDisclosedByRow()
func (c NSCell) AccessibilityDisclosedByRow() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityDisclosedByRow"))
	return objectivec.Object{ID: rv}
}

// Returns the rows that the current row discloses.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityDisclosedRows()
func (c NSCell) AccessibilityDisclosedRows() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityDisclosedRows"))
	return objectivec.Object{ID: rv}
}

// Returns the indention level for the row.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityDisclosureLevel()
func (c NSCell) AccessibilityDisclosureLevel() int {
	rv := objc.Send[int](c.ID, objc.Sel("accessibilityDisclosureLevel"))
	return rv
}

// Returns the URL for the file that the accessibility element represents.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityDocument()
func (c NSCell) AccessibilityDocument() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityDocument"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the icon for the app’s menu bar extra.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityExtrasMenuBar()
func (c NSCell) AccessibilityExtrasMenuBar() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityExtrasMenuBar"))
	return objectivec.Object{ID: rv}
}

// Returns the filename for the file that the accessibility element
// represents.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityFilename()
func (c NSCell) AccessibilityFilename() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityFilename"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the child window with the current focus.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityFocusedWindow()
func (c NSCell) AccessibilityFocusedWindow() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityFocusedWindow"))
	return objectivec.Object{ID: rv}
}

// Returns the accessibility element’s frame in screen coordinates.
//
// # Return Value
//
// The element’s frame in screen coordinates.
//
// # Discussion
//
// This method is the getter for the [NSAccessibilityProtocol] protocol’s
// [NSWindow.AccessibilityFrame] property. This method is called whenever
// accessibility clients request the [size] or [position] attributes.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityElementProtocol/accessibilityFrame()
//
// [position]: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/Attribute/position
// [size]: https://developer.apple.com/documentation/AppKit/NSAccessibility-swift.struct/Attribute/size
func (c NSCell) AccessibilityFrame() corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](c.ID, objc.Sel("accessibilityFrame"))
	return corefoundation.CGRect(rv)
}

// Returns the rectangle that encloses the specified range of characters.
//
// range: The range of characters.
//
// # Return Value
//
// The rectangle that encloses the specified characters.
//
// # Discussion
//
// If the range crosses a line boundary, the returned rectangle fully encloses
// all the lines of characters.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityFrame(for:)
func (c NSCell) AccessibilityFrameForRange(range_ foundation.NSRange) corefoundation.CGRect {
	rv := objc.Send[corefoundation.CGRect](c.ID, objc.Sel("accessibilityFrameForRange:"), range_)
	return corefoundation.CGRect(rv)
}

// Returns the child accessibility element that represents the window’s
// full-screen button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityFullScreenButton()
func (c NSCell) AccessibilityFullScreenButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityFullScreenButton"))
	return objectivec.Object{ID: rv}
}

// Returns the child accessibility element that represents the window’s grow
// area.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityGrowArea()
func (c NSCell) AccessibilityGrowArea() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityGrowArea"))
	return objectivec.Object{ID: rv}
}

// Returns the drag handle elements for the layout item element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityHandles()
func (c NSCell) AccessibilityHandles() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityHandles"))
	return foundation.NSArrayFromID(rv)
}

// Returns the header for the table view.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityHeader()
func (c NSCell) AccessibilityHeader() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityHeader"))
	return objectivec.Object{ID: rv}
}

// Returns the help text for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityHelp()
func (c NSCell) AccessibilityHelp() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityHelp"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the horizontal scroll bar for the scroll view.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityHorizontalScrollBar()
func (c NSCell) AccessibilityHorizontalScrollBar() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityHorizontalScrollBar"))
	return objectivec.Object{ID: rv}
}

// Returns the description of the layout area’s horizontal units.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityHorizontalUnitDescription()
func (c NSCell) AccessibilityHorizontalUnitDescription() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityHorizontalUnitDescription"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the units that the layout area uses for horizontal values.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityHorizontalUnits()
func (c NSCell) AccessibilityHorizontalUnits() NSAccessibilityUnits {
	rv := objc.Send[NSAccessibilityUnits](c.ID, objc.Sel("accessibilityHorizontalUnits"))
	return NSAccessibilityUnits(rv)
}

// Returns the accessibility element’s identity.
//
// # Return Value
//
// Returns the unique ID for the accessibility element. It is often used in
// automated testing.
//
// # Discussion
//
// This method is the getter for the [NSAccessibilityProtocol] protocol’s
// [NSWindow.AccessibilityIdentifier] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityElementProtocol/accessibilityIdentifier()
func (c NSCell) AccessibilityIdentifier() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityIdentifier"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the increment button for the stepper accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityIncrementButton()
func (c NSCell) AccessibilityIncrementButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityIncrementButton"))
	return objectivec.Object{ID: rv}
}

// Returns the index of the row or column that the accessibility element
// represents.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityIndex()
func (c NSCell) AccessibilityIndex() int {
	rv := objc.Send[int](c.ID, objc.Sel("accessibilityIndex"))
	return rv
}

// Returns the line number that contains the insertion point.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityInsertionPointLineNumber()
func (c NSCell) AccessibilityInsertionPointLineNumber() int {
	rv := objc.Send[int](c.ID, objc.Sel("accessibilityInsertionPointLineNumber"))
	return rv
}

// Returns a short description of the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityLabel()
func (c NSCell) AccessibilityLabel() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityLabel"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the child label elements for the slider accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityLabelUIElements()
func (c NSCell) AccessibilityLabelUIElements() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityLabelUIElements"))
	return foundation.NSArrayFromID(rv)
}

// Returns the value of the label accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityLabelValue()
func (c NSCell) AccessibilityLabelValue() float32 {
	rv := objc.Send[float32](c.ID, objc.Sel("accessibilityLabelValue"))
	return rv
}

// Converts the provided point in screen coordinates to a point in the layout
// area’s coordinate system.
//
// point: A point in the screen’s coordinate system.
//
// # Return Value
//
// A point in the layout area’s coordinate system.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityLayoutPoint(forScreenPoint:)
func (c NSCell) AccessibilityLayoutPointForScreenPoint(point corefoundation.CGPoint) corefoundation.CGPoint {
	rv := objc.Send[corefoundation.CGPoint](c.ID, objc.Sel("accessibilityLayoutPointForScreenPoint:"), point)
	return corefoundation.CGPoint(rv)
}

// Converts the provided size in screen coordinates to a size in the layout
// area’s coordinate system.
//
// size: A size in the screen’s coordinate system.
//
// # Return Value
//
// A size in the layout area’s coordinate system.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityLayoutSize(forScreenSize:)
func (c NSCell) AccessibilityLayoutSizeForScreenSize(size corefoundation.CGSize) corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](c.ID, objc.Sel("accessibilityLayoutSizeForScreenSize:"), size)
	return corefoundation.CGSize(rv)
}

// Returns the line number for the line that contains the specified character
// index.
//
// index: The index for a character.
//
// # Return Value
//
// The line number for the line holding the specified character index.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityLine(for:)
func (c NSCell) AccessibilityLineForIndex(index int) int {
	rv := objc.Send[int](c.ID, objc.Sel("accessibilityLineForIndex:"), index)
	return rv
}

// Returns the elements that have links with the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityLinkedUIElements()
func (c NSCell) AccessibilityLinkedUIElements() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityLinkedUIElements"))
	return foundation.NSArrayFromID(rv)
}

// Returns the app’s main window.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityMainWindow()
func (c NSCell) AccessibilityMainWindow() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityMainWindow"))
	return objectivec.Object{ID: rv}
}

// Returns the user interface element that functions as a marker group for the
// ruler accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityMarkerGroupUIElement()
func (c NSCell) AccessibilityMarkerGroupUIElement() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityMarkerGroupUIElement"))
	return objectivec.Object{ID: rv}
}

// Returns the human-readable description of the marker type.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityMarkerTypeDescription()
func (c NSCell) AccessibilityMarkerTypeDescription() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityMarkerTypeDescription"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the array of marker accessibility elements for the ruler.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityMarkerUIElements()
func (c NSCell) AccessibilityMarkerUIElements() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityMarkerUIElements"))
	return foundation.NSArrayFromID(rv)
}

// Returns the marker values for the ruler.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityMarkerValues()
func (c NSCell) AccessibilityMarkerValues() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityMarkerValues"))
	return objectivec.Object{ID: rv}
}

// Returns the maximum value for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityMaxValue()
func (c NSCell) AccessibilityMaxValue() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityMaxValue"))
	return objectivec.Object{ID: rv}
}

// Returns the app’s menu bar.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityMenuBar()
func (c NSCell) AccessibilityMenuBar() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityMenuBar"))
	return objectivec.Object{ID: rv}
}

// Returns the minimum value for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityMinValue()
func (c NSCell) AccessibilityMinValue() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityMinValue"))
	return objectivec.Object{ID: rv}
}

// Returns the child accessibility element that represents the window’s
// minimize button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityMinimizeButton()
func (c NSCell) AccessibilityMinimizeButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityMinimizeButton"))
	return objectivec.Object{ID: rv}
}

// Returns the contents that follow the divider accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityNextContents()
func (c NSCell) AccessibilityNextContents() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityNextContents"))
	return foundation.NSArrayFromID(rv)
}

// Returns the number of characters in the text.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityNumberOfCharacters()
func (c NSCell) AccessibilityNumberOfCharacters() int {
	rv := objc.Send[int](c.ID, objc.Sel("accessibilityNumberOfCharacters"))
	return rv
}

// Returns the orientation of the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityOrientation()
func (c NSCell) AccessibilityOrientation() NSAccessibilityOrientation {
	rv := objc.Send[NSAccessibilityOrientation](c.ID, objc.Sel("accessibilityOrientation"))
	return NSAccessibilityOrientation(rv)
}

// Returns the overflow button for the toolbar.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityOverflowButton()
func (c NSCell) AccessibilityOverflowButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityOverflowButton"))
	return objectivec.Object{ID: rv}
}

// Returns the accessibility element’s parent in the accessibility
// hierarchy.
//
// # Return Value
//
// The element’s parent in the accessibility hierarchy.
//
// # Discussion
//
// This method is the getter for the [NSAccessibilityProtocol] protocol’s
// [NSWindow.AccessibilityParent] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityElementProtocol/accessibilityParent()
func (c NSCell) AccessibilityParent() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityParent"))
	return objectivec.Object{ID: rv}
}

// Cancels the current operation.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformCancel()
func (c NSCell) AccessibilityPerformCancel() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformCancel"))
	return rv
}

// Simulates pressing Return in the accessibility element.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// # Discussion
//
// Use this method on elements that take keyboard input, such as a text field.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformConfirm()
func (c NSCell) AccessibilityPerformConfirm() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformConfirm"))
	return rv
}

// Decrements the accessibility element’s value.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// # Discussion
//
// Use this method on elements that have an adjustable
// [NSWindow.AccessibilityValue] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformDecrement()
func (c NSCell) AccessibilityPerformDecrement() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformDecrement"))
	return rv
}

// Deletes the accessibility element’s value.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// # Discussion
//
// Use this method on elements with values.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformDelete()
func (c NSCell) AccessibilityPerformDelete() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformDelete"))
	return rv
}

// Increments the accessibility element’s value.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// # Discussion
//
// Use this method on elements that have an adjustable
// [NSWindow.AccessibilityValue] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformIncrement()
func (c NSCell) AccessibilityPerformIncrement() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformIncrement"))
	return rv
}

// Selects the accessibility element.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// # Discussion
//
// Use this method on selectable elements, such as a menu item.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformPick()
func (c NSCell) AccessibilityPerformPick() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformPick"))
	return rv
}

// Simulates clicking the accessibility element.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// # Discussion
//
// Use this method on elements that behave like buttons.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformPress()
func (c NSCell) AccessibilityPerformPress() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformPress"))
	return rv
}

// Brings the window to the front.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// # Discussion
//
// The window behaves as if you had clicked on the window’s title bar.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformRaise()
func (c NSCell) AccessibilityPerformRaise() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformRaise"))
	return rv
}

// Displays the accessibility element’s alternative UI.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// # Discussion
//
// Use this method to trigger changes to the UI due to a mouse-hover or
// similar event.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformShowAlternateUI()
func (c NSCell) AccessibilityPerformShowAlternateUI() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformShowAlternateUI"))
	return rv
}

// Returns to the accessibility element’s original UI.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// # Discussion
//
// Call this method after successfully calling
// [AccessibilityPerformShowAlternateUI] to return to the original UI.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformShowDefaultUI()
func (c NSCell) AccessibilityPerformShowDefaultUI() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformShowDefaultUI"))
	return rv
}

// Displays the menu accessibility element.
//
// # Return Value
//
// true if the action was successfully triggered; otherwise, false. This
// method does not indicate the success or failure of the action, just the
// fact that the action was successfully triggered.
//
// # Discussion
//
// Use this method to display the contextual menu for the element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPerformShowMenu()
func (c NSCell) AccessibilityPerformShowMenu() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("accessibilityPerformShowMenu"))
	return rv
}

// Returns the placeholder value for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPlaceholderValue()
func (c NSCell) AccessibilityPlaceholderValue() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityPlaceholderValue"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the contents that precede the divider accessibility element.
//
// # Return Value
//
// Sets the contents preceding this divider element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityPreviousContents()
func (c NSCell) AccessibilityPreviousContents() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityPreviousContents"))
	return foundation.NSArrayFromID(rv)
}

// Returns the child accessibility element that represents the window’s
// proxy icon.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityProxy()
func (c NSCell) AccessibilityProxy() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityProxy"))
	return objectivec.Object{ID: rv}
}

// Returns the rich text format (RTF) data that describes the specified range
// of characters.
//
// range: The range of characters.
//
// # Return Value
//
// A data object containing an RTF representation of the specified characters.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRTF(for:)
func (c NSCell) AccessibilityRTFForRange(range_ foundation.NSRange) foundation.NSData {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityRTFForRange:"), range_)
	return foundation.NSDataFromID(rv)
}

// Returns the range of characters for the glyph that includes the specified
// character.
//
// index: The specified character.
//
// # Return Value
//
// The range of characters for the glyph.
//
// # Discussion
//
// This value always includes the specified character but may include
// additional characters if that character is part of a multicharacter glyph.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRange(for:)-6kv3
func (c NSCell) AccessibilityRangeForIndex(index int) foundation.Range {
	rv := objc.Send[foundation.NSRange](c.ID, objc.Sel("accessibilityRangeForIndex:"), index)
	return foundation.Range(rv)
}

// Returns the range of characters in the specified line.
//
// line: The line number to be examined.
//
// # Return Value
//
// The range of characters for the specified line number. If the line ends
// with a newline character, including the newline is preferred.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRange(forLine:)
func (c NSCell) AccessibilityRangeForLine(line int) foundation.Range {
	rv := objc.Send[foundation.NSRange](c.ID, objc.Sel("accessibilityRangeForLine:"), line)
	return foundation.Range(rv)
}

// Returns the range of characters for the glyph at the specified point.
//
// point: A point in screen coordinates.
//
// # Return Value
//
// The range of characters that make up the glyph at the given point.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRange(for:)-1iudm
func (c NSCell) AccessibilityRangeForPosition(point corefoundation.CGPoint) foundation.Range {
	rv := objc.Send[foundation.NSRange](c.ID, objc.Sel("accessibilityRangeForPosition:"), point)
	return foundation.Range(rv)
}

// Returns the type of interface element that the accessibility element
// represents.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRole()
func (c NSCell) AccessibilityRole() NSAccessibilityRole {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityRole"))
	return NSAccessibilityRole(foundation.NSStringFromID(rv).String())
}

// Returns a localized, human-intelligible description of the accessibility
// element’s role, such as radio button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRoleDescription()
func (c NSCell) AccessibilityRoleDescription() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityRoleDescription"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the number of rows in the accessibility element’s grid.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRowCount()
func (c NSCell) AccessibilityRowCount() int {
	rv := objc.Send[int](c.ID, objc.Sel("accessibilityRowCount"))
	return rv
}

// Returns the row header accessibility elements for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRowHeaderUIElements()
func (c NSCell) AccessibilityRowHeaderUIElements() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityRowHeaderUIElements"))
	return foundation.NSArrayFromID(rv)
}

// Returns the row index range of the cell.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRowIndexRange()
func (c NSCell) AccessibilityRowIndexRange() foundation.Range {
	rv := objc.Send[foundation.NSRange](c.ID, objc.Sel("accessibilityRowIndexRange"))
	return foundation.Range(rv)
}

// Returns the row accessibility elements for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRows()
func (c NSCell) AccessibilityRows() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityRows"))
	return foundation.NSArrayFromID(rv)
}

// Returns the type of markers for the ruler.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityRulerMarkerType()
func (c NSCell) AccessibilityRulerMarkerType() NSAccessibilityRulerMarkerType {
	rv := objc.Send[NSAccessibilityRulerMarkerType](c.ID, objc.Sel("accessibilityRulerMarkerType"))
	return NSAccessibilityRulerMarkerType(rv)
}

// Converts the provided point in the layout area’s coordinates to a point
// in the screen’s coordinate system.
//
// point: A point in the layout area’s coordinate system.
//
// # Return Value
//
// A point in the screen’s coordinate system.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityScreenPoint(forLayoutPoint:)
func (c NSCell) AccessibilityScreenPointForLayoutPoint(point corefoundation.CGPoint) corefoundation.CGPoint {
	rv := objc.Send[corefoundation.CGPoint](c.ID, objc.Sel("accessibilityScreenPointForLayoutPoint:"), point)
	return corefoundation.CGPoint(rv)
}

// Converts the provided size in the layout area’s coordinates to a size in
// the screen’s coordinate system.
//
// size: A size in the layout area’s coordinate system.
//
// # Return Value
//
// A size in the screen’s coordinate system.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityScreenSize(forLayoutSize:)
func (c NSCell) AccessibilityScreenSizeForLayoutSize(size corefoundation.CGSize) corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](c.ID, objc.Sel("accessibilityScreenSizeForLayoutSize:"), size)
	return corefoundation.CGSize(rv)
}

// Returns the search button for the search field.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySearchButton()
func (c NSCell) AccessibilitySearchButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySearchButton"))
	return objectivec.Object{ID: rv}
}

// Returns the search menu for the search field.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySearchMenu()
func (c NSCell) AccessibilitySearchMenu() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySearchMenu"))
	return objectivec.Object{ID: rv}
}

// Returns the currently selected cells for the table.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySelectedCells()
func (c NSCell) AccessibilitySelectedCells() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySelectedCells"))
	return foundation.NSArrayFromID(rv)
}

// Returns the accessibility element’s currently selected children.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySelectedChildren()
func (c NSCell) AccessibilitySelectedChildren() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySelectedChildren"))
	return foundation.NSArrayFromID(rv)
}

// Returns the currently selected columns for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySelectedColumns()
func (c NSCell) AccessibilitySelectedColumns() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySelectedColumns"))
	return foundation.NSArrayFromID(rv)
}

// Returns the currently selected rows for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySelectedRows()
func (c NSCell) AccessibilitySelectedRows() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySelectedRows"))
	return foundation.NSArrayFromID(rv)
}

// Returns the currently selected text.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySelectedText()
func (c NSCell) AccessibilitySelectedText() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySelectedText"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the range of the currently selected text.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySelectedTextRange()
func (c NSCell) AccessibilitySelectedTextRange() foundation.Range {
	rv := objc.Send[foundation.NSRange](c.ID, objc.Sel("accessibilitySelectedTextRange"))
	return foundation.Range(rv)
}

// Returns an array of ranges for the currently selected text.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySelectedTextRanges()
func (c NSCell) AccessibilitySelectedTextRanges() []foundation.NSValue {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("accessibilitySelectedTextRanges"))
	return objc.ConvertSlice(rv, func(id objc.ID) foundation.NSValue {
		return foundation.NSValueFromID(id)
	})
}

// Returns the list of elements that the accessibility element is a title for.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityServesAsTitleForUIElements()
func (c NSCell) AccessibilityServesAsTitleForUIElements() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityServesAsTitleForUIElements"))
	return foundation.NSArrayFromID(rv)
}

// Returns the range of characters that the accessibility element displays.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySharedCharacterRange()
func (c NSCell) AccessibilitySharedCharacterRange() foundation.Range {
	rv := objc.Send[foundation.NSRange](c.ID, objc.Sel("accessibilitySharedCharacterRange"))
	return foundation.Range(rv)
}

// Returns the array of elements that shares the keyboard focus with the
// accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySharedFocusElements()
func (c NSCell) AccessibilitySharedFocusElements() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySharedFocusElements"))
	return foundation.NSArrayFromID(rv)
}

// Returns the other elements that share text with the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySharedTextUIElements()
func (c NSCell) AccessibilitySharedTextUIElements() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySharedTextUIElements"))
	return foundation.NSArrayFromID(rv)
}

// Returns the menu currently displaying for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityShownMenu()
func (c NSCell) AccessibilityShownMenu() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityShownMenu"))
	return objectivec.Object{ID: rv}
}

// Returns the accessibility element’s sort direction.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySortDirection()
func (c NSCell) AccessibilitySortDirection() NSAccessibilitySortDirection {
	rv := objc.Send[NSAccessibilitySortDirection](c.ID, objc.Sel("accessibilitySortDirection"))
	return NSAccessibilitySortDirection(rv)
}

// Returns an array that contains the views and splitter bar from the split
// view.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySplitters()
func (c NSCell) AccessibilitySplitters() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySplitters"))
	return foundation.NSArrayFromID(rv)
}

// Returns the substring for the specified range.
//
// range: A range of characters contained by the element.
//
// # Return Value
//
// The substring specified by the given range.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityString(for:)
func (c NSCell) AccessibilityStringForRange(range_ foundation.NSRange) string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityStringForRange:"), range_)
	return foundation.NSStringFromID(rv).String()
}

// Returns a range of characters that all have the same style as the specified
// character.
//
// index: The index of the specified character.
//
// # Return Value
//
// A range of characters with the same style as the specified character.
//
// # Discussion
//
// This method returns a range of characters that meet two conditions: The
// range must include the specified character, and all the other characters in
// the range must match the specified character’s style. If none of the
// adjacent characters match the specified character’s style, the method
// returns only the specified character.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityStyleRange(for:)
func (c NSCell) AccessibilityStyleRangeForIndex(index int) foundation.Range {
	rv := objc.Send[foundation.NSRange](c.ID, objc.Sel("accessibilityStyleRangeForIndex:"), index)
	return foundation.Range(rv)
}

// Returns the specialized interface element type that the accessibility
// element represents.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilitySubrole()
func (c NSCell) AccessibilitySubrole() NSAccessibilitySubrole {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilitySubrole"))
	return NSAccessibilitySubrole(foundation.NSStringFromID(rv).String())
}

// Returns the tab accessibility elements for the tab view.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityTabs()
func (c NSCell) AccessibilityTabs() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityTabs"))
	return foundation.NSArrayFromID(rv)
}

// Returns the title of the accessibility element—for example, a button’s
// visible text.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityTitle()
func (c NSCell) AccessibilityTitle() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityTitle"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the static text element that represents the accessibility
// element’s title.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityTitleUIElement()
func (c NSCell) AccessibilityTitleUIElement() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityTitleUIElement"))
	return objectivec.Object{ID: rv}
}

// Returns the child accessibility element that represents the window’s
// toolbar button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityToolbarButton()
func (c NSCell) AccessibilityToolbarButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityToolbarButton"))
	return objectivec.Object{ID: rv}
}

// Returns the top-level element that contains the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityTopLevelUIElement()
func (c NSCell) AccessibilityTopLevelUIElement() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityTopLevelUIElement"))
	return objectivec.Object{ID: rv}
}

// Returns the URL for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityURL()
func (c NSCell) AccessibilityURL() foundation.NSURL {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityURL"))
	return foundation.NSURLFromID(rv)
}

// Returns the human-readable description of the ruler’s units.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityUnitDescription()
func (c NSCell) AccessibilityUnitDescription() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityUnitDescription"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the units for the ruler.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityUnits()
func (c NSCell) AccessibilityUnits() NSAccessibilityUnits {
	rv := objc.Send[NSAccessibilityUnits](c.ID, objc.Sel("accessibilityUnits"))
	return NSAccessibilityUnits(rv)
}

// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityUserInputLabels()
func (c NSCell) AccessibilityUserInputLabels() []string {
	rv := objc.Send[[]objc.ID](c.ID, objc.Sel("accessibilityUserInputLabels"))
	return objc.ConvertSliceToStrings(rv)
}

// Returns the accessibility element’s value.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityValue()
func (c NSCell) AccessibilityValue() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityValue"))
	return objectivec.Object{ID: rv}
}

// Returns the human-readable description of the accessibility element’s
// value.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityValueDescription()
func (c NSCell) AccessibilityValueDescription() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityValueDescription"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the vertical scroll bar for the scroll view.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityVerticalScrollBar()
func (c NSCell) AccessibilityVerticalScrollBar() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityVerticalScrollBar"))
	return objectivec.Object{ID: rv}
}

// Returns the description of the layout area’s vertical units.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityVerticalUnitDescription()
func (c NSCell) AccessibilityVerticalUnitDescription() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityVerticalUnitDescription"))
	return foundation.NSStringFromID(rv).String()
}

// Returns the units that the layout area uses for vertical values.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityVerticalUnits()
func (c NSCell) AccessibilityVerticalUnits() NSAccessibilityUnits {
	rv := objc.Send[NSAccessibilityUnits](c.ID, objc.Sel("accessibilityVerticalUnits"))
	return NSAccessibilityUnits(rv)
}

// Returns the visible cells for the table.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityVisibleCells()
func (c NSCell) AccessibilityVisibleCells() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityVisibleCells"))
	return foundation.NSArrayFromID(rv)
}

// Returns the range of visible characters in the document.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityVisibleCharacterRange()
func (c NSCell) AccessibilityVisibleCharacterRange() foundation.Range {
	rv := objc.Send[foundation.NSRange](c.ID, objc.Sel("accessibilityVisibleCharacterRange"))
	return foundation.Range(rv)
}

// Returns the accessibility element’s visible child accessibility elements.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityVisibleChildren()
func (c NSCell) AccessibilityVisibleChildren() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityVisibleChildren"))
	return foundation.NSArrayFromID(rv)
}

// Returns the visible columns for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityVisibleColumns()
func (c NSCell) AccessibilityVisibleColumns() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityVisibleColumns"))
	return foundation.NSArrayFromID(rv)
}

// Returns the visible rows for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityVisibleRows()
func (c NSCell) AccessibilityVisibleRows() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityVisibleRows"))
	return foundation.NSArrayFromID(rv)
}

// Returns the warning value for the level indicator.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityWarningValue()
func (c NSCell) AccessibilityWarningValue() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityWarningValue"))
	return objectivec.Object{ID: rv}
}

// Returns the window that contains the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityWindow()
func (c NSCell) AccessibilityWindow() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityWindow"))
	return objectivec.Object{ID: rv}
}

// Returns an array that contains all the app’s windows.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityWindows()
func (c NSCell) AccessibilityWindows() foundation.INSArray {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityWindows"))
	return foundation.NSArrayFromID(rv)
}

// Returns the child accessibility element that represents the window’s zoom
// button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/accessibilityZoomButton()
func (c NSCell) AccessibilityZoomButton() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("accessibilityZoomButton"))
	return objectivec.Object{ID: rv}
}

// A string that identifies the user interface item.
//
// See: https://developer.apple.com/documentation/AppKit/NSUserInterfaceItemIdentification/identifier
func (c NSCell) Identifier() NSUserInterfaceItemIdentifier {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("identifier"))
	return NSUserInterfaceItemIdentifier(foundation.NSStringFromID(rv).String())
}

// Returns the Boolean value that determines whether the accessibility
// element’s alternative UI is currently visible.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityAlternateUIVisible()
func (c NSCell) IsAccessibilityAlternateUIVisible() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityAlternateUIVisible"))
	return rv
}

// Returns a Boolean value that determines whether the row is disclosing other
// rows.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityDisclosed()
func (c NSCell) IsAccessibilityDisclosed() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityDisclosed"))
	return rv
}

// Returns a Boolean value that indicates whether the accessibility element is
// in an edited state.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityEdited()
func (c NSCell) IsAccessibilityEdited() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityEdited"))
	return rv
}

// Returns a Boolean value that determines whether the accessibility element
// participates in the accessibility hierarchy.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityElement()
func (c NSCell) IsAccessibilityElement() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityElement"))
	return rv
}

// Returns a Boolean value that determines whether the accessibility element
// responds to user events.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityEnabled()
func (c NSCell) IsAccessibilityEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityEnabled"))
	return rv
}

// Returns a Boolean value that determines whether the accessibility element
// is in an expanded state.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityExpanded()
func (c NSCell) IsAccessibilityExpanded() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityExpanded"))
	return rv
}

// Returns a Boolean value that indicates whether the accessibility element
// has the keyboard focus.
//
// # Return Value
//
// true if this element has the keyboard focus; otherwise, false.
//
// # Discussion
//
// This method is the getter for the [NSAccessibilityProtocol] protocol’s
// [NSWindow.AccessibilityFocused] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityElementProtocol/isAccessibilityFocused()
func (c NSCell) IsAccessibilityFocused() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityFocused"))
	return rv
}

// Returns a Boolean value that determines whether the app is the frontmost
// app.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityFrontmost()
func (c NSCell) IsAccessibilityFrontmost() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityFrontmost"))
	return rv
}

// Returns a Boolean value that determines whether the app is in a hidden
// state.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityHidden()
func (c NSCell) IsAccessibilityHidden() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityHidden"))
	return rv
}

// Returns a Boolean value that determines whether the window is the app’s
// main window.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityMain()
func (c NSCell) IsAccessibilityMain() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityMain"))
	return rv
}

// Returns the Boolean value that determines whether the window is in a
// minimized state.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityMinimized()
func (c NSCell) IsAccessibilityMinimized() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityMinimized"))
	return rv
}

// Returns a Boolean value that determines whether the window is modal.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityModal()
func (c NSCell) IsAccessibilityModal() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityModal"))
	return rv
}

// Returns a Boolean value that determines whether the accessibility
// element’s grid is in row major order or in column major order.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityOrderedByRow()
func (c NSCell) IsAccessibilityOrderedByRow() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityOrderedByRow"))
	return rv
}

// Returns a Boolean value that determines whether the accessibility element
// contains protected content.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityProtectedContent()
func (c NSCell) IsAccessibilityProtectedContent() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityProtectedContent"))
	return rv
}

// Returns a Boolean value that determines whether the accessibility element
// must have content for successful submission of a form.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilityRequired()
func (c NSCell) IsAccessibilityRequired() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilityRequired"))
	return rv
}

// Returns a Boolean value that determines whether the accessibility element
// is currently in a selected state.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilitySelected()
func (c NSCell) IsAccessibilitySelected() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilitySelected"))
	return rv
}

// Returns a Boolean value that indicates whether assistive apps can invoke
// the specified selector on the accessibility element.
//
// selector: The selector to check.
//
// # Return Value
//
// true, if accessibility clients can call the selector; otherwise, false.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/isAccessibilitySelectorAllowed(_:)
func (c NSCell) IsAccessibilitySelectorAllowed(selector objc.SEL) bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isAccessibilitySelectorAllowed:"), selector)
	return rv
}

// Sets the activation point for the user interface element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityActivationPoint(_:)
func (c NSCell) SetAccessibilityActivationPoint(accessibilityActivationPoint corefoundation.CGPoint) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityActivationPoint:"), accessibilityActivationPoint)
}

// Sets the allowed values for the slider accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityAllowedValues(_:)
func (c NSCell) SetAccessibilityAllowedValues(accessibilityAllowedValues []foundation.NSNumber) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityAllowedValues:"), objectivec.IObjectSliceToNSArray(accessibilityAllowedValues))
}

// Sets the Boolean value that determines whether the accessibility
// element’s alternative UI is currently visible.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityAlternateUIVisible(_:)
func (c NSCell) SetAccessibilityAlternateUIVisible(accessibilityAlternateUIVisible bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityAlternateUIVisible:"), accessibilityAlternateUIVisible)
}

// Sets the child accessibility element with the current focus.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityApplicationFocusedUIElement(_:)
func (c NSCell) SetAccessibilityApplicationFocusedUIElement(accessibilityApplicationFocusedUIElement objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityApplicationFocusedUIElement:"), accessibilityApplicationFocusedUIElement)
}

// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityAttributedUserInputLabels(_:)
func (c NSCell) SetAccessibilityAttributedUserInputLabels(accessibilityAttributedUserInputLabels []foundation.NSAttributedString) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityAttributedUserInputLabels:"), objectivec.IObjectSliceToNSArray(accessibilityAttributedUserInputLabels))
}

// Sets the child accessibility element that represents the window’s cancel
// button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityCancelButton(_:)
func (c NSCell) SetAccessibilityCancelButton(accessibilityCancelButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityCancelButton:"), accessibilityCancelButton)
}

// Sets the child accessibility elements in the accessibility hierarchy.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityChildren(_:)
func (c NSCell) SetAccessibilityChildren(accessibilityChildren foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityChildren:"), accessibilityChildren)
}

// Sets the array of child accessibility elements in order for linear
// navigation.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityChildrenInNavigationOrder(_:)
func (c NSCell) SetAccessibilityChildrenInNavigationOrder(accessibilityChildrenInNavigationOrder []objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityChildrenInNavigationOrder:"), objectivec.IObjectSliceToNSArray(accessibilityChildrenInNavigationOrder))
}

// Sets the clear button for the search field.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityClearButton(_:)
func (c NSCell) SetAccessibilityClearButton(accessibilityClearButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityClearButton:"), accessibilityClearButton)
}

// Sets the child accessibility element that represents the window’s close
// button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityCloseButton(_:)
func (c NSCell) SetAccessibilityCloseButton(accessibilityCloseButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityCloseButton:"), accessibilityCloseButton)
}

// Sets the number of columns in the accessibility element’s grid.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityColumnCount(_:)
func (c NSCell) SetAccessibilityColumnCount(accessibilityColumnCount int) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityColumnCount:"), accessibilityColumnCount)
}

// Sets the column header accessibility elements for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityColumnHeaderUIElements(_:)
func (c NSCell) SetAccessibilityColumnHeaderUIElements(accessibilityColumnHeaderUIElements foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityColumnHeaderUIElements:"), accessibilityColumnHeaderUIElements)
}

// Sets the column index range of the cell.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityColumnIndexRange(_:)
func (c NSCell) SetAccessibilityColumnIndexRange(accessibilityColumnIndexRange foundation.NSRange) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityColumnIndexRange:"), accessibilityColumnIndexRange)
}

// Sets the column titles for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityColumnTitles(_:)
func (c NSCell) SetAccessibilityColumnTitles(accessibilityColumnTitles foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityColumnTitles:"), accessibilityColumnTitles)
}

// Sets the column accessibility elements for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityColumns(_:)
func (c NSCell) SetAccessibilityColumns(accessibilityColumns foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityColumns:"), accessibilityColumns)
}

// Sets the contents of the current accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityContents(_:)
func (c NSCell) SetAccessibilityContents(accessibilityContents foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityContents:"), accessibilityContents)
}

// Sets the critical value for the level indicator.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityCriticalValue(_:)
func (c NSCell) SetAccessibilityCriticalValue(accessibilityCriticalValue objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityCriticalValue:"), accessibilityCriticalValue)
}

// Sets the custom actions of the current accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityCustomActions(_:)
func (c NSCell) SetAccessibilityCustomActions(accessibilityCustomActions []NSAccessibilityCustomAction) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityCustomActions:"), objectivec.IObjectSliceToNSArray(accessibilityCustomActions))
}

// Sets the custom rotors of the current accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityCustomRotors(_:)
func (c NSCell) SetAccessibilityCustomRotors(accessibilityCustomRotors []NSAccessibilityCustomRotor) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityCustomRotors:"), objectivec.IObjectSliceToNSArray(accessibilityCustomRotors))
}

// Sets the decrement button for the stepper accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityDecrementButton(_:)
func (c NSCell) SetAccessibilityDecrementButton(accessibilityDecrementButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityDecrementButton:"), accessibilityDecrementButton)
}

// Sets the child accessibility element that represents the window’s default
// button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityDefaultButton(_:)
func (c NSCell) SetAccessibilityDefaultButton(accessibilityDefaultButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityDefaultButton:"), accessibilityDefaultButton)
}

// Sets a Boolean value that determines whether the row is disclosing other
// rows.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityDisclosed(_:)
func (c NSCell) SetAccessibilityDisclosed(accessibilityDisclosed bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityDisclosed:"), accessibilityDisclosed)
}

// Sets the row disclosing the current row.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityDisclosedByRow(_:)
func (c NSCell) SetAccessibilityDisclosedByRow(accessibilityDisclosedByRow objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityDisclosedByRow:"), accessibilityDisclosedByRow)
}

// Sets the rows that the current row discloses.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityDisclosedRows(_:)
func (c NSCell) SetAccessibilityDisclosedRows(accessibilityDisclosedRows objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityDisclosedRows:"), accessibilityDisclosedRows)
}

// Sets the indention level for the row.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityDisclosureLevel(_:)
func (c NSCell) SetAccessibilityDisclosureLevel(accessibilityDisclosureLevel int) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityDisclosureLevel:"), accessibilityDisclosureLevel)
}

// Sets the URL for the file that the accessibility element represents.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityDocument(_:)
func (c NSCell) SetAccessibilityDocument(accessibilityDocument string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityDocument:"), objc.String(accessibilityDocument))
}

// Sets a Boolean value that indicates whether the accessibility element is in
// an edited state.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityEdited(_:)
func (c NSCell) SetAccessibilityEdited(accessibilityEdited bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityEdited:"), accessibilityEdited)
}

// Sets a Boolean value that determines whether the accessibility element
// participates in the accessibility hierarchy.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityElement(_:)
func (c NSCell) SetAccessibilityElement(accessibilityElement bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityElement:"), accessibilityElement)
}

// Sets a Boolean value that determines whether the accessibility element
// responds to user events.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityEnabled(_:)
func (c NSCell) SetAccessibilityEnabled(accessibilityEnabled bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityEnabled:"), accessibilityEnabled)
}

// Sets a Boolean value that determines whether accessibility element is in an
// expanded state.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityExpanded(_:)
func (c NSCell) SetAccessibilityExpanded(accessibilityExpanded bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityExpanded:"), accessibilityExpanded)
}

// Sets the icon for the app’s menu bar extra.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityExtrasMenuBar(_:)
func (c NSCell) SetAccessibilityExtrasMenuBar(accessibilityExtrasMenuBar objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityExtrasMenuBar:"), accessibilityExtrasMenuBar)
}

// Sets the filename for the file that the accessibility element represents.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityFilename(_:)
func (c NSCell) SetAccessibilityFilename(accessibilityFilename string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityFilename:"), objc.String(accessibilityFilename))
}

// Sets a Boolean value that determines whether the accessibility element has
// the keyboard focus.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityFocused(_:)
func (c NSCell) SetAccessibilityFocused(accessibilityFocused bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityFocused:"), accessibilityFocused)
}

// Sets the child window with the current focus.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityFocusedWindow(_:)
func (c NSCell) SetAccessibilityFocusedWindow(accessibilityFocusedWindow objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityFocusedWindow:"), accessibilityFocusedWindow)
}

// Sets the accessibility element’s frame in screen coordinates.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityFrame(_:)
func (c NSCell) SetAccessibilityFrame(accessibilityFrame corefoundation.CGRect) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityFrame:"), accessibilityFrame)
}

// Sets a Boolean value that determines whether the app is the frontmost app.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityFrontmost(_:)
func (c NSCell) SetAccessibilityFrontmost(accessibilityFrontmost bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityFrontmost:"), accessibilityFrontmost)
}

// Sets the child accessibility element that represents the window’s
// full-screen button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityFullScreenButton(_:)
func (c NSCell) SetAccessibilityFullScreenButton(accessibilityFullScreenButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityFullScreenButton:"), accessibilityFullScreenButton)
}

// Sets the child accessibility element that represents the window’s grow
// area.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityGrowArea(_:)
func (c NSCell) SetAccessibilityGrowArea(accessibilityGrowArea objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityGrowArea:"), accessibilityGrowArea)
}

// Sets the drag handle accessibility elements for the layout item element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityHandles(_:)
func (c NSCell) SetAccessibilityHandles(accessibilityHandles foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityHandles:"), accessibilityHandles)
}

// Sets the header for the table view.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityHeader(_:)
func (c NSCell) SetAccessibilityHeader(accessibilityHeader objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityHeader:"), accessibilityHeader)
}

// Sets the help text for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityHelp(_:)
func (c NSCell) SetAccessibilityHelp(accessibilityHelp string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityHelp:"), objc.String(accessibilityHelp))
}

// Sets a Boolean value that determines whether the app is in a hidden state.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityHidden(_:)
func (c NSCell) SetAccessibilityHidden(accessibilityHidden bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityHidden:"), accessibilityHidden)
}

// Sets the horizontal scroll bar for the scroll view.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityHorizontalScrollBar(_:)
func (c NSCell) SetAccessibilityHorizontalScrollBar(accessibilityHorizontalScrollBar objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityHorizontalScrollBar:"), accessibilityHorizontalScrollBar)
}

// Sets the description of the layout area’s horizontal units.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityHorizontalUnitDescription(_:)
func (c NSCell) SetAccessibilityHorizontalUnitDescription(accessibilityHorizontalUnitDescription string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityHorizontalUnitDescription:"), objc.String(accessibilityHorizontalUnitDescription))
}

// Sets the units that the layout area uses for horizontal values.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityHorizontalUnits(_:)
func (c NSCell) SetAccessibilityHorizontalUnits(accessibilityHorizontalUnits NSAccessibilityUnits) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityHorizontalUnits:"), accessibilityHorizontalUnits)
}

// Sets the accessibility element’s identity.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityIdentifier(_:)
func (c NSCell) SetAccessibilityIdentifier(accessibilityIdentifier string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityIdentifier:"), objc.String(accessibilityIdentifier))
}

// Sets the increment button for the stepper accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityIncrementButton(_:)
func (c NSCell) SetAccessibilityIncrementButton(accessibilityIncrementButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityIncrementButton:"), accessibilityIncrementButton)
}

// Sets the index of the row or column that the accessibility element
// represents.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityIndex(_:)
func (c NSCell) SetAccessibilityIndex(accessibilityIndex int) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityIndex:"), accessibilityIndex)
}

// Sets the line number that contains the insertion point.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityInsertionPointLineNumber(_:)
func (c NSCell) SetAccessibilityInsertionPointLineNumber(accessibilityInsertionPointLineNumber int) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityInsertionPointLineNumber:"), accessibilityInsertionPointLineNumber)
}

// Sets a short description of the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityLabel(_:)
func (c NSCell) SetAccessibilityLabel(accessibilityLabel string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityLabel:"), objc.String(accessibilityLabel))
}

// Sets the child label elements for the slider accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityLabelUIElements(_:)
func (c NSCell) SetAccessibilityLabelUIElements(accessibilityLabelUIElements foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityLabelUIElements:"), accessibilityLabelUIElements)
}

// Sets the value of the label accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityLabelValue(_:)
func (c NSCell) SetAccessibilityLabelValue(accessibilityLabelValue float32) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityLabelValue:"), accessibilityLabelValue)
}

// Sets the elements that have links with the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityLinkedUIElements(_:)
func (c NSCell) SetAccessibilityLinkedUIElements(accessibilityLinkedUIElements foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityLinkedUIElements:"), accessibilityLinkedUIElements)
}

// Sets a Boolean value that determines whether the window is the app’s main
// window.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMain(_:)
func (c NSCell) SetAccessibilityMain(accessibilityMain bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMain:"), accessibilityMain)
}

// Sets the app’s main window.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMainWindow(_:)
func (c NSCell) SetAccessibilityMainWindow(accessibilityMainWindow objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMainWindow:"), accessibilityMainWindow)
}

// Sets the user interface element that functions as a marker group for the
// ruler accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMarkerGroupUIElement(_:)
func (c NSCell) SetAccessibilityMarkerGroupUIElement(accessibilityMarkerGroupUIElement objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMarkerGroupUIElement:"), accessibilityMarkerGroupUIElement)
}

// Sets the human-readable description of the marker type.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMarkerTypeDescription(_:)
func (c NSCell) SetAccessibilityMarkerTypeDescription(accessibilityMarkerTypeDescription string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMarkerTypeDescription:"), objc.String(accessibilityMarkerTypeDescription))
}

// Sets the array of marker accessibility elements for the ruler.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMarkerUIElements(_:)
func (c NSCell) SetAccessibilityMarkerUIElements(accessibilityMarkerUIElements foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMarkerUIElements:"), accessibilityMarkerUIElements)
}

// Sets the marker values for the ruler.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMarkerValues(_:)
func (c NSCell) SetAccessibilityMarkerValues(accessibilityMarkerValues objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMarkerValues:"), accessibilityMarkerValues)
}

// Sets the maximum value for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMaxValue(_:)
func (c NSCell) SetAccessibilityMaxValue(accessibilityMaxValue objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMaxValue:"), accessibilityMaxValue)
}

// Sets the app’s menu bar.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMenuBar(_:)
func (c NSCell) SetAccessibilityMenuBar(accessibilityMenuBar objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMenuBar:"), accessibilityMenuBar)
}

// Sets the minimum value for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMinValue(_:)
func (c NSCell) SetAccessibilityMinValue(accessibilityMinValue objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMinValue:"), accessibilityMinValue)
}

// Sets the child accessibility element that represents the window’s
// minimize button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMinimizeButton(_:)
func (c NSCell) SetAccessibilityMinimizeButton(accessibilityMinimizeButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMinimizeButton:"), accessibilityMinimizeButton)
}

// Sets the Boolean value that determines whether the window is in a minimized
// state.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityMinimized(_:)
func (c NSCell) SetAccessibilityMinimized(accessibilityMinimized bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityMinimized:"), accessibilityMinimized)
}

// Sets a Boolean value that determines whether the window is modal.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityModal(_:)
func (c NSCell) SetAccessibilityModal(accessibilityModal bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityModal:"), accessibilityModal)
}

// Sets the contents that follow the divider accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityNextContents(_:)
func (c NSCell) SetAccessibilityNextContents(accessibilityNextContents foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityNextContents:"), accessibilityNextContents)
}

// Sets the number of characters in the text.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityNumberOfCharacters(_:)
func (c NSCell) SetAccessibilityNumberOfCharacters(accessibilityNumberOfCharacters int) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityNumberOfCharacters:"), accessibilityNumberOfCharacters)
}

// Sets a Boolean value that determines whether the element’s grid is in row
// major order or in column major order.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityOrderedByRow(_:)
func (c NSCell) SetAccessibilityOrderedByRow(accessibilityOrderedByRow bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityOrderedByRow:"), accessibilityOrderedByRow)
}

// Sets the orientation of the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityOrientation(_:)
func (c NSCell) SetAccessibilityOrientation(accessibilityOrientation NSAccessibilityOrientation) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityOrientation:"), accessibilityOrientation)
}

// Sets the overflow button for the toolbar.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityOverflowButton(_:)
func (c NSCell) SetAccessibilityOverflowButton(accessibilityOverflowButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityOverflowButton:"), accessibilityOverflowButton)
}

// Sets the accessibility element’s parent in the accessibility hierarchy.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityParent(_:)
func (c NSCell) SetAccessibilityParent(accessibilityParent objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityParent:"), accessibilityParent)
}

// Sets the placeholder value for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityPlaceholderValue(_:)
func (c NSCell) SetAccessibilityPlaceholderValue(accessibilityPlaceholderValue string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityPlaceholderValue:"), objc.String(accessibilityPlaceholderValue))
}

// Sets the contents that precede the divider accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityPreviousContents(_:)
func (c NSCell) SetAccessibilityPreviousContents(accessibilityPreviousContents foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityPreviousContents:"), accessibilityPreviousContents)
}

// Sets a Boolean value that determines whether the accessibility element
// contains protected content.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityProtectedContent(_:)
func (c NSCell) SetAccessibilityProtectedContent(accessibilityProtectedContent bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityProtectedContent:"), accessibilityProtectedContent)
}

// Sets the child accessibility element that represents the window’s proxy
// icon.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityProxy(_:)
func (c NSCell) SetAccessibilityProxy(accessibilityProxy objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityProxy:"), accessibilityProxy)
}

// Sets a Boolean value that determines whether the accessibility element must
// have content for successful submission of a form.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityRequired(_:)
func (c NSCell) SetAccessibilityRequired(accessibilityRequired bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityRequired:"), accessibilityRequired)
}

// Sets the type of interface element that the accessibility element
// represents.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityRole(_:)
func (c NSCell) SetAccessibilityRole(accessibilityRole NSAccessibilityRole) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityRole:"), objc.String(string(accessibilityRole)))
}

// Sets the localized, human-intelligible description of the accessibility
// element’s role, such as radio button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityRoleDescription(_:)
func (c NSCell) SetAccessibilityRoleDescription(accessibilityRoleDescription string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityRoleDescription:"), objc.String(accessibilityRoleDescription))
}

// Sets the number of rows in the accessibility element’s grid.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityRowCount(_:)
func (c NSCell) SetAccessibilityRowCount(accessibilityRowCount int) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityRowCount:"), accessibilityRowCount)
}

// Sets the row header accessibility elements for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityRowHeaderUIElements(_:)
func (c NSCell) SetAccessibilityRowHeaderUIElements(accessibilityRowHeaderUIElements foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityRowHeaderUIElements:"), accessibilityRowHeaderUIElements)
}

// Sets the row index range of the cell.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityRowIndexRange(_:)
func (c NSCell) SetAccessibilityRowIndexRange(accessibilityRowIndexRange foundation.NSRange) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityRowIndexRange:"), accessibilityRowIndexRange)
}

// Sets the row accessibility elements for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityRows(_:)
func (c NSCell) SetAccessibilityRows(accessibilityRows foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityRows:"), accessibilityRows)
}

// Sets the type of markers for the ruler.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityRulerMarkerType(_:)
func (c NSCell) SetAccessibilityRulerMarkerType(accessibilityRulerMarkerType NSAccessibilityRulerMarkerType) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityRulerMarkerType:"), accessibilityRulerMarkerType)
}

// Sets the search button for the search field.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySearchButton(_:)
func (c NSCell) SetAccessibilitySearchButton(accessibilitySearchButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySearchButton:"), accessibilitySearchButton)
}

// Sets the search menu for the search field.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySearchMenu(_:)
func (c NSCell) SetAccessibilitySearchMenu(accessibilitySearchMenu objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySearchMenu:"), accessibilitySearchMenu)
}

// Sets a Boolean value that determines whether the accessibility element is
// currently in a selected state.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySelected(_:)
func (c NSCell) SetAccessibilitySelected(accessibilitySelected bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySelected:"), accessibilitySelected)
}

// Sets the currently selected cells for the table.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySelectedCells(_:)
func (c NSCell) SetAccessibilitySelectedCells(accessibilitySelectedCells foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySelectedCells:"), accessibilitySelectedCells)
}

// Sets the accessibility element’s currently selected children.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySelectedChildren(_:)
func (c NSCell) SetAccessibilitySelectedChildren(accessibilitySelectedChildren foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySelectedChildren:"), accessibilitySelectedChildren)
}

// Sets the currently selected columns for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySelectedColumns(_:)
func (c NSCell) SetAccessibilitySelectedColumns(accessibilitySelectedColumns foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySelectedColumns:"), accessibilitySelectedColumns)
}

// Sets the currently selected rows for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySelectedRows(_:)
func (c NSCell) SetAccessibilitySelectedRows(accessibilitySelectedRows foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySelectedRows:"), accessibilitySelectedRows)
}

// Sets the currently selected text.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySelectedText(_:)
func (c NSCell) SetAccessibilitySelectedText(accessibilitySelectedText string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySelectedText:"), objc.String(accessibilitySelectedText))
}

// Sets the range of the currently selected text.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySelectedTextRange(_:)
func (c NSCell) SetAccessibilitySelectedTextRange(accessibilitySelectedTextRange foundation.NSRange) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySelectedTextRange:"), accessibilitySelectedTextRange)
}

// Sets an array of ranges for the currently selected text.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySelectedTextRanges(_:)
func (c NSCell) SetAccessibilitySelectedTextRanges(accessibilitySelectedTextRanges []foundation.NSValue) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySelectedTextRanges:"), objectivec.IObjectSliceToNSArray(accessibilitySelectedTextRanges))
}

// Sets the list of elements that the accessibility element is a title for.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityServesAsTitleForUIElements(_:)
func (c NSCell) SetAccessibilityServesAsTitleForUIElements(accessibilityServesAsTitleForUIElements foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityServesAsTitleForUIElements:"), accessibilityServesAsTitleForUIElements)
}

// Sets the range of characters that the accessibility element displays.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySharedCharacterRange(_:)
func (c NSCell) SetAccessibilitySharedCharacterRange(accessibilitySharedCharacterRange foundation.NSRange) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySharedCharacterRange:"), accessibilitySharedCharacterRange)
}

// Sets the array of elements that shares the keyboard focus with the
// accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySharedFocusElements(_:)
func (c NSCell) SetAccessibilitySharedFocusElements(accessibilitySharedFocusElements foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySharedFocusElements:"), accessibilitySharedFocusElements)
}

// Sets the other elements that share text with the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySharedTextUIElements(_:)
func (c NSCell) SetAccessibilitySharedTextUIElements(accessibilitySharedTextUIElements foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySharedTextUIElements:"), accessibilitySharedTextUIElements)
}

// Sets the menu currently displaying for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityShownMenu(_:)
func (c NSCell) SetAccessibilityShownMenu(accessibilityShownMenu objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityShownMenu:"), accessibilityShownMenu)
}

// Sets the accessibility element’s sort direction.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySortDirection(_:)
func (c NSCell) SetAccessibilitySortDirection(accessibilitySortDirection NSAccessibilitySortDirection) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySortDirection:"), accessibilitySortDirection)
}

// Sets the array that contains the views and splitter bar from the split
// view.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySplitters(_:)
func (c NSCell) SetAccessibilitySplitters(accessibilitySplitters foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySplitters:"), accessibilitySplitters)
}

// Sets the specialized interface element type that the accessibility element
// represents.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilitySubrole(_:)
func (c NSCell) SetAccessibilitySubrole(accessibilitySubrole NSAccessibilitySubrole) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilitySubrole:"), objc.String(string(accessibilitySubrole)))
}

// Sets the tab accessibility elements for the tab view.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityTabs(_:)
func (c NSCell) SetAccessibilityTabs(accessibilityTabs foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityTabs:"), accessibilityTabs)
}

// Sets the title of the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityTitle(_:)
func (c NSCell) SetAccessibilityTitle(accessibilityTitle string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityTitle:"), objc.String(accessibilityTitle))
}

// Sets the static text element that represents the accessibility element’s
// title.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityTitleUIElement(_:)
func (c NSCell) SetAccessibilityTitleUIElement(accessibilityTitleUIElement objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityTitleUIElement:"), accessibilityTitleUIElement)
}

// Sets the child accessibility element that represents the window’s toolbar
// button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityToolbarButton(_:)
func (c NSCell) SetAccessibilityToolbarButton(accessibilityToolbarButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityToolbarButton:"), accessibilityToolbarButton)
}

// Sets the top-level element that contains the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityTopLevelUIElement(_:)
func (c NSCell) SetAccessibilityTopLevelUIElement(accessibilityTopLevelUIElement objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityTopLevelUIElement:"), accessibilityTopLevelUIElement)
}

// Sets the URL for the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityURL(_:)
func (c NSCell) SetAccessibilityURL(accessibilityURL foundation.NSURL) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityURL:"), accessibilityURL)
}

// Sets the human-readable description of the ruler’s units.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityUnitDescription(_:)
func (c NSCell) SetAccessibilityUnitDescription(accessibilityUnitDescription string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityUnitDescription:"), objc.String(accessibilityUnitDescription))
}

// Sets the units used for the ruler.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityUnits(_:)
func (c NSCell) SetAccessibilityUnits(accessibilityUnits NSAccessibilityUnits) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityUnits:"), accessibilityUnits)
}

// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityUserInputLabels(_:)
func (c NSCell) SetAccessibilityUserInputLabels(accessibilityUserInputLabels []string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityUserInputLabels:"), objectivec.StringSliceToNSArray(accessibilityUserInputLabels))
}

// Sets the accessibility element’s value.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityValue(_:)
func (c NSCell) SetAccessibilityValue(accessibilityValue objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityValue:"), accessibilityValue)
}

// Sets the human-readable description of the accessibility element’s value.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityValueDescription(_:)
func (c NSCell) SetAccessibilityValueDescription(accessibilityValueDescription string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityValueDescription:"), objc.String(accessibilityValueDescription))
}

// Sets the vertical scroll bar for the scroll view.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityVerticalScrollBar(_:)
func (c NSCell) SetAccessibilityVerticalScrollBar(accessibilityVerticalScrollBar objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityVerticalScrollBar:"), accessibilityVerticalScrollBar)
}

// Sets the description of the layout area’s vertical units.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityVerticalUnitDescription(_:)
func (c NSCell) SetAccessibilityVerticalUnitDescription(accessibilityVerticalUnitDescription string) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityVerticalUnitDescription:"), objc.String(accessibilityVerticalUnitDescription))
}

// Sets the units that the layout area uses for vertical values.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityVerticalUnits(_:)
func (c NSCell) SetAccessibilityVerticalUnits(accessibilityVerticalUnits NSAccessibilityUnits) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityVerticalUnits:"), accessibilityVerticalUnits)
}

// Sets the visible cells for the table.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityVisibleCells(_:)
func (c NSCell) SetAccessibilityVisibleCells(accessibilityVisibleCells foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityVisibleCells:"), accessibilityVisibleCells)
}

// Sets the range of visible characters in the document.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityVisibleCharacterRange(_:)
func (c NSCell) SetAccessibilityVisibleCharacterRange(accessibilityVisibleCharacterRange foundation.NSRange) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityVisibleCharacterRange:"), accessibilityVisibleCharacterRange)
}

// Sets the accessibility element’s visible child accessibility elements.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityVisibleChildren(_:)
func (c NSCell) SetAccessibilityVisibleChildren(accessibilityVisibleChildren foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityVisibleChildren:"), accessibilityVisibleChildren)
}

// Sets the visible columns for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityVisibleColumns(_:)
func (c NSCell) SetAccessibilityVisibleColumns(accessibilityVisibleColumns foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityVisibleColumns:"), accessibilityVisibleColumns)
}

// Sets the visible rows for the table or outline.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityVisibleRows(_:)
func (c NSCell) SetAccessibilityVisibleRows(accessibilityVisibleRows foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityVisibleRows:"), accessibilityVisibleRows)
}

// Sets the warning value for the level indicator.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityWarningValue(_:)
func (c NSCell) SetAccessibilityWarningValue(accessibilityWarningValue objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityWarningValue:"), accessibilityWarningValue)
}

// Sets the window that contains the accessibility element.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityWindow(_:)
func (c NSCell) SetAccessibilityWindow(accessibilityWindow objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityWindow:"), accessibilityWindow)
}

// Sets the array that contains all the app’s windows.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityWindows(_:)
func (c NSCell) SetAccessibilityWindows(accessibilityWindows foundation.INSArray) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityWindows:"), accessibilityWindows)
}

// Sets the child accessibility element that represents the window’s zoom
// button.
//
// See: https://developer.apple.com/documentation/AppKit/NSAccessibilityProtocol/setAccessibilityZoomButton(_:)
func (c NSCell) SetAccessibilityZoomButton(accessibilityZoomButton objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setAccessibilityZoomButton:"), accessibilityZoomButton)
}
func (c NSCell) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](c.ID, objc.Sel("encodeWithCoder:"), coder)
}

// The cell’s value as an Objective-C object.
//
// # Discussion
//
// To be valid object value, the cell must have a formatter capable of
// converting the object to and from its textual representation. The value of
// this property is `nil` if an object has not been assigned to the cell.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/objectValue
func (c NSCell) ObjectValue() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("objectValue"))
	return objectivec.Object{ID: rv}
}
func (c NSCell) SetObjectValue(value objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setObjectValue:"), value)
}

// A Boolean value that indicates whether the cell has a valid object value.
//
// # Discussion
//
// The value of this property is true if the cell has a valid object value or
// false if it does not. A valid object value is one that the cell’s
// formatter can “understand.” Objects are always assumed to be valid
// unless they are rejected by the formatter. Invalid objects can still be
// accepted by the delegate of the cell’s [NSControl] object (using the
// [ControlDidFailToFormatStringErrorDescription] delegate method).
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/hasValidObjectValue
func (c NSCell) HasValidObjectValue() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("hasValidObjectValue"))
	return rv
}

// The cell’s value as an integer.
//
// # Discussion
//
// Use the [NSCell.IntegerValue] property instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/intValue
func (c NSCell) IntValue() int32 {
	rv := objc.Send[int32](c.ID, objc.Sel("intValue"))
	return rv
}
func (c NSCell) SetIntValue(value int32) {
	objc.Send[struct{}](c.ID, objc.Sel("setIntValue:"), value)
}

// The cell’s value as an integer value.
//
// # Discussion
//
// This property uses the [NSCell.ObjectValue] property to access the actual
// value. If the cell is not a text-type cell or its contents are not
// scannable, the value in this property is `0`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/integerValue
func (c NSCell) IntegerValue() int {
	rv := objc.Send[int](c.ID, objc.Sel("integerValue"))
	return rv
}
func (c NSCell) SetIntegerValue(value int) {
	objc.Send[struct{}](c.ID, objc.Sel("setIntegerValue:"), value)
}

// The cell’s value as a string.
//
// # Discussion
//
// This property uses the [NSCell.ObjectValue] property to access the actual
// value. If no formatter is assigned to the cell or if the formatter cannot
// “translate” a new string appropriately, the cell is flagged as having
// an invalid object. If the cell’s object is not an [NSString] object or
// cannot be converted to one, this property contains an empty string. If the
// cell is not a text-type cell, this method converts it to one before setting
// the object value.
//
// If you use a class that has an [NSCell.AttributedStringValue] property, the
// cell gets the string from that property instead of this one.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/stringValue
//
// [NSString]: https://developer.apple.com/documentation/Foundation/NSString
func (c NSCell) StringValue() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("stringValue"))
	return foundation.NSStringFromID(rv).String()
}
func (c NSCell) SetStringValue(value string) {
	objc.Send[struct{}](c.ID, objc.Sel("setStringValue:"), objc.String(value))
}

// The cell’s value as a double-precision floating-point number.
//
// # Discussion
//
// This property uses the [NSCell.ObjectValue] property to access the actual
// value. If the cell is not a text-type cell or the cell’s value is not
// scannable, this property contains the value `0`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/doubleValue
func (c NSCell) DoubleValue() float64 {
	rv := objc.Send[float64](c.ID, objc.Sel("doubleValue"))
	return rv
}
func (c NSCell) SetDoubleValue(value float64) {
	objc.Send[struct{}](c.ID, objc.Sel("setDoubleValue:"), value)
}

// The cell’s value as a single-precision floating-point number.
//
// # Discussion
//
// This property uses the [NSCell.ObjectValue] property to access the actual
// value. If the cell is not a text-type cell or the cell’s value is not
// scannable, this property contains the value `0`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/floatValue
func (c NSCell) FloatValue() float32 {
	rv := objc.Send[float32](c.ID, objc.Sel("floatValue"))
	return rv
}
func (c NSCell) SetFloatValue(value float32) {
	objc.Send[struct{}](c.ID, objc.Sel("setFloatValue:"), value)
}

// The type of the cell.
//
// # Discussion
//
// When you change the cell type to [NSTextCellType], the cell converts gives
// itself a default title and sets the font to the system font at the default
// size. When you change the cell type to [NSImageCellType], the cell type
// does not change until you assign a new non-`nil` image to it.
//
// For a list of possible cell types, see [NSCell.CellType].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/type
//
// [NSCell.CellType]: https://developer.apple.com/documentation/AppKit/NSCell/CellType
func (c NSCell) Type() NSCellType {
	rv := objc.Send[NSCellType](c.ID, objc.Sel("type"))
	return NSCellType(rv)
}
func (c NSCell) SetType(value NSCellType) {
	objc.Send[struct{}](c.ID, objc.Sel("setType:"), value)
}

// A Boolean value indicating whether the cell is currently enabled.
//
// # Discussion
//
// The value of this property is true when the cell is enabled or false when
// it is disabled. The text of disabled cells is gray. If a cell is disabled,
// it cannot be highlighted, does not support mouse tracking (and thus cannot
// participate in target/action functionality), and cannot be edited. However,
// you can still alter many attributes of a disabled cell programmatically.
// (The [NSCell.State] property, for instance, still works.)
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/isEnabled
func (c NSCell) IsEnabled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isEnabled"))
	return rv
}
func (c NSCell) SetEnabled(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setEnabled:"), value)
}

// A Boolean value indicating whether the cell assumes responsibility for undo
// operations.
//
// # Discussion
//
// The value of this property is true if the cell handles undo operations
// itself or false if the app’s custom undo manager must handle undo
// behavior. Cell subclasses set the value of this property to indicate their
// preference for handling undo operations. For example, the [NSTextFieldCell]
// class uses sets this property to indicate it handles undo operations for
// edited text, and other controls set a value that is appropriate for their
// implementation. Do not change the value of this property otherwise.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/allowsUndo
func (c NSCell) AllowsUndo() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("allowsUndo"))
	return rv
}
func (c NSCell) SetAllowsUndo(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAllowsUndo:"), value)
}

// A Boolean value indicating whether the cell has a bezeled border.
//
// # Discussion
//
// The value of this property is true if the cell has a bezeled border or
// false if it does not. This property is mutually exclusive with the
// [NSCell.Bordered] property—that is, a cell’s border can be plain or
// bezeled but not both. Changing the value of this property automatically
// removes any border that has been set, regardless of the value you assign to
// the property.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/isBezeled
func (c NSCell) IsBezeled() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isBezeled"))
	return rv
}
func (c NSCell) SetBezeled(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setBezeled:"), value)
}

// A Boolean value indicating whether the cell draws itself outlined with a
// plain border.
//
// # Discussion
//
// The value of this property is true if the cell has a plain border or false
// if it does not. This property is mutually exclusive with the
// [NSCell.Bezeled] property—that is, a cell’s border can be plain or
// bezeled but not both. Changing the value of this property automatically
// removes any bezel that has been set, regardless of the value you assign to
// the property.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/isBordered
func (c NSCell) IsBordered() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isBordered"))
	return rv
}
func (c NSCell) SetBordered(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setBordered:"), value)
}

// A Boolean value indicating whether the cell is completely opaque.
//
// # Discussion
//
// The value of this property is true if the cell is completely opaque or
// false if it contains some transparency.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/isOpaque
func (c NSCell) IsOpaque() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isOpaque"))
	return rv
}

// The cell’s control tint.
//
// # Discussion
//
// The default value of this property is [NSDefaultControlTint].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/controlTint
func (c NSCell) ControlTint() NSControlTint {
	rv := objc.Send[NSControlTint](c.ID, objc.Sel("controlTint"))
	return NSControlTint(rv)
}
func (c NSCell) SetControlTint(value NSControlTint) {
	objc.Send[struct{}](c.ID, objc.Sel("setControlTint:"), value)
}

// The cell’s background style.
//
// # Discussion
//
// The background describes the surface the cell is drawn onto in the
// [NSCell.DrawWithFrameInView] method. A control typically sets the value of
// this property before it asks the cell to draw. A cell may draw differently
// based on background characteristics. For example, a table view drawing a
// cell in a selected row might set the value to [dark]. A text cell might
// decide to render its text white as a result. A rating-style level indicator
// might draw its stars white instead of gray.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/backgroundStyle
//
// [dark]: https://developer.apple.com/documentation/AppKit/NSView/BackgroundStyle/dark
func (c NSCell) BackgroundStyle() NSBackgroundStyle {
	rv := objc.Send[NSBackgroundStyle](c.ID, objc.Sel("backgroundStyle"))
	return NSBackgroundStyle(rv)
}
func (c NSCell) SetBackgroundStyle(value NSBackgroundStyle) {
	objc.Send[struct{}](c.ID, objc.Sel("setBackgroundStyle:"), value)
}

// The cell’s interior background style.
//
// # Discussion
//
// The interior background style describes the surface drawn onto in the
// [NSCell.DrawInteriorWithFrameInView] method. This is often the same as the
// [NSCell.BackgroundStyle], but a button that draws a bezel would use a
// different value for this property.
//
// In a custom button with a custom bezel you can override this property and
// return a different value to describe that surface. A cell that has custom
// interior drawing might use the value of this property to pick an image that
// looks good on the cell.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/interiorBackgroundStyle
func (c NSCell) InteriorBackgroundStyle() NSBackgroundStyle {
	rv := objc.Send[NSBackgroundStyle](c.ID, objc.Sel("interiorBackgroundStyle"))
	return NSBackgroundStyle(rv)
}

// A Boolean value indicating whether the cell supports three states instead
// of two.
//
// # Discussion
//
// When the value of this property is true, the cell supports three states:
// on, off, and mixed. When the value is false, the cell supports only the on
// and off states.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/allowsMixedState
func (c NSCell) AllowsMixedState() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("allowsMixedState"))
	return rv
}
func (c NSCell) SetAllowsMixedState(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAllowsMixedState:"), value)
}

// The cell’s next state.
//
// # Discussion
//
// If a cell has three states, it cycles in this order: on, off, mixed, on,
// off, and so forth. If the cell has only two states, it toggles between
// them.
//
// For a list of constants representing the possible cell states, see
// [NSCellStateValue].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/nextState
func (c NSCell) NextState() int {
	rv := objc.Send[int](c.ID, objc.Sel("nextState"))
	return rv
}

// The cell’s current state.
//
// # Discussion
//
// The [NSOffState] state indicates the normal or unpressed state. The
// [NSOnState] state indicates the alternate or pressed state. The
// [NSMixedState] state indicates that the feature represented by the control
// is in effect somewhere.
//
// Although using the enumerated constants is preferred, you can also assign
// an integer value to this property. If the cell has two states, `0` is
// treated as [NSOffState], and a nonzero value is treated as [NSOnState]. If
// the cell has three states, `0` is treated as [NSOffState], a negative value
// is treated as [NSMixedState], and a positive value is treated as
// [NSOnState].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/state
//
// [NSMixedState]: https://developer.apple.com/documentation/AppKit/NSMixedState
// [NSOffState]: https://developer.apple.com/documentation/AppKit/NSOffState
// [NSOnState]: https://developer.apple.com/documentation/AppKit/NSOnState
func (c NSCell) State() NSControlStateValue {
	rv := objc.Send[NSControlStateValue](c.ID, objc.Sel("state"))
	return NSControlStateValue(rv)
}
func (c NSCell) SetState(value NSControlStateValue) {
	objc.Send[struct{}](c.ID, objc.Sel("setState:"), value)
}

// A Boolean value indicating whether the cell is editable.
//
// # Discussion
//
// When the value of this property is true, the cell is editable. When the
// value is true, the text of the cell is also made selectable. When you
// change the value of the property to false, the [NSCell.Selectable] property
// is restored to the value it had before the cell was made editable.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/isEditable
func (c NSCell) IsEditable() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isEditable"))
	return rv
}
func (c NSCell) SetEditable(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setEditable:"), value)
}

// A Boolean value indicating whether the cell’s text can be selected.
//
// # Discussion
//
// When the value of this property is true, the cell’s text is selectable.
// Setting the value of this property to false also sets the [NSCell.Editable]
// property to false. If the value of this cell is true, the value in the
// [NSCell.Editable] property is not affected.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/isSelectable
func (c NSCell) IsSelectable() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isSelectable"))
	return rv
}
func (c NSCell) SetSelectable(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setSelectable:"), value)
}

// A Boolean value indicating whether excess text scrolls past the cell’s
// bounds.
//
// # Discussion
//
// When the value of this property is true, text can be scrolled past the
// cell’s bound. When the value is false, the cell wraps its text.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/isScrollable
func (c NSCell) IsScrollable() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isScrollable"))
	return rv
}
func (c NSCell) SetScrollable(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setScrollable:"), value)
}

// The alignment of the cell’s text.
//
// # Discussion
//
// The default value of this property is [NSNaturalTextAlignment]. For a list
// of possible text alignments, see [NSTextAlignment].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/alignment
//
// [NSTextAlignment]: https://developer.apple.com/documentation/AppKit/NSTextAlignment
func (c NSCell) Alignment() NSTextAlignment {
	rv := objc.Send[NSTextAlignment](c.ID, objc.Sel("alignment"))
	return NSTextAlignment(rv)
}
func (c NSCell) SetAlignment(value NSTextAlignment) {
	objc.Send[struct{}](c.ID, objc.Sel("setAlignment:"), value)
}

// The font that the cell uses to display text.
//
// # Discussion
//
// The value of this property is `nil` if the cell is not a text-type cell.
// Assigning a new font object to this property converts the cell to a
// text-type cell if it is not already one.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/font
func (c NSCell) Font() INSFont {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("font"))
	return NSFontFromID(objc.ID(rv))
}
func (c NSCell) SetFont(value INSFont) {
	objc.Send[struct{}](c.ID, objc.Sel("setFont:"), value)
}

// The line break mode to use when drawing text in the cell.
//
// # Discussion
//
// The value in this property can also be modified when you change the value
// of the [NSCell.Wraps] property. For a list of supported line break modes,
// see NSLineBreakMode.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/lineBreakMode
func (c NSCell) LineBreakMode() NSLineBreakMode {
	rv := objc.Send[NSLineBreakMode](c.ID, objc.Sel("lineBreakMode"))
	return NSLineBreakMode(rv)
}
func (c NSCell) SetLineBreakMode(value NSLineBreakMode) {
	objc.Send[struct{}](c.ID, objc.Sel("setLineBreakMode:"), value)
}

// A Boolean value indicating whether the cell truncates text that does not
// fit within the cell’s bounds.
//
// # Discussion
//
// When the value of this property is true, the cell truncates text and adds
// an ellipsis character to the last visible line when the text does not fit.
// The value in the [NSCell.LineBreakMode] property must be
// [NSLineBreakByWordWrapping] or [NSLineBreakByCharWrapping] for this option
// to have any effect.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/truncatesLastVisibleLine
func (c NSCell) TruncatesLastVisibleLine() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("truncatesLastVisibleLine"))
	return rv
}
func (c NSCell) SetTruncatesLastVisibleLine(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setTruncatesLastVisibleLine:"), value)
}

// A Boolean value indicating whether the cell wraps text whose length that
// exceeds the cell’s frame.
//
// # Discussion
//
// When the value of this property is true, the cell wraps text and makes the
// cell non-scrollable. If the text of the cell is an attributed string value,
// you must explicitly set the paragraph style line break mode. Setting the
// value of this property to true is equivalent to setting the
// [NSCell.LineBreakMode] property to [NSLineBreakByWordWrapping].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/wraps
func (c NSCell) Wraps() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("wraps"))
	return rv
}
func (c NSCell) SetWraps(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setWraps:"), value)
}

// The initial writing direction used to determine the actual writing
// direction for text.
//
// # Discussion
//
// The default value of this property is [NSWritingDirectionNatural]. The Text
// system uses this value as a hint for calculating the actual direction for
// displaying Unicode characters. If you know the base writing direction of
// the text you are rendering, you can set the value of this property to the
// correct direction to help the text system.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/baseWritingDirection
func (c NSCell) BaseWritingDirection() NSWritingDirection {
	rv := objc.Send[NSWritingDirection](c.ID, objc.Sel("baseWritingDirection"))
	return NSWritingDirection(rv)
}
func (c NSCell) SetBaseWritingDirection(value NSWritingDirection) {
	objc.Send[struct{}](c.ID, objc.Sel("setBaseWritingDirection:"), value)
}

// The cell’s value as an attributed string.
//
// # Discussion
//
// Use this property to get the value of the cell interpreted as an attributed
// string. The textual attributes included in the string are the default
// paragraph style, the cell’s font and alignment, and whether the cell is
// enabled and scrollable.
//
// When setting the value of this property, if the cell has a formatter, but
// the formatter does not understand the attributed string, the formatter
// marks the cell’s object as invalid. If the receiver is not a text-type
// cell, it is converted to one before the value is set.
//
// If you use a class that has an [NSCell.AttributedStringValue] property, the
// cell gets the string from that property instead of using the
// [NSCell.StringValue] property.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/attributedStringValue
func (c NSCell) AttributedStringValue() foundation.NSAttributedString {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("attributedStringValue"))
	return foundation.NSAttributedStringFromID(objc.ID(rv))
}
func (c NSCell) SetAttributedStringValue(value foundation.NSAttributedString) {
	objc.Send[struct{}](c.ID, objc.Sel("setAttributedStringValue:"), value)
}

// A Boolean value indicating whether the cell allows the editing of its
// content’s text attributes by the user.
//
// # Discussion
//
// When the value of this property is true, the user can modify the font and
// other textual attributes of the cell. When the value is false, the user
// cannot edit the text or import graphics, which effectively means the cell
// cannot support RTFD text.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/allowsEditingTextAttributes
func (c NSCell) AllowsEditingTextAttributes() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("allowsEditingTextAttributes"))
	return rv
}
func (c NSCell) SetAllowsEditingTextAttributes(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setAllowsEditingTextAttributes:"), value)
}

// A Boolean value indicating whether the cell supports the importation of
// images into its text.
//
// # Discussion
//
// When the value of this property is true, the cell can import images into
// its text and support the RTFD text format.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/importsGraphics
func (c NSCell) ImportsGraphics() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("importsGraphics"))
	return rv
}
func (c NSCell) SetImportsGraphics(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setImportsGraphics:"), value)
}

// The cell’s title text.
//
// # Discussion
//
// This property contains the string to display in the cell. Subclasses (such
// as [NSButtonCell]) may use the title for a different purpose.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/title
func (c NSCell) Title() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("title"))
	return foundation.NSStringFromID(rv).String()
}
func (c NSCell) SetTitle(value string) {
	objc.Send[struct{}](c.ID, objc.Sel("setTitle:"), objc.String(value))
}

// The action performed by the cell.
//
// # Discussion
//
// The value of this property is the selector to call on the cell’s
// [NSCell.Target] object. Set the value of this property to `nil` to stop the
// delivery of action messages.
//
// The default value of this property is `nil`. Setting the value of this
// property raises with [internalInconsistencyException]. Subclasses are
// expected to override this property as part of their target/action
// implementation.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/action
//
// [internalInconsistencyException]: https://developer.apple.com/documentation/Foundation/NSExceptionName/internalInconsistencyException
func (c NSCell) Action() objc.SEL {
	rv := objc.Send[objc.SEL](c.ID, objc.Sel("action"))
	return rv
}
func (c NSCell) SetAction(value objc.SEL) {
	objc.Send[struct{}](c.ID, objc.Sel("setAction:"), value)
}

// The object that receives the cell’s action messages.
//
// # Discussion
//
// The value of this property is the object that implements the selector
// specified by the [NSCell.Action] property. Set the value of this property
// to `nil` to stop the delivery of action messages.
//
// The default value of this property is `nil`. Setting the value of this
// property raises with [internalInconsistencyException]. Subclasses are
// expected to override this property as part of their target/action
// implementation.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/target
//
// [internalInconsistencyException]: https://developer.apple.com/documentation/Foundation/NSExceptionName/internalInconsistencyException
func (c NSCell) Target() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("target"))
	return objectivec.Object{ID: rv}
}
func (c NSCell) SetTarget(value objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setTarget:"), value)
}

// A Boolean value indicating whether the cell sends its action message
// continuously during mouse tracking.
//
// # Discussion
//
// When the value of this property is YES, the cell’s action message is sent
// continuously during mouse tracking. In practice, the continuous delivery of
// action messages has meaning only for [NSActionCell] and its subclasses,
// which implement the target/action mechanism. Some [NSControl] subclasses,
// notably [NSMatrix], send a default action to a default target when a cell
// doesn’t provide a target or action.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/isContinuous
func (c NSCell) IsContinuous() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isContinuous"))
	return rv
}
func (c NSCell) SetContinuous(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setContinuous:"), value)
}

// The image displayed by the cell, if any.
//
// # Discussion
//
// Setting the value of this property converts the cell to an image-type cell,
// if it is not one already. The value of this property is `nil` if the cell
// is not an image-type cell.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/image
func (c NSCell) Image() INSImage {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("image"))
	return NSImageFromID(objc.ID(rv))
}
func (c NSCell) SetImage(value INSImage) {
	objc.Send[struct{}](c.ID, objc.Sel("setImage:"), value)
}

// A tag for identifying the cell.
//
// # Discussion
//
// Tags allow you to identify particular cells. Tag values are not used
// internally by AppKit. You typically set tag values in Interface Builder and
// use them at runtime in your application. When you set the tag of a control
// with a single cell in Interface Builder, it sets the tags of both the
// control and the cell to the same value as a convenience.
//
// The default value of this property is `-1`. Setting the value of this
// property raises with [internalInconsistencyException]. Subclasses are
// expected to override this property if they support tags. The [NSActionCell]
// class implements this property and stores the integer you specify.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/tag
//
// [internalInconsistencyException]: https://developer.apple.com/documentation/Foundation/NSExceptionName/internalInconsistencyException
func (c NSCell) Tag() int {
	rv := objc.Send[int](c.ID, objc.Sel("tag"))
	return rv
}
func (c NSCell) SetTag(value int) {
	objc.Send[struct{}](c.ID, objc.Sel("setTag:"), value)
}

// The cell’s formatter object.
//
// # Discussion
//
// A formatter handles the translation of the receiver’s contents between
// its onscreen representation and its object value. Cells use a formatter
// object to format the textual representation of their object value and to
// validate cell input and convert that input to an object value. When
// assigning a new formatter to a cell, the formatter attempts to interpret
// the cell’s current value. If it cannot do so, the formatter converts the
// current value to a string object.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/formatter
func (c NSCell) Formatter() foundation.Formatter {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("formatter"))
	return foundation.FormatterFromID(objc.ID(rv))
}
func (c NSCell) SetFormatter(value foundation.Formatter) {
	objc.Send[struct{}](c.ID, objc.Sel("setFormatter:"), value)
}

// The cell’s contextual menu.
//
// # Discussion
//
// Use this property to specify a menu containing contextual commands
// associated with the cell. If the cell does not have a menu, set this
// property to `nil`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/menu
func (c NSCell) Menu() INSMenu {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("menu"))
	return NSMenuFromID(objc.ID(rv))
}
func (c NSCell) SetMenu(value INSMenu) {
	objc.Send[struct{}](c.ID, objc.Sel("setMenu:"), value)
}

// A Boolean value indicating whether the cell accepts first responder status.
//
// # Discussion
//
// When the value of this property is true, the cell is able to become the
// first responder. The default value of this property is true when the cell
// is enabled. Subclasses may override this method to return a different
// value.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/acceptsFirstResponder
func (c NSCell) AcceptsFirstResponder() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("acceptsFirstResponder"))
	return rv
}

// A Boolean value indicating whether the cell provides a visual indication
// that it is the first responder.
//
// # Discussion
//
// When the value of this property is true and the cell becomes the first
// responder, the cell performs additional drawing to indicate that it is the
// first responder. The [NSCell] class itself does not draw a first-responder
// indicator. Subclasses may use the value in this property to determine
// whether or not they should draw one.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/showsFirstResponder
func (c NSCell) ShowsFirstResponder() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("showsFirstResponder"))
	return rv
}
func (c NSCell) SetShowsFirstResponder(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setShowsFirstResponder:"), value)
}

// A Boolean value indicating whether the cell refuses the first responder
// status.
//
// # Discussion
//
// Set the value of this property to true to prevent the cell from becoming
// the first responder. To determine whether the cell can become first
// responder right now, get the value of the [NSCell.AcceptsFirstResponder]
// property.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/refusesFirstResponder
func (c NSCell) RefusesFirstResponder() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("refusesFirstResponder"))
	return rv
}
func (c NSCell) SetRefusesFirstResponder(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setRefusesFirstResponder:"), value)
}

// The object represented by the cell.
//
// # Discussion
//
// Use this property to link the cell an appropriate object. For example, in a
// pop-up list of color names, the represented object of each cell could be
// the appropriate [NSColor] object.
//
// # Special Considerations
//
// When you copy an [NSCell] object, the value of this property is set to
// `nil` in the copy.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/representedObject
func (c NSCell) RepresentedObject() objectivec.IObject {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("representedObject"))
	return objectivec.Object{ID: rv}
}
func (c NSCell) SetRepresentedObject(value objectivec.IObject) {
	objc.Send[struct{}](c.ID, objc.Sel("setRepresentedObject:"), value)
}

// The modifier flags for the last (left) mouse-down event.
//
// # Discussion
//
// The value of this property is the value of the modifier flags from the most
// recent [NSEvent] object representing a mouse-down event. If tracking has
// not yet occurred or the event contained no modifier keys, the value of this
// property is `0`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/mouseDownFlags
func (c NSCell) MouseDownFlags() int {
	rv := objc.Send[int](c.ID, objc.Sel("mouseDownFlags"))
	return rv
}

// The key equivalent associated with clicking the cell.
//
// # Discussion
//
// Subclasses can override this property and return a string with a valid
// character for the key equivalent. The default implementation of this
// property returns an empty string.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/keyEquivalent
func (c NSCell) KeyEquivalent() string {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("keyEquivalent"))
	return foundation.NSStringFromID(rv).String()
}

// The type of focus ring to use with the associated view.
//
// # Discussion
//
// You can disable a view’s focus ring drawing by setting this property to
// [NSFocusRingTypeNone]. The only times you should disable focus ring drawing
// are when you want to draw your own focus ring or when there is insufficient
// space to display a focus ring in the default location.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/focusRingType
func (c NSCell) FocusRingType() NSFocusRingType {
	rv := objc.Send[NSFocusRingType](c.ID, objc.Sel("focusRingType"))
	return NSFocusRingType(rv)
}
func (c NSCell) SetFocusRingType(value NSFocusRingType) {
	objc.Send[struct{}](c.ID, objc.Sel("setFocusRingType:"), value)
}

// The minimum size needed to display the cell.
//
// # Discussion
//
// This property contains the smallest cell size (in points) required to draw
// its contents. If the cell is not a text or image cell, the cell size is set
// to (`10000`, `10000`). If an image cell does not yet have an associated
// image, the cell size is [NSZeroSize].This method takes into account of the
// size of the image or text in the cell along with any margin areas required
// by the cell’s border, if any.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/cellSize
//
// [NSZeroSize]: https://developer.apple.com/documentation/Foundation/NSZeroSize
func (c NSCell) CellSize() corefoundation.CGSize {
	rv := objc.Send[corefoundation.CGSize](c.ID, objc.Sel("cellSize"))
	return corefoundation.CGSize(rv)
}

// The size of the cell.
//
// # Discussion
//
// Use this property to change the rendered size of the cell and its control.
// For a list of possible values, see [NSControl.ControlSize].
//
// Changing the cell’s control size does not change the font used by the
// cell. Use the [NSFontClass.SystemFontSizeForControlSize] class method of
// [NSFont] to obtain an appropriate font based on the new control size.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/controlSize
//
// [NSControl.ControlSize]: https://developer.apple.com/documentation/AppKit/NSControl/ControlSize-swift.enum
func (c NSCell) ControlSize() NSControlSize {
	rv := objc.Send[NSControlSize](c.ID, objc.Sel("controlSize"))
	return NSControlSize(rv)
}
func (c NSCell) SetControlSize(value NSControlSize) {
	objc.Send[struct{}](c.ID, objc.Sel("setControlSize:"), value)
}

// The view associated with the cell.
//
// # Discussion
//
// This property contains the view associated with the cell. This view is
// normally an [NSControl] object. The default value of this property is
// `nil`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/controlView
func (c NSCell) ControlView() INSView {
	rv := objc.Send[objc.ID](c.ID, objc.Sel("controlView"))
	return NSViewFromID(objc.ID(rv))
}
func (c NSCell) SetControlView(value INSView) {
	objc.Send[struct{}](c.ID, objc.Sel("setControlView:"), value)
}

// A Boolean value indicating whether the cell has a highlighted appearance.
//
// # Discussion
//
// When the value of this property is true, the cell draws itself with a
// highlighted appearance. The default value of this property is false.
//
// Assigning a new value to this property has no effect by default. Subclasses
// can override the property to provide a highlighting behavior. For example,
// the [NSButtonCell] class overrides this property, so that when the value is
// true the button draws the button with a highlight appearance specified by
// [NSCellLightsByBackground], [NSCellLightsByContents], or
// [NSCellLightsByGray].
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/isHighlighted
func (c NSCell) IsHighlighted() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("isHighlighted"))
	return rv
}
func (c NSCell) SetHighlighted(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setHighlighted:"), value)
}

// A Boolean value indicating whether the cell’s control object sends its
// action message when the user finishes editing the cell’s text.
//
// # Discussion
//
// When the value of this property is true, the control sends its action
// message when editing is complete. Editing is complete when the user does
// one of the following:
//
// - Presses the Return key - Presses the Tab key to move out of the field -
// Clicks another text field
//
// When the value is false, the control sends its action message only when the
// user presses the Return key.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/sendsActionOnEndEditing
func (c NSCell) SendsActionOnEndEditing() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("sendsActionOnEndEditing"))
	return rv
}
func (c NSCell) SetSendsActionOnEndEditing(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setSendsActionOnEndEditing:"), value)
}

// A Boolean value indicating whether the cell’s field editor should post
// text change notifications.
//
// # Discussion
//
// When the value of this property is true, the field editor should post text
// notification changes while editing marked text. When the value is NO, the
// field editor should delay notifications until the marked text is confirmed.
//
// The default value of this property is false. Subclasses can override the
// property and change the value as appropriate.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/wantsNotificationForMarkedText
func (c NSCell) WantsNotificationForMarkedText() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("wantsNotificationForMarkedText"))
	return rv
}

// A Boolean value indicating whether the cell restricts layout and rendering
// of text to a single line.
//
// # Discussion
//
// When the value of this property is true, text layout and rendering is
// restricted to a single line. In addition, the cell ignores the return value
// from [NSCell.Wraps], interprets [NSLineBreakByWordWrapping] and
// [NSLineBreakByCharWrapping] returned by [NSCell.LineBreakMode] as
// [NSLineBreakByClipping], and configures the field editor to ignore key
// binding commands that insert paragraph and line separators.
//
// The field editor bound to a single-line cell filters out paragraph and line
// separator insertion from user actions. Cells in single-line mode use the
// fixed baseline layout. The text baseline position is determined solely by
// the control size regardless of content font style or size.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/usesSingleLineMode
func (c NSCell) UsesSingleLineMode() bool {
	rv := objc.Send[bool](c.ID, objc.Sel("usesSingleLineMode"))
	return rv
}
func (c NSCell) SetUsesSingleLineMode(value bool) {
	objc.Send[struct{}](c.ID, objc.Sel("setUsesSingleLineMode:"), value)
}

// The layout direction of the user interface.
//
// # Discussion
//
// This property specifies the general user interface layout flow directions.
// For subclasses that have multiple visual components in a single cell
// instance, this property should specify the directionality or flow of
// components.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/userInterfaceLayoutDirection
func (c NSCell) UserInterfaceLayoutDirection() NSUserInterfaceLayoutDirection {
	rv := objc.Send[NSUserInterfaceLayoutDirection](c.ID, objc.Sel("userInterfaceLayoutDirection"))
	return NSUserInterfaceLayoutDirection(rv)
}
func (c NSCell) SetUserInterfaceLayoutDirection(value NSUserInterfaceLayoutDirection) {
	objc.Send[struct{}](c.ID, objc.Sel("setUserInterfaceLayoutDirection:"), value)
}

// Returns the default menu for instances of the cell.
//
// # Return Value
//
// The default menu. The [NSCell] implementation of this method returns `nil`.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/defaultMenu
func (_NSCellClass NSCellClass) DefaultMenu() NSMenu {
	rv := objc.Send[objc.ID](objc.ID(_NSCellClass.class), objc.Sel("defaultMenu"))
	return NSMenuFromID(objc.ID(rv))
}

// Returns a Boolean value that indicates whether tracking stops when the
// cursor leaves the cell.
//
// # Return Value
//
// true if tracking stops when the cursor leaves the cell, otherwise false.
//
// # Discussion
//
// The default implementation returns false. Subclasses may override this
// method to return a different value.
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/prefersTrackingUntilMouseUp
func (_NSCellClass NSCellClass) PrefersTrackingUntilMouseUp() bool {
	rv := objc.Send[bool](objc.ID(_NSCellClass.class), objc.Sel("prefersTrackingUntilMouseUp"))
	return rv
}

// Returns the default type of focus ring for the receiver.
//
// # Return Value
//
// The default type of focus ring for the receiver (one of the values listed
// in [NSFocusRingType]).
//
// See: https://developer.apple.com/documentation/AppKit/NSCell/defaultFocusRingType
//
// [NSFocusRingType]: https://developer.apple.com/documentation/AppKit/NSFocusRingType
func (_NSCellClass NSCellClass) DefaultFocusRingType() NSFocusRingType {
	rv := objc.Send[NSFocusRingType](objc.ID(_NSCellClass.class), objc.Sel("defaultFocusRingType"))
	return NSFocusRingType(rv)
}

// Protocol methods for NSAccessibilityElementProtocol

// Protocol methods for NSAccessibilityProtocol

// Protocol methods for NSUserInterfaceItemIdentification

// A string that identifies the user interface item.
//
// # Discussion
//
// Identifiers are used during window restoration operations to uniquely
// identify the windows of the application. You can set the value of this
// string programmatically or in Interface Builder. If you create an item in
// Interface Builder and do not set a value for this string, a unique value is
// created for the item when the nib file is loaded. For programmatically
// created views, you typically set this value after creating the item but
// before adding it to a window.
//
// You should not change the value of a window’s identifier after adding any
// views to the window. For views and controls in a window, the value you
// specify for this string must be unique on a per-window basis.
//
// The slash (`/`), backslash (`\`), or colon (`:`) characters are reserved
// and must not be used in your custom identifiers. Similarly, Apple reserves
// all identifiers beginning with an underscore (`_`) character. Applications
// and frameworks should use a consistent prefix for their identifiers to
// avoid collisions with other frameworks. For a list of prefixes used by the
// system frameworks, see [OS X Frameworks] in [Mac Technology Overview].
//
// If you are subclassing a class from one of the system frameworks, do not
// override the accessor methods of this protocol.
//
// See: https://developer.apple.com/documentation/AppKit/NSUserInterfaceItemIdentification/identifier
//
// [Mac Technology Overview]: https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/OSX_Technology_Overview/About/About.html#//apple_ref/doc/uid/TP40001067
// [OS X Frameworks]: https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/OSX_Technology_Overview/SystemFrameworks/SystemFrameworks.html#//apple_ref/doc/uid/TP40001067-CH210
func (o NSCell) SetIdentifier(value NSUserInterfaceItemIdentifier) {
	objc.Send[struct{}](o.ID, objc.Sel("setIdentifier:"), objc.String(string(value)))
}
