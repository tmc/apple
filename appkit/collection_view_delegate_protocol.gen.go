// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of methods that you use to manage the behavior of a collection view.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate
type NSCollectionViewDelegate interface {
	objectivec.IObject
}

// NSCollectionViewDelegateObject wraps an existing Objective-C object that conforms to the NSCollectionViewDelegate protocol.
type NSCollectionViewDelegateObject struct {
	objectivec.Object
}

func (o NSCollectionViewDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSCollectionViewDelegateObjectFromID constructs a [NSCollectionViewDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSCollectionViewDelegateObjectFromID(id objc.ID) NSCollectionViewDelegateObject {
	return NSCollectionViewDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Asks the delegate to approve the pending selection of items.
//
// collectionView: The collection view making the request.
//
// indexPaths: The set of [NSIndexPath] objects corresponding to the items selected by the
// user.
//
// # Return Value
//
// The set of [NSIndexPath] objects corresponding to the items that you want
// to be selected. If you do not want any items selected, return an empty set.
//
// # Discussion
//
// Use this method to approve or modify the items that the user tries to
// select. During interactive selection, the collection view calls this method
// whenever the user selects new items. Your implementation of the method can
// return the proposed set of index paths as-is or modify the set before
// returning it. You might modify the set to disallow the selection of
// specific items or specific combinations of items.
//
// This method is not called when you set the selection programmatically using
// the methods of the [NSCollectionView] class. If you do not implement this
// method, the collection view selects the items specified by the `indexPaths`
// parameter.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:shouldSelectItemsAt:)
//
// [NSIndexPath]: https://developer.apple.com/documentation/Foundation/NSIndexPath
//
// [NSIndexPath]: https://developer.apple.com/documentation/Foundation/NSIndexPath
func (o NSCollectionViewDelegateObject) CollectionViewShouldSelectItemsAtIndexPaths(collectionView INSCollectionView, indexPaths foundation.INSSet) foundation.INSSet {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("collectionView:shouldSelectItemsAtIndexPaths:"), collectionView, indexPaths)
	return foundation.NSSetFromID(rv)
}

// Notifies the delegate object that one or more items were selected.
//
// collectionView: The collection view notifying you of the selection change.
//
// indexPaths: The set of [NSIndexPath] objects corresponding to the items that are now
// selected.
//
// # Discussion
//
// After the user successfully selects one or more items, the collection view
// calls this method to let you know that the selection has been made. Use
// this method to respond to the selection change and to make any necessary
// adjustments to your content or the collection view.
//
// This method is not called when you set the selection programmatically using
// the methods of the [NSCollectionView] class.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:didSelectItemsAt:)
//
// [NSIndexPath]: https://developer.apple.com/documentation/Foundation/NSIndexPath
func (o NSCollectionViewDelegateObject) CollectionViewDidSelectItemsAtIndexPaths(collectionView INSCollectionView, indexPaths foundation.INSSet) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:didSelectItemsAtIndexPaths:"), collectionView, indexPaths)
}

// Asks the delegate object to approve the pending deselection of items.
//
// collectionView: The collection view making the request.
//
// indexPaths: The set of [NSIndexPath] objects corresponding to the items deselected by
// the user.
//
// # Return Value
//
// The set of [NSIndexPath] objects corresponding to the items that you want
// to be deselected. If you do not want any items deselected, return an empty
// set.
//
// # Discussion
//
// Use this method to approve or modify the items that the user tries to
// deselect. During interactive selection, the collection view calls this
// method whenever the user deselects items. Your implementation of the method
// can return the proposed set of index paths as-is or modify the set before
// returning it. You might modify the set to disallow the deselection of
// specific items.
//
// This method is not called when you set the selection programmatically using
// the methods of the [NSCollectionView] class. If you do not implement this
// method, the collection view deselects the items specified by the
// `indexPaths` parameter.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:shouldDeselectItemsAt:)
//
// [NSIndexPath]: https://developer.apple.com/documentation/Foundation/NSIndexPath
//
// [NSIndexPath]: https://developer.apple.com/documentation/Foundation/NSIndexPath
func (o NSCollectionViewDelegateObject) CollectionViewShouldDeselectItemsAtIndexPaths(collectionView INSCollectionView, indexPaths foundation.INSSet) foundation.INSSet {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("collectionView:shouldDeselectItemsAtIndexPaths:"), collectionView, indexPaths)
	return foundation.NSSetFromID(rv)
}

// Notifies the delegate object that one or more items were deselected.
//
// collectionView: The collection view notifying you of the selection change.
//
// indexPaths: The set of [NSIndexPath] objects corresponding to the items that were
// deselected.
//
// # Discussion
//
// After the user successfully deselects one or more items, the collection
// view calls this method to let you know that the items are no longer
// selected. Use this method to respond to the selection change and to make
// any necessary adjustments to your content or the collection view.
//
// This method is not called when you set the selection programmatically using
// the methods of the [NSCollectionView] class.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:didDeselectItemsAt:)
//
// [NSIndexPath]: https://developer.apple.com/documentation/Foundation/NSIndexPath
func (o NSCollectionViewDelegateObject) CollectionViewDidDeselectItemsAtIndexPaths(collectionView INSCollectionView, indexPaths foundation.INSSet) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:didDeselectItemsAtIndexPaths:"), collectionView, indexPaths)
}

// Asks the delegate to approve the pending highlighting of the specified
// items.
//
// collectionView: The collection view making the request.
//
// indexPaths: The set of [NSIndexPath] objects corresponding to the items being
// highlighted.
//
// highlightState: The new highlight state for the items.
//
// # Return Value
//
// The set of [NSIndexPath] objects corresponding to the items that you want
// to receive the specified highlight. If you do not want any items to receive
// the specified highlight state, return an empty set.
//
// # Discussion
//
// Use this method to approve or modify the set of items targeted to receive
// the specified highlight state. During interactive selection or dragging,
// the collection view calls this method when actions occur that would affect
// the highlight state of items. Your implementation of the method can return
// the proposed set of index paths as-is or modify the set and disallow the
// highlighting of some or all of the items. Removing items from the set
// suppresses the corresponding actions, such as selecting the item or showing
// its eligibility as a drop target.
//
// If you do not implement this method, the collection view updates the
// highlight state for the items specified by the `indexPaths` parameter.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:shouldChangeItemsAt:to:)
//
// [NSIndexPath]: https://developer.apple.com/documentation/Foundation/NSIndexPath
//
// [NSIndexPath]: https://developer.apple.com/documentation/Foundation/NSIndexPath
func (o NSCollectionViewDelegateObject) CollectionViewShouldChangeItemsAtIndexPathsToHighlightState(collectionView INSCollectionView, indexPaths foundation.INSSet, highlightState NSCollectionViewItemHighlightState) foundation.INSSet {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("collectionView:shouldChangeItemsAtIndexPaths:toHighlightState:"), collectionView, indexPaths, highlightState)
	return foundation.NSSetFromID(rv)
}

// Notifies the delegate that the highlight state of the specified items
// changed.
//
// collectionView: The collection view notifying you of the highlight change.
//
// indexPaths: The set of [NSIndexPath] objects corresponding to the items whose highlight
// state changed.
//
// highlightState: The new highlight state of the items.
//
// # Discussion
//
// After the highlight state of one or more items changes successfully, the
// collection view calls this method to report the change. Use this method to
// respond to the change and to make any necessary adjustments to your content
// or the collection view.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:didChangeItemsAt:to:)
//
// [NSIndexPath]: https://developer.apple.com/documentation/Foundation/NSIndexPath
func (o NSCollectionViewDelegateObject) CollectionViewDidChangeItemsAtIndexPathsToHighlightState(collectionView INSCollectionView, indexPaths foundation.INSSet, highlightState NSCollectionViewItemHighlightState) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:didChangeItemsAtIndexPaths:toHighlightState:"), collectionView, indexPaths, highlightState)
}

// Notifies the delegate that the specified item is about to be displayed by
// the collection view.
//
// collectionView: The collection view that is adding the item.
//
// item: The item being added.
//
// indexPath: The index path of the item.
//
// # Discussion
//
// The collection view calls this method before adding new items to its
// content. You can use this method to track the addition of items and perform
// related tasks.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:willDisplay:forRepresentedObjectAt:)
func (o NSCollectionViewDelegateObject) CollectionViewWillDisplayItemForRepresentedObjectAtIndexPath(collectionView INSCollectionView, item INSCollectionViewItem, indexPath foundation.NSIndexPath) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:willDisplayItem:forRepresentedObjectAtIndexPath:"), collectionView, item, indexPath)
}

// Notifies the delegate that the specified item was removed from the
// collection view.
//
// collectionView: The collection view that removed the item.
//
// item: The item that was removed.
//
// indexPath: The index path of the item.
//
// # Discussion
//
// The collection view calls this method after removing an item from its
// content. You can use this method to track the removal of items and perform
// related tasks.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:didEndDisplaying:forRepresentedObjectAt:)
func (o NSCollectionViewDelegateObject) CollectionViewDidEndDisplayingItemForRepresentedObjectAtIndexPath(collectionView INSCollectionView, item INSCollectionViewItem, indexPath foundation.NSIndexPath) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:didEndDisplayingItem:forRepresentedObjectAtIndexPath:"), collectionView, item, indexPath)
}

// Notifies the delegate that the specified supplementary view is about to be
// displayed by the collection view.
//
// collectionView: The collection view that is adding the supplementary view.
//
// view: The supplementary view being added.
//
// elementKind: The type of the supplementary view. Layouts are responsible for defining
// the types of supplementary views they support.
//
// indexPath: The index path associated with the supplementary view.
//
// # Discussion
//
// The collection view calls this method before adding new supplementary views
// to its content. You can use this method to track the addition of those
// views and perform related tasks.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:willDisplaySupplementaryView:forElementKind:at:)
func (o NSCollectionViewDelegateObject) CollectionViewWillDisplaySupplementaryViewForElementKindAtIndexPath(collectionView INSCollectionView, view INSView, elementKind NSCollectionViewSupplementaryElementKind, indexPath foundation.NSIndexPath) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:willDisplaySupplementaryView:forElementKind:atIndexPath:"), collectionView, view, objc.String(string(elementKind)), indexPath)
}

// Notifies the delegate that the specified supplementary view was removed
// from the collection view.
//
// collectionView: The collection view that removed the view.
//
// view: The supplementary view that was removed.
//
// elementKind: The type of the supplementary view. Layouts are responsible for defining
// the types of supplementary views they support.
//
// indexPath: The index path associated with the supplementary view.
//
// # Discussion
//
// The collection view calls this method after removing a supplementary view
// from its content. You can use this method to track the removal of views and
// perform related tasks.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:didEndDisplayingSupplementaryView:forElementOfKind:at:)
func (o NSCollectionViewDelegateObject) CollectionViewDidEndDisplayingSupplementaryViewForElementOfKindAtIndexPath(collectionView INSCollectionView, view INSView, elementKind NSCollectionViewSupplementaryElementKind, indexPath foundation.NSIndexPath) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:didEndDisplayingSupplementaryView:forElementOfKind:atIndexPath:"), collectionView, view, objc.String(string(elementKind)), indexPath)
}

// Returns the transition layout object to use when performing an animated
// change between different layouts.
//
// collectionView: The collection view whose layout object is changing.
//
// fromLayout: The current layout object of the collection view. This is the starting
// point for the transition.
//
// toLayout: The new layout for the collection view.
//
// # Return Value
//
// The collection view transition layout object to use to perform the
// transition.
//
// # Discussion
//
// When changing layouts for a collection view, you can use this method to
// customize the transition layout object used to make the change. A
// transition layout object lets you customize the behavior of collection view
// elements when transitioning from one layout to the next. Normally,
// transitioning between layouts causes the assorted items and views to
// animate from their current locations directly to their new locations. By
// returning a custom transition object, you could have those elements follow
// a nonlinear path, use a different timing algorithm, or move items in
// response to touch events.
//
// If you do not implement this method in your delegate object, the collection
// view uses a standard [UICollectionViewTransitionLayout] object for the
// transition.
//
// # Special Considerations
//
// In OS X 10.11, this method is never called by the collection view.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:transitionLayoutForOldLayout:newLayout:)
//
// [UICollectionViewTransitionLayout]: https://developer.apple.com/documentation/UIKit/UICollectionViewTransitionLayout
func (o NSCollectionViewDelegateObject) CollectionViewTransitionLayoutForOldLayoutNewLayout(collectionView INSCollectionView, fromLayout INSCollectionViewLayout, toLayout INSCollectionViewLayout) INSCollectionViewTransitionLayout {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("collectionView:transitionLayoutForOldLayout:newLayout:"), collectionView, fromLayout, toLayout)
	return NSCollectionViewTransitionLayoutFromID(rv)
}

// Returns a Boolean indicating whether a drag operation involving the
// specified items can begin.
//
// collectionView: The collection view making the request.
//
// indexPaths: The index paths of the items about to be dragged.
//
// event: The mouse-down event that began the drag operation.
//
// # Return Value
//
// true if the drag operation can begin or false if it cannot.
//
// # Discussion
//
// If you do not implement this method and your collection view has only one
// section, the collection view calls the legacy
// [CollectionViewCanDragItemsAtIndexesWithEvent] method. If you do not
// implement either method, the collection view assumes a return value of
// true.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:canDragItemsAt:with:)-49wix
func (o NSCollectionViewDelegateObject) CollectionViewCanDragItemsAtIndexPathsWithEvent(collectionView INSCollectionView, indexPaths foundation.INSSet, event INSEvent) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("collectionView:canDragItemsAtIndexPaths:withEvent:"), collectionView, indexPaths, event)
	return rv
}

// Provides the pasteboard writer for the item at the specified index path.
//
// collectionView: The collection view making the request.
//
// indexPath: The index path of the item requiring a pasteboard writer.
//
// # Return Value
//
// The pasteboard writer object to use for managing the item data. Return
// `nil` to prevent the collection view from dragging the item.
//
// # Discussion
//
// You must implement this method or the
// [CollectionViewWriteItemsAtIndexesToPasteboard] method to support drag
// operations. The collection view calls this method in preference over the
// [CollectionViewWriteItemsAtIndexesToPasteboard] method if both are
// implemented. If your app supports multi-image drag and drop, you must
// implement this method.
//
// The collection view calls this method for each item involved in the drag
// operation after it has determined that a drag should begin but before the
// drag operation has started. Your implementation of this method should
// create and return the pasteboard writer—an object conforming to the
// [NSPasteboardWriting] protocol—to use for providing the item’s data.
// Using the object you provide, the collection view creates an
// [NSDraggingItem] object for you and configures its
// [NSDraggingItem.DraggingFrame] and [NSDraggingItem.ImageComponents]
// properties for you using information from the item at the specified index
// path.
//
// If you implement this method, the collection view does not call the
// [CollectionViewDraggingImageForItemsAtIndexesWithEventOffset] of your
// delegate or the
// [NSCollectionView.DraggingImageForItemsAtIndexesWithEventOffset] method of
// [NSCollectionView].
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:pasteboardWriterForItemAt:)-5eyyl
func (o NSCollectionViewDelegateObject) CollectionViewPasteboardWriterForItemAtIndexPath(collectionView INSCollectionView, indexPath foundation.NSIndexPath) NSPasteboardWriting {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("collectionView:pasteboardWriterForItemAtIndexPath:"), collectionView, indexPath)
	return NSPasteboardWritingObjectFromID(rv)
}

// Places the data for the drag operation on the pasteboard.
//
// collectionView: The collection view making the request.
//
// indexPaths: The index paths of the items being dragged.
//
// pasteboard: The pasteboard on which to place the drag data.
//
// # Return Value
//
// true if the drag operation can continue or false if you want to refuse the
// drag.
//
// # Discussion
//
// You must implement this method or the
// [CollectionViewPasteboardWriterForItemAtIndex] method to support drag
// operations. The collection view calls the
// [CollectionViewPasteboardWriterForItemAtIndex] method in preference to this
// one if both are implemented. If your app supports multi-image drag and
// drop, you must implement the [CollectionViewPasteboardWriterForItemAtIndex]
// method.
//
// The collection view calls this method after it has determined that a drag
// should begin but before the drag operation has started. Your implementation
// of this method should do the following:
//
// - Declare the pasteboard types you support using the
// [NSPasteboard.DeclareTypesOwner] method of the provided `pasteboard`
// object. - Write data to the pasteboard for each type you declare. - Return
// true from this method.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:writeItemsAt:to:)-23ozm
func (o NSCollectionViewDelegateObject) CollectionViewWriteItemsAtIndexPathsToPasteboard(collectionView INSCollectionView, indexPaths foundation.INSSet, pasteboard INSPasteboard) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("collectionView:writeItemsAtIndexPaths:toPasteboard:"), collectionView, indexPaths, pasteboard)
	return rv
}

// Returns the names of the promised files that you created for a drag
// operation.
//
// collectionView: The collection view asking you to provide the list of filenames.
//
// dropURL: The URL at which to create the promised files.
//
// indexPaths: The index paths of the dragged items.
//
// # Return Value
//
// An array of strings containing the filenames you created, or intend to
// create, at the specified URL.
//
// # Discussion
//
// At the start of a drag operation, your app must provide the data that
// constitutes the items being dragged. If you specify a file promise, instead
// of the data itself, use this method to specify the names of the files you
// promised. If the files already exist, move them to the directory specified
// by the `dropURL` parameter. If you must create the files first, use this
// method to specify the names of the files you intend to provide and begin
// creating those files asynchronously on a background thread.
//
// The filenames you return are made available from the
// [NamesOfPromisedFilesDroppedAtDestination] method of the [NSDraggingInfo]
// object passed around during the drag operation.
//
// For more information about how to use file promises when dragging content,
// see [Drag and Drop Programming Topics].
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:namesOfPromisedFilesDroppedAtDestination:forDraggedItemsAt:)-6yag4
//
// [Drag and Drop Programming Topics]: https://developer.apple.com/library/archive/documentation/Cocoa/Conceptual/DragandDrop/DragandDrop.html#//apple_ref/doc/uid/10000069i
func (o NSCollectionViewDelegateObject) CollectionViewNamesOfPromisedFilesDroppedAtDestinationForDraggedItemsAtIndexPaths(collectionView INSCollectionView, dropURL foundation.NSURL, indexPaths foundation.INSSet) []string {
	rv := objc.Send[[]objc.ID](o.ID, objc.Sel("collectionView:namesOfPromisedFilesDroppedAtDestination:forDraggedItemsAtIndexPaths:"), collectionView, dropURL, indexPaths)
	return objc.ConvertSliceToStrings(rv)
}

// Creates and returns a drag image to represent the specified items during a
// drag.
//
// collectionView: The collection view making the request.
//
// indexPaths: The index paths of the items being dragged.
//
// event: The mouse-down event that began the drag operation. You can use the mouse
// location when determining what value to return in the `dragImageOffset`
// parameter.
//
// dragImageOffset: The offset value to use when positioning the image. On input, the point is
// [NSZeroPoint], which centers the returned image under the mouse. Your
// method can return a different point that repositions the drag image by the
// specified offset values.
//
// # Return Value
//
// The image to use for the dragged items.
//
// # Discussion
//
// Your implementation of this method should create an appropriate image to
// use during the drag operation. The collection view places the center of
// your image at the current mouse location. Update the value in the
// `dragImageOffset` parameter to shift the position of your image by the
// specified amount.
//
// If you do not implement this method, the collection view uses the drag
// image returned by the
// [NSCollectionView.DraggingImageForItemsAtIndexesWithEventOffset] method
// instead.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:draggingImageForItemsAt:with:offset:)-898js
//
// [NSZeroPoint]: https://developer.apple.com/documentation/Foundation/NSZeroPoint
func (o NSCollectionViewDelegateObject) CollectionViewDraggingImageForItemsAtIndexPathsWithEventOffset(collectionView INSCollectionView, indexPaths foundation.INSSet, event INSEvent, dragImageOffset foundation.NSPointPointer) INSImage {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("collectionView:draggingImageForItemsAtIndexPaths:withEvent:offset:"), collectionView, indexPaths, event, dragImageOffset)
	return NSImageFromID(rv)
}

// Notifies your delegate that a drag session is about to begin.
//
// collectionView: The collection view notifying your delegate object.
//
// session: The dragging session that is about to begin.
//
// screenPoint: The starting point (in screen coordinates) for the drag operation.
//
// indexPaths: The index paths of the items being dragged.
//
// # Discussion
//
// You can use this method to modify the dragging session or to perform other
// tasks related to the beginning of a drag session.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:draggingSession:willBeginAt:forItemsAt:)-68x2y
func (o NSCollectionViewDelegateObject) CollectionViewDraggingSessionWillBeginAtPointForItemsAtIndexPaths(collectionView INSCollectionView, session INSDraggingSession, screenPoint corefoundation.CGPoint, indexPaths foundation.INSSet) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:draggingSession:willBeginAtPoint:forItemsAtIndexPaths:"), collectionView, session, screenPoint, indexPaths)
}

// Notifies your delegate that a drag session ended.
//
// collectionView: The collection view notifying your delegate object.
//
// session: The dragging session that ended.
//
// screenPoint: The end point (in screen coordinates) for the drag operation.
//
// operation: The operation that was performed. Use this value to determine how the
// operation ended. For example, for content that was dragged to the trash,
// the operation type would be [NSDragOperationDelete].
//
// # Discussion
//
// You can use this method to perform tasks related to the ending of a drag
// session.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:draggingSession:endedAt:dragOperation:)
func (o NSCollectionViewDelegateObject) CollectionViewDraggingSessionEndedAtPointDragOperation(collectionView INSCollectionView, session INSDraggingSession, screenPoint corefoundation.CGPoint, operation NSDragOperation) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:draggingSession:endedAtPoint:dragOperation:"), collectionView, session, screenPoint, operation)
}

// Asks your delegate to update the dragging items during a drag operation.
//
// collectionView: The collection view asking you to update the dragging items.
//
// draggingInfo: The current information for the drag operation. Use this object to iterate
// over the dragging items.
//
// # Discussion
//
// You can use this method to update the current drag items while a drag is in
// progress. Updating the drag items is optional, but you might use this
// method to change the image for an item. For example, you might change the
// image when the mouse hovers over a particular part of the collection view.
// Use the
// [EnumerateDraggingItemsWithOptionsForViewClassesSearchOptionsUsingBlock]
// method of the `draggingInfo` parameter to iterate over the drag items and
// update them as appropriate.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:updateDraggingItemsForDrag:)
func (o NSCollectionViewDelegateObject) CollectionViewUpdateDraggingItemsForDrag(collectionView INSCollectionView, draggingInfo NSDraggingInfo) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:updateDraggingItemsForDrag:"), collectionView, draggingInfo)
}

// Validates whether a drop operation is possible at the specified location.
//
// collectionView: The collection view asking you to validate the drop operation.
//
// draggingInfo: The information about the drag operation.
//
// proposedDropIndexPath: The index path at which the drop would occur. This parameter is passed
// by-reference and can be modified to change the proposed index path.
//
// proposedDropOperation: The type of drop operation being proposed. This parameter is passed
// by-reference and can be modified to change the drop operation type.
//
// # Return Value
//
// A value that indicates which dragging operation to perform. Return
// [NSDragOperationNone] to disallow a drop at the proposed location.
//
// # Discussion
//
// Although implementation of this method is optional, you must implement it
// to support drops onto the associated collection view. You must also call
// the collection view’s [NSView.RegisterForDraggedTypes] method to register
// the types of drops it supports. If you do not perform both of these
// actions, the collection view does not accept drops.
//
// When an interactive drag operation occurs, the collection view calls this
// method to determine whether the current mouse location is a valid place to
// drop the content. This method may be called many times during the course of
// the drag operation. Your implementation should look at the proposed
// location and return a constant that reflects how the drop would be handled.
//
// While validating the drop location, you can suggest a better drop location
// by updating the values in the `proposedDropIndexPath` and
// `proposedDropOperation` parameters. For example, you might suggest dropping
// the content before the specified item instead of on it. The collection view
// sets the `proposedDropOperation` parameter to [NSCollectionViewDropOn] when
// the mouse is closer to the middle of an item than to its edges; otherwise,
// it sets the parameter to [NSCollectionViewDropBefore].
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:validateDrop:proposedIndexPath:dropOperation:)
func (o NSCollectionViewDelegateObject) CollectionViewValidateDropProposedIndexPathDropOperation(collectionView INSCollectionView, draggingInfo NSDraggingInfo, proposedDropIndexPath *foundation.NSIndexPath, proposedDropOperation *NSCollectionViewDropOperation) NSDragOperation {
	rv := objc.Send[NSDragOperation](o.ID, objc.Sel("collectionView:validateDrop:proposedIndexPath:dropOperation:"), collectionView, draggingInfo, unsafe.Pointer(proposedDropIndexPath), unsafe.Pointer(proposedDropOperation))
	return rv
}

// Incorporates the dropped content into the collection view.
//
// collectionView: The collection view receiving the dropped content.
//
// draggingInfo: The information about the drag operation.
//
// indexPath: The index path at which the drop occurred. Use this location as the
// insertion point for the content.
//
// dropOperation: The type of drop operation to perform.
//
// # Return Value
//
// true if the drop operation should be accepted or false if it should be
// rejected.
//
// # Discussion
//
// The collection view calls this method when the user releases the mouse
// button while it is over a valid drop target. This method is called after
// the [CollectionViewValidateDropProposedIndexPathDropOperation] method
// validates that dropping the content at the specified location is possible.
// You must implement this method to accept the dropped content and
// incorporate it into the collection view.
//
// In your implementation, use the information in the `draggingInfo` parameter
// to retrieve the data, update your data source object, and insert the
// appropriate items into the collection view. The dropped data is stored in
// the [DraggingPasteboard] property of the dragging information object.
//
// If the [AnimatesToDestination] property of the dragging information is
// true, update the image and frame for each dragged item to its new location
// in the collection view. You can enumerate the list of dragged items using
// the
// [EnumerateDraggingItemsWithOptionsForViewClassesSearchOptionsUsingBlock]
// method of the dragging information object.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:acceptDrop:indexPath:dropOperation:)
func (o NSCollectionViewDelegateObject) CollectionViewAcceptDropIndexPathDropOperation(collectionView INSCollectionView, draggingInfo NSDraggingInfo, indexPath foundation.NSIndexPath, dropOperation NSCollectionViewDropOperation) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("collectionView:acceptDrop:indexPath:dropOperation:"), collectionView, draggingInfo, indexPath, dropOperation)
	return rv
}

// Returns a Boolean indicating whether the collection view can begin dragging
// the specified items.
//
// collectionView: The collection view containing the items to be dragged.
//
// indexes: The indexes of the items to be dragged.
//
// event: The mouse event that initiated the drag action.
//
// # Return Value
//
// true if the collection view can begin the drag operation for the specified
// items or false if it cannot.
//
// # Discussion
//
// Implement this method when you want selective control over the initiation
// of drag operations. In your implementation, use the provided information to
// determine whether the drag operation should occur and return the
// appropriate return value. For example, you might return false if your
// interface does not allow the user to drag the specified items.
//
// If you do not implement this method in your delegate object, the collection
// view assumes a return value of true and begins the drag operation.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:canDragItemsAt:with:)-39rjh
func (o NSCollectionViewDelegateObject) CollectionViewCanDragItemsAtIndexesWithEvent(collectionView INSCollectionView, indexes foundation.NSIndexSet, event INSEvent) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("collectionView:canDragItemsAtIndexes:withEvent:"), collectionView, indexes, event)
	return rv
}

// Provides the pasteboard writer for the item at the specified index
//
// collectionView: The collection view making the request.
//
// index: The index of the item requiring a pasteboard writer.
//
// # Return Value
//
// The pasteboard writer object to use for managing the item data. Return
// `nil` to prevent the collection view from dragging the item.
//
// # Discussion
//
// The collection view calls this method for each item involved in the drag
// operation after it has determined that a drag should begin but before the
// drag operation has started. Your implementation of this method should
// create and return the pasteboard writer—an object conforming to the
// [NSPasteboardWriting] protocol—to use for providing the item’s data.
// Using the object you provide, the collection view creates an
// [NSDraggingItem] object for you and configures its
// [NSDraggingItem.DraggingFrame] and [NSDraggingItem.ImageComponents]
// properties for you using information from the item at the specified index
// path.
//
// If you implement this method, the collection view does not call the
// [CollectionViewDraggingImageForItemsAtIndexesWithEventOffset] of your
// delegate or the
// [NSCollectionView.DraggingImageForItemsAtIndexesWithEventOffset] method of
// [NSCollectionView].
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:pasteboardWriterForItemAt:)-7ldvs
func (o NSCollectionViewDelegateObject) CollectionViewPasteboardWriterForItemAtIndex(collectionView INSCollectionView, index uint) NSPasteboardWriting {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("collectionView:pasteboardWriterForItemAtIndex:"), collectionView, index)
	return NSPasteboardWritingObjectFromID(rv)
}

// Invoked after it has been determined that a drag should begin, but before
// the drag has been started.
//
// collectionView: The collection view that send the message.
//
// indexes: The indexes of the items to write to the pasteboard.
//
// pasteboard: The pasteboard containing the content from the dragged items.
//
// # Return Value
//
// true to begin the drag, otherwise false.
//
// # Discussion
//
// To start the drag, you must first declare the pasteboard types that are
// supported by sending `pasteboard` a [NSPasteboard.DeclareTypesOwner]
// method. You then place the data for the items at the specified indexes on
// `pasteboard`, and return true from the method.
//
// The drag image and other drag related information will be set up and
// provided by the view once this call returns true.
//
// You need to implement this method for your collection view to be a drag
// source.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:writeItemsAt:to:)-a1lk
func (o NSCollectionViewDelegateObject) CollectionViewWriteItemsAtIndexesToPasteboard(collectionView INSCollectionView, indexes foundation.NSIndexSet, pasteboard INSPasteboard) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("collectionView:writeItemsAtIndexes:toPasteboard:"), collectionView, indexes, pasteboard)
	return rv
}

// Invoked to return an array of filenames that the receiver promises to
// create.
//
// collectionView: The collection view that send the message.
//
// dropURL: The drop location where the files are created.
//
// indexes: The indexes of the dragging items.
//
// # Return Value
//
// An array of filenames (not full paths) for the created files that the
// receiver promises to create.
//
// # Discussion
//
// The delegate can support file promise drags by adding
// NSFilesPromisePboardType to the pasteboard in
// [CollectionViewWriteItemsAtIndexesToPasteboard].
//
// For more information on file promise dragging, see documentation for the
// NSDraggingSource protocol and [NamesOfPromisedFilesDroppedAtDestination].
//
// You do not need to implement this delegate method for your collection view
// to be a drag source.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:namesOfPromisedFilesDroppedAtDestination:forDraggedItemsAt:)-wwec
func (o NSCollectionViewDelegateObject) CollectionViewNamesOfPromisedFilesDroppedAtDestinationForDraggedItemsAtIndexes(collectionView INSCollectionView, dropURL foundation.NSURL, indexes foundation.NSIndexSet) []string {
	rv := objc.Send[[]objc.ID](o.ID, objc.Sel("collectionView:namesOfPromisedFilesDroppedAtDestination:forDraggedItemsAtIndexes:"), collectionView, dropURL, indexes)
	return objc.ConvertSliceToStrings(rv)
}

// Creates and returns a drag image to represent the specified items during a
// drag.
//
// collectionView: The collection view making the request.
//
// indexes: The indexes of the items being dragged.
//
// event: The mouse-down event that initiated the drag.
//
// dragImageOffset: An in/out parameter that is initially set to [NSZeroPoint], which causes
// the image to be centered under the mouse. The value can be modified to
// reposition the returned image.
//
// # Return Value
//
// The image to use for the dragged items.
//
// # Discussion
//
// If the delegate does not implement this method, the collection view uses
// the image returned by
// [NSCollectionView.DraggingImageForItemsAtIndexesWithEventOffset].
//
// You do not need to implement this method for your collection view to be a
// drag source.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:draggingImageForItemsAt:with:offset:)-4yvk5
//
// [NSZeroPoint]: https://developer.apple.com/documentation/Foundation/NSZeroPoint
func (o NSCollectionViewDelegateObject) CollectionViewDraggingImageForItemsAtIndexesWithEventOffset(collectionView INSCollectionView, indexes foundation.NSIndexSet, event INSEvent, dragImageOffset foundation.NSPointPointer) INSImage {
	rv := objc.Send[objc.ID](o.ID, objc.Sel("collectionView:draggingImageForItemsAtIndexes:withEvent:offset:"), collectionView, indexes, event, dragImageOffset)
	return NSImageFromID(rv)
}

// Notifies your delegate that a drag session is about to begin.
//
// collectionView: The collection view notifying your delegate object.
//
// session: The dragging session that is about to begin.
//
// screenPoint: The starting point (in screen coordinates) for the drag operation.
//
// indexes: The indexes of the items being dragged.
//
// # Discussion
//
// You can use this method to modify the dragging session or to perform other
// tasks related to the beginning of a drag session.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:draggingSession:willBeginAt:forItemsAt:)-cpuq
func (o NSCollectionViewDelegateObject) CollectionViewDraggingSessionWillBeginAtPointForItemsAtIndexes(collectionView INSCollectionView, session INSDraggingSession, screenPoint corefoundation.CGPoint, indexes foundation.NSIndexSet) {
	objc.Send[struct{}](o.ID, objc.Sel("collectionView:draggingSession:willBeginAtPoint:forItemsAtIndexes:"), collectionView, session, screenPoint, indexes)
}

// Validates the specified location to see if it is a valid drop target.
//
// collectionView: The collection view that send the message.
//
// draggingInfo: An object containing details about this dragging operation.
//
// proposedDropIndex: The proposed drop index. This parameter is passed by-reference and can be
// modified retarget the drop operation.
//
// proposedDropOperation: The proposed drop operation. This parameter is passed by-reference and can
// be modified to change the drop operation.
//
// # Return Value
//
// A value that indicates which dragging operation to perform. Return
// [NSDragOperationNone] to disallow the drop.
//
// # Discussion
//
// Based on the mouse position, the collection view will suggest a proposed
// index and drop operation. These values are in/out parameters and can be
// changed by the delegate to retarget the drop operation.
//
// The collection view will propose [NSCollectionViewDropOn] when the dragging
// location is closer to the middle of the item than either of its edges.
// Otherwise, it will propose [NSCollectionViewDropBefore]. You may override
// this default behavior by changing `proposedDropOperation` or
// `proposedDropIndex`.
//
// To receive drag messages, you must first send
// [NSView.RegisterForDraggedTypes] to the collection view with the drag types
// you want to support.
//
// You must implement this method for your collection view to be a drag
// destination.
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:validateDrop:proposedIndex:dropOperation:)
func (o NSCollectionViewDelegateObject) CollectionViewValidateDropProposedIndexDropOperation(collectionView INSCollectionView, draggingInfo NSDraggingInfo, proposedDropIndex *int, proposedDropOperation *NSCollectionViewDropOperation) NSDragOperation {
	rv := objc.Send[NSDragOperation](o.ID, objc.Sel("collectionView:validateDrop:proposedIndex:dropOperation:"), collectionView, draggingInfo, proposedDropIndex, unsafe.Pointer(proposedDropOperation))
	return rv
}

// Invoked when the mouse is released over a collection view that previously
// allowed a drop.
//
// collectionView: The collection view that send the message.
//
// draggingInfo: An object that contains more information about this dragging operation.
//
// index: The index of the proposed drop item.
//
// dropOperation: The type of dragging operation.
//
// # Return Value
//
// true if the drop operation should be accepted, otherwise false.
//
// # Discussion
//
// This method is called when the mouse is released over a collection view
// that previously decided to allow a drop via the
// [CollectionViewValidateDropProposedIndexDropOperation] method. At this
// time, the delegate should incorporate the data from the dragging pasteboard
// and update the collection view’s contents.
//
// You must implement this method for your collection view to be a drag
// destination
//
// See: https://developer.apple.com/documentation/AppKit/NSCollectionViewDelegate/collectionView(_:acceptDrop:index:dropOperation:)
func (o NSCollectionViewDelegateObject) CollectionViewAcceptDropIndexDropOperation(collectionView INSCollectionView, draggingInfo NSDraggingInfo, index int, dropOperation NSCollectionViewDropOperation) bool {
	rv := objc.Send[bool](o.ID, objc.Sel("collectionView:acceptDrop:index:dropOperation:"), collectionView, draggingInfo, index, dropOperation)
	return rv
}

// NSCollectionViewDelegateConfig holds optional typed callbacks for [NSCollectionViewDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nscollectionviewdelegate
type NSCollectionViewDelegateConfig struct {

	// Handling Layout Changes
	// TransitionLayoutForOldLayoutNewLayout — Returns the transition layout object to use when performing an animated change between different layouts.
	TransitionLayoutForOldLayoutNewLayout func(collectionView NSCollectionView, fromLayout NSCollectionViewLayout, toLayout NSCollectionViewLayout) NSCollectionViewTransitionLayout

	// Other Methods
	// ShouldSelectItemsAtIndexPaths — Asks the delegate to approve the pending selection of items.
	ShouldSelectItemsAtIndexPaths func(collectionView NSCollectionView, indexPaths foundation.INSSet) foundation.INSSet
	// DidSelectItemsAtIndexPaths — Notifies the delegate object that one or more items were selected.
	DidSelectItemsAtIndexPaths func(collectionView NSCollectionView, indexPaths foundation.INSSet)
	// ShouldDeselectItemsAtIndexPaths — Asks the delegate object to approve the pending deselection of items.
	ShouldDeselectItemsAtIndexPaths func(collectionView NSCollectionView, indexPaths foundation.INSSet) foundation.INSSet
	// DidDeselectItemsAtIndexPaths — Notifies the delegate object that one or more items were deselected.
	DidDeselectItemsAtIndexPaths func(collectionView NSCollectionView, indexPaths foundation.INSSet)
	// ShouldChangeItemsAtIndexPathsToHighlightState — Asks the delegate to approve the pending highlighting of the specified items.
	ShouldChangeItemsAtIndexPathsToHighlightState func(collectionView NSCollectionView, indexPaths foundation.INSSet, highlightState NSCollectionViewItemHighlightState) foundation.INSSet
	// DidChangeItemsAtIndexPathsToHighlightState — Notifies the delegate that the highlight state of the specified items changed.
	DidChangeItemsAtIndexPathsToHighlightState func(collectionView NSCollectionView, indexPaths foundation.INSSet, highlightState NSCollectionViewItemHighlightState)
	// WillDisplayItemForRepresentedObjectAtIndexPath — Notifies the delegate that the specified item is about to be displayed by the collection view.
	WillDisplayItemForRepresentedObjectAtIndexPath func(collectionView NSCollectionView, item NSCollectionViewItem, indexPath foundation.NSIndexPath)
	// DidEndDisplayingItemForRepresentedObjectAtIndexPath — Notifies the delegate that the specified item was removed from the collection view.
	DidEndDisplayingItemForRepresentedObjectAtIndexPath func(collectionView NSCollectionView, item NSCollectionViewItem, indexPath foundation.NSIndexPath)
	// WillDisplaySupplementaryViewForElementKindAtIndexPath — Notifies the delegate that the specified supplementary view is about to be displayed by the collection view.
	WillDisplaySupplementaryViewForElementKindAtIndexPath func(collectionView NSCollectionView, view NSView, elementKind NSCollectionViewSupplementaryElementKind, indexPath foundation.NSIndexPath)
	// DidEndDisplayingSupplementaryViewForElementOfKindAtIndexPath — Notifies the delegate that the specified supplementary view was removed from the collection view.
	DidEndDisplayingSupplementaryViewForElementOfKindAtIndexPath func(collectionView NSCollectionView, view NSView, elementKind NSCollectionViewSupplementaryElementKind, indexPath foundation.NSIndexPath)
	// CanDragItemsAtIndexPathsWithEvent — Returns a Boolean indicating whether a drag operation involving the specified items can begin.
	CanDragItemsAtIndexPathsWithEvent func(collectionView NSCollectionView, indexPaths foundation.INSSet, event NSEvent) bool
	// WriteItemsAtIndexPathsToPasteboard — Places the data for the drag operation on the pasteboard.
	WriteItemsAtIndexPathsToPasteboard func(collectionView NSCollectionView, indexPaths foundation.INSSet, pasteboard NSPasteboard) bool
	// DraggingImageForItemsAtIndexPathsWithEventOffset — Creates and returns a drag image to represent the specified items during a drag.
	DraggingImageForItemsAtIndexPathsWithEventOffset func(collectionView NSCollectionView, indexPaths foundation.INSSet, event NSEvent, dragImageOffset foundation.NSPointPointer) NSImage
	// CanDragItemsAtIndexesWithEvent — Returns a Boolean indicating whether the collection view can begin dragging the specified items.
	CanDragItemsAtIndexesWithEvent func(collectionView NSCollectionView, indexes foundation.NSIndexSet, event NSEvent) bool
	// WriteItemsAtIndexesToPasteboard — Invoked after it has been determined that a drag should begin, but before the drag has been started.
	WriteItemsAtIndexesToPasteboard func(collectionView NSCollectionView, indexes foundation.NSIndexSet, pasteboard NSPasteboard) bool
	// DraggingImageForItemsAtIndexesWithEventOffset — Creates and returns a drag image to represent the specified items during a drag.
	DraggingImageForItemsAtIndexesWithEventOffset func(collectionView NSCollectionView, indexes foundation.NSIndexSet, event NSEvent, dragImageOffset foundation.NSPointPointer) NSImage
}

// NewNSCollectionViewDelegate creates an Objective-C object implementing the [NSCollectionViewDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSCollectionViewDelegateObject] satisfies the [NSCollectionViewDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nscollectionviewdelegate
func NewNSCollectionViewDelegate(config NSCollectionViewDelegateConfig) NSCollectionViewDelegateObject {
	instance, err := delegateClassNSCollectionViewDelegate.New(&config, []bool{
		config.ShouldSelectItemsAtIndexPaths != nil,
		config.DidSelectItemsAtIndexPaths != nil,
		config.ShouldDeselectItemsAtIndexPaths != nil,
		config.DidDeselectItemsAtIndexPaths != nil,
		config.ShouldChangeItemsAtIndexPathsToHighlightState != nil,
		config.DidChangeItemsAtIndexPathsToHighlightState != nil,
		config.WillDisplayItemForRepresentedObjectAtIndexPath != nil,
		config.DidEndDisplayingItemForRepresentedObjectAtIndexPath != nil,
		config.WillDisplaySupplementaryViewForElementKindAtIndexPath != nil,
		config.DidEndDisplayingSupplementaryViewForElementOfKindAtIndexPath != nil,
		config.TransitionLayoutForOldLayoutNewLayout != nil,
		config.CanDragItemsAtIndexPathsWithEvent != nil,
		config.WriteItemsAtIndexPathsToPasteboard != nil,
		config.DraggingImageForItemsAtIndexPathsWithEventOffset != nil,
		config.CanDragItemsAtIndexesWithEvent != nil,
		config.WriteItemsAtIndexesToPasteboard != nil,
		config.DraggingImageForItemsAtIndexesWithEventOffset != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSCollectionViewDelegate: %v", err))
	}
	return NSCollectionViewDelegateObjectFromID(instance)
}

// delegateClassNSCollectionViewDelegate holds the Objective-C classes behind
// [NewNSCollectionViewDelegate]. Its methods are shared by every object and find the
// object's [NSCollectionViewDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSCollectionViewDelegate = objc.NewDelegateClass("NSCollectionViewDelegate",
	objc.DelegateMethod{
		Selector: "collectionView:shouldSelectItemsAtIndexPaths:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexPathsID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldSelectItemsAtIndexPaths == nil {
				return
			}
			fn := _delegateConfig.ShouldSelectItemsAtIndexPaths
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:shouldSelectItemsAtIndexPaths:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexPaths := foundation.NSSetFromID(indexPathsID)
			_delegateResult = fn(collectionView, indexPaths).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:didSelectItemsAtIndexPaths:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexPathsID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidSelectItemsAtIndexPaths == nil {
				return
			}
			fn := _delegateConfig.DidSelectItemsAtIndexPaths
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:didSelectItemsAtIndexPaths:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexPaths := foundation.NSSetFromID(indexPathsID)
			fn(collectionView, indexPaths)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:shouldDeselectItemsAtIndexPaths:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexPathsID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldDeselectItemsAtIndexPaths == nil {
				return
			}
			fn := _delegateConfig.ShouldDeselectItemsAtIndexPaths
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:shouldDeselectItemsAtIndexPaths:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexPaths := foundation.NSSetFromID(indexPathsID)
			_delegateResult = fn(collectionView, indexPaths).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:didDeselectItemsAtIndexPaths:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexPathsID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidDeselectItemsAtIndexPaths == nil {
				return
			}
			fn := _delegateConfig.DidDeselectItemsAtIndexPaths
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:didDeselectItemsAtIndexPaths:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexPaths := foundation.NSSetFromID(indexPathsID)
			fn(collectionView, indexPaths)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:shouldChangeItemsAtIndexPaths:toHighlightState:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexPathsID objc.ID, highlightState NSCollectionViewItemHighlightState) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.ShouldChangeItemsAtIndexPathsToHighlightState == nil {
				return
			}
			fn := _delegateConfig.ShouldChangeItemsAtIndexPathsToHighlightState
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:shouldChangeItemsAtIndexPaths:toHighlightState:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexPaths := foundation.NSSetFromID(indexPathsID)
			_delegateResult = fn(collectionView, indexPaths, highlightState).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:didChangeItemsAtIndexPaths:toHighlightState:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexPathsID objc.ID, highlightState NSCollectionViewItemHighlightState) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidChangeItemsAtIndexPathsToHighlightState == nil {
				return
			}
			fn := _delegateConfig.DidChangeItemsAtIndexPathsToHighlightState
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:didChangeItemsAtIndexPaths:toHighlightState:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexPaths := foundation.NSSetFromID(indexPathsID)
			fn(collectionView, indexPaths, highlightState)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:willDisplayItem:forRepresentedObjectAtIndexPath:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, itemID objc.ID, indexPathID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillDisplayItemForRepresentedObjectAtIndexPath == nil {
				return
			}
			fn := _delegateConfig.WillDisplayItemForRepresentedObjectAtIndexPath
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:willDisplayItem:forRepresentedObjectAtIndexPath:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			item := NSCollectionViewItemFromID(itemID)
			indexPath := foundation.NSIndexPathFromID(indexPathID)
			fn(collectionView, item, indexPath)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:didEndDisplayingItem:forRepresentedObjectAtIndexPath:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, itemID objc.ID, indexPathID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidEndDisplayingItemForRepresentedObjectAtIndexPath == nil {
				return
			}
			fn := _delegateConfig.DidEndDisplayingItemForRepresentedObjectAtIndexPath
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:didEndDisplayingItem:forRepresentedObjectAtIndexPath:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			item := NSCollectionViewItemFromID(itemID)
			indexPath := foundation.NSIndexPathFromID(indexPathID)
			fn(collectionView, item, indexPath)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:willDisplaySupplementaryView:forElementKind:atIndexPath:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, viewID objc.ID, elementKindID objc.ID, indexPathID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WillDisplaySupplementaryViewForElementKindAtIndexPath == nil {
				return
			}
			fn := _delegateConfig.WillDisplaySupplementaryViewForElementKindAtIndexPath
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:willDisplaySupplementaryView:forElementKind:atIndexPath:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			view := NSViewFromID(viewID)
			elementKind := NSCollectionViewSupplementaryElementKind(objc.GoString(objc.Send[*byte](elementKindID, objc.Sel("UTF8String"))))
			indexPath := foundation.NSIndexPathFromID(indexPathID)
			fn(collectionView, view, elementKind, indexPath)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:didEndDisplayingSupplementaryView:forElementOfKind:atIndexPath:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, viewID objc.ID, elementKindID objc.ID, indexPathID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DidEndDisplayingSupplementaryViewForElementOfKindAtIndexPath == nil {
				return
			}
			fn := _delegateConfig.DidEndDisplayingSupplementaryViewForElementOfKindAtIndexPath
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:didEndDisplayingSupplementaryView:forElementOfKind:atIndexPath:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			view := NSViewFromID(viewID)
			elementKind := NSCollectionViewSupplementaryElementKind(objc.GoString(objc.Send[*byte](elementKindID, objc.Sel("UTF8String"))))
			indexPath := foundation.NSIndexPathFromID(indexPathID)
			fn(collectionView, view, elementKind, indexPath)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:transitionLayoutForOldLayout:newLayout:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, fromLayoutID objc.ID, toLayoutID objc.ID) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.TransitionLayoutForOldLayoutNewLayout == nil {
				return
			}
			fn := _delegateConfig.TransitionLayoutForOldLayoutNewLayout
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:transitionLayoutForOldLayout:newLayout:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			fromLayout := NSCollectionViewLayoutFromID(fromLayoutID)
			toLayout := NSCollectionViewLayoutFromID(toLayoutID)
			_delegateResult = fn(collectionView, fromLayout, toLayout).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:canDragItemsAtIndexPaths:withEvent:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexPathsID objc.ID, eventID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CanDragItemsAtIndexPathsWithEvent == nil {
				return
			}
			fn := _delegateConfig.CanDragItemsAtIndexPathsWithEvent
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:canDragItemsAtIndexPaths:withEvent:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexPaths := foundation.NSSetFromID(indexPathsID)
			event := NSEventFromID(eventID)
			_delegateResult = fn(collectionView, indexPaths, event)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:writeItemsAtIndexPaths:toPasteboard:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexPathsID objc.ID, pasteboardID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WriteItemsAtIndexPathsToPasteboard == nil {
				return
			}
			fn := _delegateConfig.WriteItemsAtIndexPathsToPasteboard
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:writeItemsAtIndexPaths:toPasteboard:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexPaths := foundation.NSSetFromID(indexPathsID)
			pasteboard := NSPasteboardFromID(pasteboardID)
			_delegateResult = fn(collectionView, indexPaths, pasteboard)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:draggingImageForItemsAtIndexPaths:withEvent:offset:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexPathsID objc.ID, eventID objc.ID, dragImageOffset foundation.NSPointPointer) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DraggingImageForItemsAtIndexPathsWithEventOffset == nil {
				return
			}
			fn := _delegateConfig.DraggingImageForItemsAtIndexPathsWithEventOffset
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:draggingImageForItemsAtIndexPaths:withEvent:offset:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexPaths := foundation.NSSetFromID(indexPathsID)
			event := NSEventFromID(eventID)
			_delegateResult = fn(collectionView, indexPaths, event, dragImageOffset).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:canDragItemsAtIndexes:withEvent:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexesID objc.ID, eventID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.CanDragItemsAtIndexesWithEvent == nil {
				return
			}
			fn := _delegateConfig.CanDragItemsAtIndexesWithEvent
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:canDragItemsAtIndexes:withEvent:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexes := foundation.NSIndexSetFromID(indexesID)
			event := NSEventFromID(eventID)
			_delegateResult = fn(collectionView, indexes, event)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:writeItemsAtIndexes:toPasteboard:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexesID objc.ID, pasteboardID objc.ID) (_delegateResult bool) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.WriteItemsAtIndexesToPasteboard == nil {
				return
			}
			fn := _delegateConfig.WriteItemsAtIndexesToPasteboard
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:writeItemsAtIndexes:toPasteboard:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexes := foundation.NSIndexSetFromID(indexesID)
			pasteboard := NSPasteboardFromID(pasteboardID)
			_delegateResult = fn(collectionView, indexes, pasteboard)
			_delegateDone = true
			return _delegateResult
		},
	},
	objc.DelegateMethod{
		Selector: "collectionView:draggingImageForItemsAtIndexes:withEvent:offset:",
		Fn: func(self objc.ID, _cmd objc.SEL, collectionViewID objc.ID, indexesID objc.ID, eventID objc.ID, dragImageOffset foundation.NSPointPointer) (_delegateResult objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSCollectionViewDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.DraggingImageForItemsAtIndexesWithEventOffset == nil {
				return
			}
			fn := _delegateConfig.DraggingImageForItemsAtIndexesWithEventOffset
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSCollectionViewDelegate", "collectionView:draggingImageForItemsAtIndexes:withEvent:offset:")
				}
			}()
			collectionView := NSCollectionViewFromID(collectionViewID)
			indexes := foundation.NSIndexSetFromID(indexesID)
			event := NSEventFromID(eventID)
			_delegateResult = fn(collectionView, indexes, event, dragImageOffset).GetID()
			_delegateDone = true
			return _delegateResult
		},
	},
)
