// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerIssuesViewController] class.
var (
	_GanacheImageViewerIssuesViewControllerClass     GanacheImageViewerIssuesViewControllerClass
	_GanacheImageViewerIssuesViewControllerClassOnce sync.Once
)

func getGanacheImageViewerIssuesViewControllerClass() GanacheImageViewerIssuesViewControllerClass {
	_GanacheImageViewerIssuesViewControllerClassOnce.Do(func() {
		_GanacheImageViewerIssuesViewControllerClass = GanacheImageViewerIssuesViewControllerClass{class: objc.GetClass("_TtC18GanacheImageViewer38GanacheImageViewerIssuesViewController")}
	})
	return _GanacheImageViewerIssuesViewControllerClass
}

// GetGanacheImageViewerIssuesViewControllerClass returns the class object for _TtC18GanacheImageViewer38GanacheImageViewerIssuesViewController.
func GetGanacheImageViewerIssuesViewControllerClass() GanacheImageViewerIssuesViewControllerClass {
	return getGanacheImageViewerIssuesViewControllerClass()
}

type GanacheImageViewerIssuesViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerIssuesViewControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerIssuesViewControllerClass) Alloc() GanacheImageViewerIssuesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerIssuesViewController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerIssuesViewController.JumpToSender]
//   - [GanacheImageViewerIssuesViewController.NumberOfRowsInTableView]
//   - [GanacheImageViewerIssuesViewController.TableViewViewForTableColumnRow]
//   - [GanacheImageViewerIssuesViewController.TableView]
//   - [GanacheImageViewerIssuesViewController.SetTableView]
type GanacheImageViewerIssuesViewController struct {
	appkit.NSViewController
}

// GanacheImageViewerIssuesViewControllerFromID constructs a [GanacheImageViewerIssuesViewController] from an objc.ID.
func GanacheImageViewerIssuesViewControllerFromID(id objc.ID) GanacheImageViewerIssuesViewController {
	return GanacheImageViewerIssuesViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure GanacheImageViewerIssuesViewController implements IGanacheImageViewerIssuesViewController.
var _ IGanacheImageViewerIssuesViewController = GanacheImageViewerIssuesViewController{}

// An interface definition for the [GanacheImageViewerIssuesViewController] class.
//
// # Methods
//
//   - [IGanacheImageViewerIssuesViewController.JumpToSender]
//   - [IGanacheImageViewerIssuesViewController.NumberOfRowsInTableView]
//   - [IGanacheImageViewerIssuesViewController.TableViewViewForTableColumnRow]
//   - [IGanacheImageViewerIssuesViewController.TableView]
//   - [IGanacheImageViewerIssuesViewController.SetTableView]
type IGanacheImageViewerIssuesViewController interface {
	appkit.INSViewController

	// Topic: Methods

	JumpToSender(sender objectivec.IObject)
	NumberOfRowsInTableView(view objectivec.IObject) int64
	TableViewViewForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject
	TableView() appkit.NSTableView
	SetTableView(value appkit.NSTableView)
}

// Init initializes the instance.
func (g GanacheImageViewerIssuesViewController) Init() GanacheImageViewerIssuesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerIssuesViewController](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerIssuesViewController) Autorelease() GanacheImageViewerIssuesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerIssuesViewController](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerIssuesViewController creates a new GanacheImageViewerIssuesViewController instance.
func NewGanacheImageViewerIssuesViewController() GanacheImageViewerIssuesViewController {
	class := getGanacheImageViewerIssuesViewControllerClass()
	rv := objc.SendIfResponds[GanacheImageViewerIssuesViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC18GanacheImageViewer38GanacheImageViewerIssuesViewControllerWithCoder(coder objectivec.IObject) GanacheImageViewerIssuesViewController {
	instance := getGanacheImageViewerIssuesViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerIssuesViewControllerFromID(rv)
}

func (g GanacheImageViewerIssuesViewController) JumpToSender(sender objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("jumpToSender:"), sender)
}
func (g GanacheImageViewerIssuesViewController) NumberOfRowsInTableView(view objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("numberOfRowsInTableView:"), view)
	return rv
}
func (g GanacheImageViewerIssuesViewController) TableViewViewForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tableView:viewForTableColumn:row:"), view, column, row)
	return objectivec.Object{ID: rv}
}

func (g GanacheImageViewerIssuesViewController) TableView() appkit.NSTableView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tableView"))
	return appkit.NSTableViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerIssuesViewController) SetTableView(value appkit.NSTableView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTableView:"), value)
}
func (g GanacheImageViewerIssuesViewController) RepresentedObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("representedObject"))
	return objectivec.Object{ID: rv}
}
func (g GanacheImageViewerIssuesViewController) SetRepresentedObject(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRepresentedObject:"), value)
}
