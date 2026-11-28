// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSTableViewDelegate protocol.
type NSTableViewDelegate interface {
	objectivec.IObject

	// SelectionShouldChangeInTableView protocol.
	SelectionShouldChangeInTableView(view objectivec.IObject) bool

	// TableViewDataCellForTableColumnRow protocol.
	TableViewDataCellForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject

	// TableViewDidAddRowViewForRow protocol.
	TableViewDidAddRowViewForRow(view objectivec.IObject, view2 objectivec.IObject, row int64)

	// TableViewDidClickTableColumn protocol.
	TableViewDidClickTableColumn(view objectivec.IObject, column objectivec.IObject)

	// TableViewDidDragTableColumn protocol.
	TableViewDidDragTableColumn(view objectivec.IObject, column objectivec.IObject)

	// TableViewDidRemoveRowViewForRow protocol.
	TableViewDidRemoveRowViewForRow(view objectivec.IObject, view2 objectivec.IObject, row int64)

	// TableViewHeightOfRow protocol.
	TableViewHeightOfRow(view objectivec.IObject, row int64) float64

	// TableViewIsGroupRow protocol.
	TableViewIsGroupRow(view objectivec.IObject, row int64) bool

	// TableViewMouseDownInHeaderOfTableColumn protocol.
	TableViewMouseDownInHeaderOfTableColumn(view objectivec.IObject, column objectivec.IObject)

	// TableViewNextTypeSelectMatchFromRowToRowForString protocol.
	TableViewNextTypeSelectMatchFromRowToRowForString(view objectivec.IObject, row int64, row2 int64, string_ objectivec.IObject) int64

	// TableViewRowActionsForRowEdge protocol.
	TableViewRowActionsForRowEdge(view objectivec.IObject, row int64, edge int64) objectivec.IObject

	// TableViewRowViewForRow protocol.
	TableViewRowViewForRow(view objectivec.IObject, row int64) objectivec.IObject

	// TableViewSelectionIndexesForProposedSelection protocol.
	TableViewSelectionIndexesForProposedSelection(view objectivec.IObject, selection objectivec.IObject) objectivec.IObject

	// TableViewShouldEditTableColumnRow protocol.
	TableViewShouldEditTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) bool

	// TableViewShouldReorderColumnToColumn protocol.
	TableViewShouldReorderColumnToColumn(view objectivec.IObject, column int64, column2 int64) bool

	// TableViewShouldSelectRow protocol.
	TableViewShouldSelectRow(view objectivec.IObject, row int64) bool

	// TableViewShouldSelectTableColumn protocol.
	TableViewShouldSelectTableColumn(view objectivec.IObject, column objectivec.IObject) bool

	// TableViewShouldShowCellExpansionForTableColumnRow protocol.
	TableViewShouldShowCellExpansionForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) bool

	// TableViewShouldTrackCellForTableColumnRow protocol.
	TableViewShouldTrackCellForTableColumnRow(view objectivec.IObject, cell objectivec.IObject, column objectivec.IObject, row int64) bool

	// TableViewShouldTypeSelectForEventWithCurrentSearchString protocol.
	TableViewShouldTypeSelectForEventWithCurrentSearchString(view objectivec.IObject, event objectivec.IObject, string_ objectivec.IObject) bool

	// TableViewSizeToFitWidthOfColumn protocol.
	TableViewSizeToFitWidthOfColumn(view objectivec.IObject, column int64) float64

	// TableViewToolTipForCellRectTableColumnRowMouseLocation protocol.
	TableViewToolTipForCellRectTableColumnRowMouseLocation(view objectivec.IObject, cell objectivec.IObject, rect *corefoundation.CGRect, column objectivec.IObject, row int64, location corefoundation.CGPoint) objectivec.IObject

	// TableViewTypeSelectStringForTableColumnRow protocol.
	TableViewTypeSelectStringForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject

	// TableViewUserCanChangeVisibilityOfTableColumn protocol.
	TableViewUserCanChangeVisibilityOfTableColumn(view objectivec.IObject, column objectivec.IObject) bool

	// TableViewUserDidChangeVisibilityOfTableColumns protocol.
	TableViewUserDidChangeVisibilityOfTableColumns(view objectivec.IObject, columns objectivec.IObject)

	// TableViewViewForTableColumnRow protocol.
	TableViewViewForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject

	// TableViewWillDisplayCellForTableColumnRow protocol.
	TableViewWillDisplayCellForTableColumnRow(view objectivec.IObject, cell objectivec.IObject, column objectivec.IObject, row int64)

	// TableViewColumnDidMove protocol.
	TableViewColumnDidMove(move objectivec.IObject)

	// TableViewColumnDidResize protocol.
	TableViewColumnDidResize(resize objectivec.IObject)

	// TableViewSelectionDidChange protocol.
	TableViewSelectionDidChange(change objectivec.IObject)

	// TableViewSelectionIsChanging protocol.
	TableViewSelectionIsChanging(changing objectivec.IObject)
}

// NSTableViewDelegateObject wraps an existing Objective-C object that conforms to the NSTableViewDelegate protocol.
type NSTableViewDelegateObject struct {
	objectivec.Object
}

func (o NSTableViewDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSTableViewDelegateObjectFromID constructs a [NSTableViewDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSTableViewDelegateObjectFromID(id objc.ID) NSTableViewDelegateObject {
	return NSTableViewDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSTableViewDelegateObject) SelectionShouldChangeInTableView(view objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("selectionShouldChangeInTableView:"), view)
	return rv
}
func (o NSTableViewDelegateObject) TableViewDataCellForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tableView:dataCellForTableColumn:row:"), view, column, row)
	return objectivec.Object{ID: rv}
}
func (o NSTableViewDelegateObject) TableViewDidAddRowViewForRow(view objectivec.IObject, view2 objectivec.IObject, row int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:didAddRowView:forRow:"), view, view2, row)
}
func (o NSTableViewDelegateObject) TableViewDidClickTableColumn(view objectivec.IObject, column objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:didClickTableColumn:"), view, column)
}
func (o NSTableViewDelegateObject) TableViewDidDragTableColumn(view objectivec.IObject, column objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:didDragTableColumn:"), view, column)
}
func (o NSTableViewDelegateObject) TableViewDidRemoveRowViewForRow(view objectivec.IObject, view2 objectivec.IObject, row int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:didRemoveRowView:forRow:"), view, view2, row)
}
func (o NSTableViewDelegateObject) TableViewHeightOfRow(view objectivec.IObject, row int64) float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("tableView:heightOfRow:"), view, row)
	return rv
}
func (o NSTableViewDelegateObject) TableViewIsGroupRow(view objectivec.IObject, row int64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:isGroupRow:"), view, row)
	return rv
}
func (o NSTableViewDelegateObject) TableViewMouseDownInHeaderOfTableColumn(view objectivec.IObject, column objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:mouseDownInHeaderOfTableColumn:"), view, column)
}
func (o NSTableViewDelegateObject) TableViewNextTypeSelectMatchFromRowToRowForString(view objectivec.IObject, row int64, row2 int64, string_ objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("tableView:nextTypeSelectMatchFromRow:toRow:forString:"), view, row, row2, string_)
	return rv
}
func (o NSTableViewDelegateObject) TableViewRowActionsForRowEdge(view objectivec.IObject, row int64, edge int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tableView:rowActionsForRow:edge:"), view, row, edge)
	return objectivec.Object{ID: rv}
}
func (o NSTableViewDelegateObject) TableViewRowViewForRow(view objectivec.IObject, row int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tableView:rowViewForRow:"), view, row)
	return objectivec.Object{ID: rv}
}
func (o NSTableViewDelegateObject) TableViewSelectionIndexesForProposedSelection(view objectivec.IObject, selection objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tableView:selectionIndexesForProposedSelection:"), view, selection)
	return objectivec.Object{ID: rv}
}
func (o NSTableViewDelegateObject) TableViewShouldEditTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:shouldEditTableColumn:row:"), view, column, row)
	return rv
}
func (o NSTableViewDelegateObject) TableViewShouldReorderColumnToColumn(view objectivec.IObject, column int64, column2 int64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:shouldReorderColumn:toColumn:"), view, column, column2)
	return rv
}
func (o NSTableViewDelegateObject) TableViewShouldSelectRow(view objectivec.IObject, row int64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:shouldSelectRow:"), view, row)
	return rv
}
func (o NSTableViewDelegateObject) TableViewShouldSelectTableColumn(view objectivec.IObject, column objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:shouldSelectTableColumn:"), view, column)
	return rv
}
func (o NSTableViewDelegateObject) TableViewShouldShowCellExpansionForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:shouldShowCellExpansionForTableColumn:row:"), view, column, row)
	return rv
}
func (o NSTableViewDelegateObject) TableViewShouldTrackCellForTableColumnRow(view objectivec.IObject, cell objectivec.IObject, column objectivec.IObject, row int64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:shouldTrackCell:forTableColumn:row:"), view, cell, column, row)
	return rv
}
func (o NSTableViewDelegateObject) TableViewShouldTypeSelectForEventWithCurrentSearchString(view objectivec.IObject, event objectivec.IObject, string_ objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:shouldTypeSelectForEvent:withCurrentSearchString:"), view, event, string_)
	return rv
}
func (o NSTableViewDelegateObject) TableViewSizeToFitWidthOfColumn(view objectivec.IObject, column int64) float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("tableView:sizeToFitWidthOfColumn:"), view, column)
	return rv
}
func (o NSTableViewDelegateObject) TableViewToolTipForCellRectTableColumnRowMouseLocation(view objectivec.IObject, cell objectivec.IObject, rect *corefoundation.CGRect, column objectivec.IObject, row int64, location corefoundation.CGPoint) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tableView:toolTipForCell:rect:tableColumn:row:mouseLocation:"), view, cell, unsafe.Pointer(rect), column, row, location)
	return objectivec.Object{ID: rv}
}
func (o NSTableViewDelegateObject) TableViewTypeSelectStringForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tableView:typeSelectStringForTableColumn:row:"), view, column, row)
	return objectivec.Object{ID: rv}
}
func (o NSTableViewDelegateObject) TableViewUserCanChangeVisibilityOfTableColumn(view objectivec.IObject, column objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("tableView:userCanChangeVisibilityOfTableColumn:"), view, column)
	return rv
}
func (o NSTableViewDelegateObject) TableViewUserDidChangeVisibilityOfTableColumns(view objectivec.IObject, columns objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:userDidChangeVisibilityOfTableColumns:"), view, columns)
}
func (o NSTableViewDelegateObject) TableViewViewForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tableView:viewForTableColumn:row:"), view, column, row)
	return objectivec.Object{ID: rv}
}
func (o NSTableViewDelegateObject) TableViewWillDisplayCellForTableColumnRow(view objectivec.IObject, cell objectivec.IObject, column objectivec.IObject, row int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableView:willDisplayCell:forTableColumn:row:"), view, cell, column, row)
}
func (o NSTableViewDelegateObject) TableViewColumnDidMove(move objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableViewColumnDidMove:"), move)
}
func (o NSTableViewDelegateObject) TableViewColumnDidResize(resize objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableViewColumnDidResize:"), resize)
}
func (o NSTableViewDelegateObject) TableViewSelectionDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableViewSelectionDidChange:"), change)
}
func (o NSTableViewDelegateObject) TableViewSelectionIsChanging(changing objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("tableViewSelectionIsChanging:"), changing)
}
