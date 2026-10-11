// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSAccessibility protocol.
type NSAccessibility interface {
	objectivec.IObject

	// AccessibilityLayoutPointForScreenPoint protocol.
	AccessibilityLayoutPointForScreenPoint(point unsafe.Pointer) unsafe.Pointer

	// AccessibilityLayoutSizeForScreenSize protocol.
	AccessibilityLayoutSizeForScreenSize(size unsafe.Pointer) unsafe.Pointer

	// AccessibilityScreenPointForLayoutPoint protocol.
	AccessibilityScreenPointForLayoutPoint(point unsafe.Pointer) unsafe.Pointer

	// AccessibilityScreenSizeForLayoutSize protocol.
	AccessibilityScreenSizeForLayoutSize(size unsafe.Pointer) unsafe.Pointer

	// AccessibilityCellForColumnRow protocol.
	AccessibilityCellForColumnRow(column int64, row int64) objectivec.IObject

	// AccessibilityAttributedStringForRange protocol.
	AccessibilityAttributedStringForRange(range_ unsafe.Pointer) objectivec.IObject

	// AccessibilityRangeForLine protocol.
	AccessibilityRangeForLine(line int64) unsafe.Pointer

	// AccessibilityStringForRange protocol.
	AccessibilityStringForRange(range_ unsafe.Pointer) objectivec.IObject

	// AccessibilityRangeForPosition protocol.
	AccessibilityRangeForPosition(position unsafe.Pointer) unsafe.Pointer

	// AccessibilityRangeForIndex protocol.
	AccessibilityRangeForIndex(index int64) unsafe.Pointer

	// AccessibilityFrameForRange protocol.
	AccessibilityFrameForRange(range_ unsafe.Pointer) unsafe.Pointer

	// AccessibilityRTFForRange protocol.
	AccessibilityRTFForRange(range_ unsafe.Pointer) objectivec.IObject

	// AccessibilityStyleRangeForIndex protocol.
	AccessibilityStyleRangeForIndex(index int64) unsafe.Pointer

	// AccessibilityLineForIndex protocol.
	AccessibilityLineForIndex(index int64) int64

	// AccessibilityPerformCancel protocol.
	AccessibilityPerformCancel() bool

	// AccessibilityPerformConfirm protocol.
	AccessibilityPerformConfirm() bool

	// AccessibilityPerformDecrement protocol.
	AccessibilityPerformDecrement() bool

	// AccessibilityPerformDelete protocol.
	AccessibilityPerformDelete() bool

	// AccessibilityPerformIncrement protocol.
	AccessibilityPerformIncrement() bool

	// AccessibilityPerformPick protocol.
	AccessibilityPerformPick() bool

	// AccessibilityPerformPress protocol.
	AccessibilityPerformPress() bool

	// AccessibilityPerformRaise protocol.
	AccessibilityPerformRaise() bool

	// AccessibilityPerformShowAlternateUI protocol.
	AccessibilityPerformShowAlternateUI() bool

	// AccessibilityPerformShowDefaultUI protocol.
	AccessibilityPerformShowDefaultUI() bool

	// AccessibilityPerformShowMenu protocol.
	AccessibilityPerformShowMenu() bool

	// IsAccessibilitySelectorAllowed protocol.
	IsAccessibilitySelectorAllowed(allowed objc.SEL) bool

	// IsAccessibilityElement protocol.
	IsAccessibilityElement() bool

	// IsAccessibilityFocused protocol.
	IsAccessibilityFocused() bool

	// IsAccessibilitySelected protocol.
	IsAccessibilitySelected() bool

	// IsAccessibilityExpanded protocol.
	IsAccessibilityExpanded() bool

	// IsAccessibilityEdited protocol.
	IsAccessibilityEdited() bool

	// IsAccessibilityEnabled protocol.
	IsAccessibilityEnabled() bool

	// IsAccessibilityProtectedContent protocol.
	IsAccessibilityProtectedContent() bool

	// IsAccessibilityAlternateUIVisible protocol.
	IsAccessibilityAlternateUIVisible() bool

	// IsAccessibilityRequired protocol.
	IsAccessibilityRequired() bool

	// IsAccessibilityHidden protocol.
	IsAccessibilityHidden() bool

	// IsAccessibilityFrontmost protocol.
	IsAccessibilityFrontmost() bool

	// IsAccessibilityOrderedByRow protocol.
	IsAccessibilityOrderedByRow() bool

	// IsAccessibilityDisclosed protocol.
	IsAccessibilityDisclosed() bool

	// IsAccessibilityModal protocol.
	IsAccessibilityModal() bool

	// IsAccessibilityMain protocol.
	IsAccessibilityMain() bool

	// IsAccessibilityMinimized protocol.
	IsAccessibilityMinimized() bool
}

// NSAccessibilityObject wraps an existing Objective-C object that conforms to the NSAccessibility protocol.
type NSAccessibilityObject struct {
	objectivec.Object
}

func (o NSAccessibilityObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSAccessibilityObjectFromID constructs a [NSAccessibilityObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSAccessibilityObjectFromID(id objc.ID) NSAccessibilityObject {
	return NSAccessibilityObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSAccessibilityObject) AccessibilityLayoutPointForScreenPoint(point unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("accessibilityLayoutPointForScreenPoint:"), point)
	return rv
}
func (o NSAccessibilityObject) AccessibilityLayoutSizeForScreenSize(size unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("accessibilityLayoutSizeForScreenSize:"), size)
	return rv
}
func (o NSAccessibilityObject) AccessibilityScreenPointForLayoutPoint(point unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("accessibilityScreenPointForLayoutPoint:"), point)
	return rv
}
func (o NSAccessibilityObject) AccessibilityScreenSizeForLayoutSize(size unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("accessibilityScreenSizeForLayoutSize:"), size)
	return rv
}
func (o NSAccessibilityObject) AccessibilityCellForColumnRow(column int64, row int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("accessibilityCellForColumn:row:"), column, row)
	return objectivec.Object{ID: rv}
}
func (o NSAccessibilityObject) AccessibilityAttributedStringForRange(range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("accessibilityAttributedStringForRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (o NSAccessibilityObject) AccessibilityRangeForLine(line int64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("accessibilityRangeForLine:"), line)
	return rv
}
func (o NSAccessibilityObject) AccessibilityStringForRange(range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("accessibilityStringForRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (o NSAccessibilityObject) AccessibilityRangeForPosition(position unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("accessibilityRangeForPosition:"), position)
	return rv
}
func (o NSAccessibilityObject) AccessibilityRangeForIndex(index int64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("accessibilityRangeForIndex:"), index)
	return rv
}
func (o NSAccessibilityObject) AccessibilityFrameForRange(range_ unsafe.Pointer) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("accessibilityFrameForRange:"), range_)
	return rv
}
func (o NSAccessibilityObject) AccessibilityRTFForRange(range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("accessibilityRTFForRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (o NSAccessibilityObject) AccessibilityStyleRangeForIndex(index int64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("accessibilityStyleRangeForIndex:"), index)
	return rv
}
func (o NSAccessibilityObject) AccessibilityLineForIndex(index int64) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("accessibilityLineForIndex:"), index)
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformCancel() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformCancel"))
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformConfirm() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformConfirm"))
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformDecrement() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformDecrement"))
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformDelete() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformDelete"))
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformIncrement() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformIncrement"))
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformPick() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformPick"))
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformPress() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformPress"))
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformRaise() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformRaise"))
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformShowAlternateUI() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformShowAlternateUI"))
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformShowDefaultUI() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformShowDefaultUI"))
	return rv
}
func (o NSAccessibilityObject) AccessibilityPerformShowMenu() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("accessibilityPerformShowMenu"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilitySelectorAllowed(allowed objc.SEL) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilitySelectorAllowed:"), allowed)
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityElement() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityElement"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityFocused() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityFocused"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilitySelected() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilitySelected"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityExpanded() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityExpanded"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityEdited() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityEdited"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityEnabled"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityProtectedContent() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityProtectedContent"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityAlternateUIVisible() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityAlternateUIVisible"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityRequired() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityRequired"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityHidden() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityHidden"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityFrontmost() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityFrontmost"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityOrderedByRow() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityOrderedByRow"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityDisclosed() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityDisclosed"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityModal() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityModal"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityMain() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityMain"))
	return rv
}
func (o NSAccessibilityObject) IsAccessibilityMinimized() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isAccessibilityMinimized"))
	return rv
}
