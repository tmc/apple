// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSMutableParagraphStyle] class.
var (
	_NSMutableParagraphStyleClass     NSMutableParagraphStyleClass
	_NSMutableParagraphStyleClassOnce sync.Once
)

func getNSMutableParagraphStyleClass() NSMutableParagraphStyleClass {
	_NSMutableParagraphStyleClassOnce.Do(func() {
		_NSMutableParagraphStyleClass = NSMutableParagraphStyleClass{class: objc.GetClass("NSMutableParagraphStyle")}
	})
	return _NSMutableParagraphStyleClass
}

// GetNSMutableParagraphStyleClass returns the class object for NSMutableParagraphStyle.
func GetNSMutableParagraphStyleClass() NSMutableParagraphStyleClass {
	return getNSMutableParagraphStyleClass()
}

type NSMutableParagraphStyleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSMutableParagraphStyleClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSMutableParagraphStyleClass) Alloc() NSMutableParagraphStyle {
	rv := objc.Send[NSMutableParagraphStyle](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object for changing the values of the subattributes in a paragraph style
// attribute.
//
// # Overview
//
// The [NSMutableParagraphStyle] class adds methods to its superclass,
// [NSParagraphStyle], for changing the values of the subattributes in a
// paragraph style attribute. For more information, see [NSParagraphStyle] and
// [NSAttributedString].
//
// # Setting style information
//
//   - [NSMutableParagraphStyle.SetParagraphStyle]: Replaces the subattributes of the paragraph with those in the specified paragraph style object.
//   - [NSMutableParagraphStyle.SetAlignment]: The text alignment of the paragraph.
//   - [NSMutableParagraphStyle.SetFirstLineHeadIndent]: The indentation of the first line of the paragraph.
//   - [NSMutableParagraphStyle.SetHeadIndent]: The indentation of the paragraph’s lines other than the first.
//   - [NSMutableParagraphStyle.SetTailIndent]: The trailing indentation of the paragraph.
//   - [NSMutableParagraphStyle.SetLineHeightMultiple]: The line height multiple.
//   - [NSMutableParagraphStyle.SetMaximumLineHeight]: The paragraph’s maximum line height.
//   - [NSMutableParagraphStyle.SetMinimumLineHeight]: The paragraph’s minimum line height.
//   - [NSMutableParagraphStyle.SetLineSpacing]: The distance in points between the bottom of one line fragment and the top of the next.
//   - [NSMutableParagraphStyle.SetParagraphSpacing]: The space after the end of the paragraph.
//   - [NSMutableParagraphStyle.SetParagraphSpacingBefore]: The distance between the paragraph’s top and the beginning of its text content.
//   - [NSMutableParagraphStyle.SetBaseWritingDirection]: The base writing direction for the paragraph.
//
// # Specifying tab information
//
//   - [NSMutableParagraphStyle.AddTabStop]: Adds the specified tab stop to the paragraph.
//   - [NSMutableParagraphStyle.RemoveTabStop]: Removes the first text tab with a location and type equal to the specified tab stop.
//   - [NSMutableParagraphStyle.SetTabStops]: The text tab objects that represent the paragraph’s tab stops.
//   - [NSMutableParagraphStyle.SetDefaultTabInterval]: A number used as the document’s default tab spacing.
//
// # Setting text blocks and lists
//
//   - [NSMutableParagraphStyle.SetTextBlocks]: The text blocks that contain the paragraph.
//   - [NSMutableParagraphStyle.SetTextLists]: The text lists that contain the paragraph.
//
// # Setting line-break information
//
//   - [NSMutableParagraphStyle.SetLineBreakMode]: The mode for breaking lines in the paragraph.
//   - [NSMutableParagraphStyle.SetLineBreakStrategy]: The strategies that the text system may use to break lines while laying out the paragraph.
//   - [NSMutableParagraphStyle.SetHyphenationFactor]: The paragraph’s threshold for hyphenation.
//   - [NSMutableParagraphStyle.SetUsesDefaultHyphenation]
//   - [NSMutableParagraphStyle.SetTighteningFactorForTruncation]: The threshold for using tightening as an alternative to truncation.
//   - [NSMutableParagraphStyle.SetAllowsDefaultTighteningForTruncation]: A Boolean value that indicates whether the system tightens intercharacter spacing before truncating text.
//
// # Setting HTML header level
//
//   - [NSMutableParagraphStyle.SetHeaderLevel]: The paragraph’s header level for HTML generation.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle
//
// [NSAttributedString]: https://developer.apple.com/documentation/Foundation/NSAttributedString
type NSMutableParagraphStyle struct {
	NSParagraphStyle
}

// NSMutableParagraphStyleFromID constructs a [NSMutableParagraphStyle] from an objc.ID.
//
// An object for changing the values of the subattributes in a paragraph style
// attribute.
func NSMutableParagraphStyleFromID(id objc.ID) NSMutableParagraphStyle {
	return NSMutableParagraphStyle{NSParagraphStyle: NSParagraphStyleFromID(id)}
}

// NOTE: NSMutableParagraphStyle adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSMutableParagraphStyle] class.
//
// # Setting style information
//
//   - [INSMutableParagraphStyle.SetParagraphStyle]: Replaces the subattributes of the paragraph with those in the specified paragraph style object.
//   - [INSMutableParagraphStyle.SetAlignment]: The text alignment of the paragraph.
//   - [INSMutableParagraphStyle.SetFirstLineHeadIndent]: The indentation of the first line of the paragraph.
//   - [INSMutableParagraphStyle.SetHeadIndent]: The indentation of the paragraph’s lines other than the first.
//   - [INSMutableParagraphStyle.SetTailIndent]: The trailing indentation of the paragraph.
//   - [INSMutableParagraphStyle.SetLineHeightMultiple]: The line height multiple.
//   - [INSMutableParagraphStyle.SetMaximumLineHeight]: The paragraph’s maximum line height.
//   - [INSMutableParagraphStyle.SetMinimumLineHeight]: The paragraph’s minimum line height.
//   - [INSMutableParagraphStyle.SetLineSpacing]: The distance in points between the bottom of one line fragment and the top of the next.
//   - [INSMutableParagraphStyle.SetParagraphSpacing]: The space after the end of the paragraph.
//   - [INSMutableParagraphStyle.SetParagraphSpacingBefore]: The distance between the paragraph’s top and the beginning of its text content.
//   - [INSMutableParagraphStyle.SetBaseWritingDirection]: The base writing direction for the paragraph.
//
// # Specifying tab information
//
//   - [INSMutableParagraphStyle.AddTabStop]: Adds the specified tab stop to the paragraph.
//   - [INSMutableParagraphStyle.RemoveTabStop]: Removes the first text tab with a location and type equal to the specified tab stop.
//   - [INSMutableParagraphStyle.SetTabStops]: The text tab objects that represent the paragraph’s tab stops.
//   - [INSMutableParagraphStyle.SetDefaultTabInterval]: A number used as the document’s default tab spacing.
//
// # Setting text blocks and lists
//
//   - [INSMutableParagraphStyle.SetTextBlocks]: The text blocks that contain the paragraph.
//   - [INSMutableParagraphStyle.SetTextLists]: The text lists that contain the paragraph.
//
// # Setting line-break information
//
//   - [INSMutableParagraphStyle.SetLineBreakMode]: The mode for breaking lines in the paragraph.
//   - [INSMutableParagraphStyle.SetLineBreakStrategy]: The strategies that the text system may use to break lines while laying out the paragraph.
//   - [INSMutableParagraphStyle.SetHyphenationFactor]: The paragraph’s threshold for hyphenation.
//   - [INSMutableParagraphStyle.SetUsesDefaultHyphenation]
//   - [INSMutableParagraphStyle.SetTighteningFactorForTruncation]: The threshold for using tightening as an alternative to truncation.
//   - [INSMutableParagraphStyle.SetAllowsDefaultTighteningForTruncation]: A Boolean value that indicates whether the system tightens intercharacter spacing before truncating text.
//
// # Setting HTML header level
//
//   - [INSMutableParagraphStyle.SetHeaderLevel]: The paragraph’s header level for HTML generation.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle
type INSMutableParagraphStyle interface {
	INSParagraphStyle

	// Topic: Setting style information

	// Replaces the subattributes of the paragraph with those in the specified paragraph style object.
	SetParagraphStyle(obj INSParagraphStyle)
	// The text alignment of the paragraph.
	SetAlignment(value NSTextAlignment)
	// The indentation of the first line of the paragraph.
	SetFirstLineHeadIndent(value float64)
	// The indentation of the paragraph’s lines other than the first.
	SetHeadIndent(value float64)
	// The trailing indentation of the paragraph.
	SetTailIndent(value float64)
	// The line height multiple.
	SetLineHeightMultiple(value float64)
	// The paragraph’s maximum line height.
	SetMaximumLineHeight(value float64)
	// The paragraph’s minimum line height.
	SetMinimumLineHeight(value float64)
	// The distance in points between the bottom of one line fragment and the top of the next.
	SetLineSpacing(value float64)
	// The space after the end of the paragraph.
	SetParagraphSpacing(value float64)
	// The distance between the paragraph’s top and the beginning of its text content.
	SetParagraphSpacingBefore(value float64)
	// The base writing direction for the paragraph.
	SetBaseWritingDirection(value NSWritingDirection)

	// Topic: Specifying tab information

	// Adds the specified tab stop to the paragraph.
	AddTabStop(anObject INSTextTab)
	// Removes the first text tab with a location and type equal to the specified tab stop.
	RemoveTabStop(anObject INSTextTab)
	// The text tab objects that represent the paragraph’s tab stops.
	SetTabStops(value []NSTextTab)
	// A number used as the document’s default tab spacing.
	SetDefaultTabInterval(value float64)

	// Topic: Setting text blocks and lists

	// The text blocks that contain the paragraph.
	SetTextBlocks(value []NSTextBlock)
	// The text lists that contain the paragraph.
	SetTextLists(value []NSTextList)

	// Topic: Setting line-break information

	// The mode for breaking lines in the paragraph.
	SetLineBreakMode(value NSLineBreakMode)
	// The strategies that the text system may use to break lines while laying out the paragraph.
	SetLineBreakStrategy(value NSLineBreakStrategy)
	// The paragraph’s threshold for hyphenation.
	SetHyphenationFactor(value float32)
	SetUsesDefaultHyphenation(value bool)
	// The threshold for using tightening as an alternative to truncation.
	SetTighteningFactorForTruncation(value float32)
	// A Boolean value that indicates whether the system tightens intercharacter spacing before truncating text.
	SetAllowsDefaultTighteningForTruncation(value bool)

	// Topic: Setting HTML header level

	// The paragraph’s header level for HTML generation.
	SetHeaderLevel(value int)
}

// Init initializes the instance.
func (m NSMutableParagraphStyle) Init() NSMutableParagraphStyle {
	rv := objc.Send[NSMutableParagraphStyle](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m NSMutableParagraphStyle) Autorelease() NSMutableParagraphStyle {
	rv := objc.Send[NSMutableParagraphStyle](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSMutableParagraphStyle creates a new NSMutableParagraphStyle instance.
func NewNSMutableParagraphStyle() NSMutableParagraphStyle {
	class := getNSMutableParagraphStyleClass()
	rv := objc.Send[NSMutableParagraphStyle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSMutableParagraphStyle] instead.
//
//go:fix inline
func NewMutableParagraphStyle() NSMutableParagraphStyle {
	return NewNSMutableParagraphStyle()
}

// See: https://developer.apple.com/documentation/AppKit/NSParagraphStyle/init(coder:)
func NewNSMutableParagraphStyleWithCoder(coder foundation.INSCoder) NSMutableParagraphStyle {
	instance := getNSMutableParagraphStyleClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return NSMutableParagraphStyleFromID(rv)
}

// Deprecated: Use [NewNSMutableParagraphStyleWithCoder] instead.
//
//go:fix inline
func NewMutableParagraphStyleWithCoder(coder foundation.INSCoder) NSMutableParagraphStyle {
	return NewNSMutableParagraphStyleWithCoder(coder)
}

// Replaces the subattributes of the paragraph with those in the specified
// paragraph style object.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/setParagraphStyle(_:)
func (m NSMutableParagraphStyle) SetParagraphStyle(obj INSParagraphStyle) {
	objc.Send[struct{}](m.ID, objc.Sel("setParagraphStyle:"), obj)
}

// Adds the specified tab stop to the paragraph.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/addTabStop(_:)
func (m NSMutableParagraphStyle) AddTabStop(anObject INSTextTab) {
	objc.Send[struct{}](m.ID, objc.Sel("addTabStop:"), anObject)
}

// Removes the first text tab with a location and type equal to the specified
// tab stop.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/removeTabStop(_:)
func (m NSMutableParagraphStyle) RemoveTabStop(anObject INSTextTab) {
	objc.Send[struct{}](m.ID, objc.Sel("removeTabStop:"), anObject)
}

// SetAlignment sets the alignment property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/alignment
func (m NSMutableParagraphStyle) SetAlignment(value NSTextAlignment) {
	objc.Send[struct{}](m.ID, objc.Sel("setAlignment:"), value)
}

// SetFirstLineHeadIndent sets the firstLineHeadIndent property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/firstLineHeadIndent
func (m NSMutableParagraphStyle) SetFirstLineHeadIndent(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setFirstLineHeadIndent:"), value)
}

// SetHeadIndent sets the headIndent property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/headIndent
func (m NSMutableParagraphStyle) SetHeadIndent(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setHeadIndent:"), value)
}

// SetTailIndent sets the tailIndent property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/tailIndent
func (m NSMutableParagraphStyle) SetTailIndent(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setTailIndent:"), value)
}

// SetLineHeightMultiple sets the lineHeightMultiple property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/lineHeightMultiple
func (m NSMutableParagraphStyle) SetLineHeightMultiple(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setLineHeightMultiple:"), value)
}

// SetMaximumLineHeight sets the maximumLineHeight property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/maximumLineHeight
func (m NSMutableParagraphStyle) SetMaximumLineHeight(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setMaximumLineHeight:"), value)
}

// SetMinimumLineHeight sets the minimumLineHeight property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/minimumLineHeight
func (m NSMutableParagraphStyle) SetMinimumLineHeight(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setMinimumLineHeight:"), value)
}

// SetLineSpacing sets the lineSpacing property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/lineSpacing
func (m NSMutableParagraphStyle) SetLineSpacing(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setLineSpacing:"), value)
}

// SetParagraphSpacing sets the paragraphSpacing property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/paragraphSpacing
func (m NSMutableParagraphStyle) SetParagraphSpacing(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setParagraphSpacing:"), value)
}

// SetParagraphSpacingBefore sets the paragraphSpacingBefore property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/paragraphSpacingBefore
func (m NSMutableParagraphStyle) SetParagraphSpacingBefore(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setParagraphSpacingBefore:"), value)
}

// SetBaseWritingDirection sets the baseWritingDirection property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/baseWritingDirection
func (m NSMutableParagraphStyle) SetBaseWritingDirection(value NSWritingDirection) {
	objc.Send[struct{}](m.ID, objc.Sel("setBaseWritingDirection:"), value)
}

// SetTabStops sets the tabStops property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/tabStops
func (m NSMutableParagraphStyle) SetTabStops(value []NSTextTab) {
	objc.Send[struct{}](m.ID, objc.Sel("setTabStops:"), objectivec.IObjectSliceToNSArray(value))
}

// SetDefaultTabInterval sets the defaultTabInterval property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/defaultTabInterval
func (m NSMutableParagraphStyle) SetDefaultTabInterval(value float64) {
	objc.Send[struct{}](m.ID, objc.Sel("setDefaultTabInterval:"), value)
}

// SetTextBlocks sets the textBlocks property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/textBlocks
func (m NSMutableParagraphStyle) SetTextBlocks(value []NSTextBlock) {
	objc.Send[struct{}](m.ID, objc.Sel("setTextBlocks:"), objectivec.IObjectSliceToNSArray(value))
}

// SetTextLists sets the textLists property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/textLists
func (m NSMutableParagraphStyle) SetTextLists(value []NSTextList) {
	objc.Send[struct{}](m.ID, objc.Sel("setTextLists:"), objectivec.IObjectSliceToNSArray(value))
}

// SetLineBreakMode sets the lineBreakMode property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/lineBreakMode
func (m NSMutableParagraphStyle) SetLineBreakMode(value NSLineBreakMode) {
	objc.Send[struct{}](m.ID, objc.Sel("setLineBreakMode:"), value)
}

// SetLineBreakStrategy sets the lineBreakStrategy property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/lineBreakStrategy
func (m NSMutableParagraphStyle) SetLineBreakStrategy(value NSLineBreakStrategy) {
	objc.Send[struct{}](m.ID, objc.Sel("setLineBreakStrategy:"), value)
}

// SetHyphenationFactor sets the hyphenationFactor property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/hyphenationFactor
func (m NSMutableParagraphStyle) SetHyphenationFactor(value float32) {
	objc.Send[struct{}](m.ID, objc.Sel("setHyphenationFactor:"), value)
}

// SetUsesDefaultHyphenation sets the usesDefaultHyphenation property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/usesDefaultHyphenation
func (m NSMutableParagraphStyle) SetUsesDefaultHyphenation(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setUsesDefaultHyphenation:"), value)
}

// SetTighteningFactorForTruncation sets the tighteningFactorForTruncation property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/tighteningFactorForTruncation
func (m NSMutableParagraphStyle) SetTighteningFactorForTruncation(value float32) {
	objc.Send[struct{}](m.ID, objc.Sel("setTighteningFactorForTruncation:"), value)
}

// SetAllowsDefaultTighteningForTruncation sets the allowsDefaultTighteningForTruncation property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/allowsDefaultTighteningForTruncation
func (m NSMutableParagraphStyle) SetAllowsDefaultTighteningForTruncation(value bool) {
	objc.Send[struct{}](m.ID, objc.Sel("setAllowsDefaultTighteningForTruncation:"), value)
}

// SetHeaderLevel sets the headerLevel property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/AppKit/NSMutableParagraphStyle/headerLevel
func (m NSMutableParagraphStyle) SetHeaderLevel(value int) {
	objc.Send[struct{}](m.ID, objc.Sel("setHeaderLevel:"), value)
}
