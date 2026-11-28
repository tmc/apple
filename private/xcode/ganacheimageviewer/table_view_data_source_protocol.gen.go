// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSTableViewDataSource protocol.
type NSTableViewDataSource interface {
	objectivec.IObject

	// NumberOfRowsInTableView protocol.
	NumberOfRowsInTableView(view objectivec.IObject) int64

	// TableViewAcceptDropRowDropOperation protocol.
	TableViewAcceptDropRowDropOperation(view objectivec.IObject, drop objectivec.IObject, row int64, operation uint64) bool

	// TableViewDraggingSessionEndedAtPointOperation protocol.
	TableViewDraggingSessionEndedAtPointOperation(view objectivec.IObject, session objectivec.IObject, point corefoundation.CGPoint, operation uint64)

	// TableViewDraggingSessionWillBeginAtPointForRowIndexes protocol.
	TableViewDraggingSessionWillBeginAtPointForRowIndexes(view objectivec.IObject, session objectivec.IObject, point corefoundation.CGPoint, indexes objectivec.IObject)

	// TableViewNamesOfPromisedFilesDroppedAtDestinationForDraggedRowsWithIndexes protocol.
	TableViewNamesOfPromisedFilesDroppedAtDestinationForDraggedRowsWithIndexes(view objectivec.IObject, destination objectivec.IObject, indexes objectivec.IObject) objectivec.IObject

	// TableViewObjectValueForTableColumnRow protocol.
	TableViewObjectValueForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject

	// TableViewPasteboardWriterForRow protocol.
	TableViewPasteboardWriterForRow(view objectivec.IObject, row int64) objectivec.IObject

	// TableViewSetObjectValueForTableColumnRow protocol.
	TableViewSetObjectValueForTableColumnRow(view objectivec.IObject, value objectivec.IObject, column objectivec.IObject, row int64)

	// TableViewSortDescriptorsDidChange protocol.
	TableViewSortDescriptorsDidChange(view objectivec.IObject, change objectivec.IObject)

	// TableViewUpdateDraggingItemsForDrag protocol.
	TableViewUpdateDraggingItemsForDrag(view objectivec.IObject, drag objectivec.IObject)

	// TableViewValidateDropProposedRowProposedDropOperation protocol.
	TableViewValidateDropProposedRowProposedDropOperation(view objectivec.IObject, drop objectivec.IObject, row int64, operation uint64) uint64

	// TableViewWriteRowsWithIndexesToPasteboard protocol.
	TableViewWriteRowsWithIndexesToPasteboard(view objectivec.IObject, indexes objectivec.IObject, pasteboard objectivec.IObject) bool
}

// NSTableViewDataSourceObject wraps an existing Objective-C object that conforms to the NSTableViewDataSource protocol.
type NSTableViewDataSourceObject struct {
	objectivec.Object
}

func (o NSTableViewDataSourceObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSTableViewDataSourceObjectFromID constructs a [NSTableViewDataSourceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSTableViewDataSourceObjectFromID(id objc.ID) NSTableViewDataSourceObject {
	return NSTableViewDataSourceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSTableViewDataSourceObject) NumberOfRowsInTableView(view objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("numberOfRowsInTableView:"), view)
	return rv
}
func (o NSTableViewDataSourceObject) TableViewAcceptDropRowDropOperation(view objectivec.IObject, drop objectivec.IObject, row int64, operation uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:acceptDrop:row:dropOperation:"), view, drop, row, operation)
	return rv
}
func (o NSTableViewDataSourceObject) TableViewDraggingSessionEndedAtPointOperation(view objectivec.IObject, session objectivec.IObject, point corefoundation.CGPoint, operation uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:draggingSession:endedAtPoint:operation:"), view, session, point, operation)
}
func (o NSTableViewDataSourceObject) TableViewDraggingSessionWillBeginAtPointForRowIndexes(view objectivec.IObject, session objectivec.IObject, point corefoundation.CGPoint, indexes objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:draggingSession:willBeginAtPoint:forRowIndexes:"), view, session, point, indexes)
}
func (o NSTableViewDataSourceObject) TableViewNamesOfPromisedFilesDroppedAtDestinationForDraggedRowsWithIndexes(view objectivec.IObject, destination objectivec.IObject, indexes objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tableView:namesOfPromisedFilesDroppedAtDestination:forDraggedRowsWithIndexes:"), view, destination, indexes)
	return objectivec.Object{ID: rv}
}
func (o NSTableViewDataSourceObject) TableViewObjectValueForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tableView:objectValueForTableColumn:row:"), view, column, row)
	return objectivec.Object{ID: rv}
}
func (o NSTableViewDataSourceObject) TableViewPasteboardWriterForRow(view objectivec.IObject, row int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tableView:pasteboardWriterForRow:"), view, row)
	return objectivec.Object{ID: rv}
}
func (o NSTableViewDataSourceObject) TableViewSetObjectValueForTableColumnRow(view objectivec.IObject, value objectivec.IObject, column objectivec.IObject, row int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:setObjectValue:forTableColumn:row:"), view, value, column, row)
}
func (o NSTableViewDataSourceObject) TableViewSortDescriptorsDidChange(view objectivec.IObject, change objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:sortDescriptorsDidChange:"), view, change)
}
func (o NSTableViewDataSourceObject) TableViewUpdateDraggingItemsForDrag(view objectivec.IObject, drag objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:updateDraggingItemsForDrag:"), view, drag)
}
func (o NSTableViewDataSourceObject) TableViewValidateDropProposedRowProposedDropOperation(view objectivec.IObject, drop objectivec.IObject, row int64, operation uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("tableView:validateDrop:proposedRow:proposedDropOperation:"), view, drop, row, operation)
	return rv
}
func (o NSTableViewDataSourceObject) TableViewWriteRowsWithIndexesToPasteboard(view objectivec.IObject, indexes objectivec.IObject, pasteboard objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:writeRowsWithIndexes:toPasteboard:"), view, indexes, pasteboard)
	return rv
}
