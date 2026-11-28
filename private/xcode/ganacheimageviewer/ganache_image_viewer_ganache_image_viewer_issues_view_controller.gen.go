// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerIssuesViewController] class.
var (
	_GanacheImageViewerGanacheImageViewerIssuesViewControllerClass     GanacheImageViewerGanacheImageViewerIssuesViewControllerClass
	_GanacheImageViewerGanacheImageViewerIssuesViewControllerClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerIssuesViewControllerClass() GanacheImageViewerGanacheImageViewerIssuesViewControllerClass {
	_GanacheImageViewerGanacheImageViewerIssuesViewControllerClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerIssuesViewControllerClass = GanacheImageViewerGanacheImageViewerIssuesViewControllerClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerIssuesViewController")}
	})
	return _GanacheImageViewerGanacheImageViewerIssuesViewControllerClass
}

// GetGanacheImageViewerGanacheImageViewerIssuesViewControllerClass returns the class object for GanacheImageViewer.GanacheImageViewerIssuesViewController.
func GetGanacheImageViewerGanacheImageViewerIssuesViewControllerClass() GanacheImageViewerGanacheImageViewerIssuesViewControllerClass {
	return getGanacheImageViewerGanacheImageViewerIssuesViewControllerClass()
}

type GanacheImageViewerGanacheImageViewerIssuesViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerIssuesViewControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerIssuesViewControllerClass) Alloc() GanacheImageViewerGanacheImageViewerIssuesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerIssuesViewController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerGanacheImageViewerIssuesViewController.JumpToSender]
//   - [GanacheImageViewerGanacheImageViewerIssuesViewController.NumberOfRowsInTableView]
//   - [GanacheImageViewerGanacheImageViewerIssuesViewController.TableView]
//   - [GanacheImageViewerGanacheImageViewerIssuesViewController.SetTableView]
//   - [GanacheImageViewerGanacheImageViewerIssuesViewController.TableViewViewForTableColumnRow]
type GanacheImageViewerGanacheImageViewerIssuesViewController struct {
	appkit.NSViewController
}

// GanacheImageViewerGanacheImageViewerIssuesViewControllerFromID constructs a [GanacheImageViewerGanacheImageViewerIssuesViewController] from an objc.ID.
func GanacheImageViewerGanacheImageViewerIssuesViewControllerFromID(id objc.ID) GanacheImageViewerGanacheImageViewerIssuesViewController {
	return GanacheImageViewerGanacheImageViewerIssuesViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageViewerIssuesViewController implements IGanacheImageViewerGanacheImageViewerIssuesViewController.
var _ IGanacheImageViewerGanacheImageViewerIssuesViewController = GanacheImageViewerGanacheImageViewerIssuesViewController{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerIssuesViewController] class.
//
// # Methods
//
//   - [IGanacheImageViewerGanacheImageViewerIssuesViewController.JumpToSender]
//   - [IGanacheImageViewerGanacheImageViewerIssuesViewController.NumberOfRowsInTableView]
//   - [IGanacheImageViewerGanacheImageViewerIssuesViewController.TableView]
//   - [IGanacheImageViewerGanacheImageViewerIssuesViewController.SetTableView]
//   - [IGanacheImageViewerGanacheImageViewerIssuesViewController.TableViewViewForTableColumnRow]
type IGanacheImageViewerGanacheImageViewerIssuesViewController interface {
	appkit.INSViewController

	// Topic: Methods

	JumpToSender(sender objectivec.IObject)
	NumberOfRowsInTableView(view objectivec.IObject) int64
	TableView() appkit.NSTableView
	SetTableView(value appkit.NSTableView)
	TableViewViewForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerIssuesViewController) Init() GanacheImageViewerGanacheImageViewerIssuesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerIssuesViewController](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerIssuesViewController) Autorelease() GanacheImageViewerGanacheImageViewerIssuesViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerIssuesViewController](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerIssuesViewController creates a new GanacheImageViewerGanacheImageViewerIssuesViewController instance.
func NewGanacheImageViewerGanacheImageViewerIssuesViewController() GanacheImageViewerGanacheImageViewerIssuesViewController {
	class := getGanacheImageViewerGanacheImageViewerIssuesViewControllerClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerIssuesViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheImageViewerGanacheImageViewerIssuesViewControllerWithCoder(coder objectivec.IObject) GanacheImageViewerGanacheImageViewerIssuesViewController {
	instance := getGanacheImageViewerGanacheImageViewerIssuesViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerGanacheImageViewerIssuesViewControllerFromID(rv)
}

func NewGanacheImageViewerGanacheImageViewerIssuesViewControllerWithNibNameBundle(name objectivec.IObject, bundle objectivec.IObject) GanacheImageViewerGanacheImageViewerIssuesViewController {
	instance := getGanacheImageViewerGanacheImageViewerIssuesViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNibName:bundle:"), name, bundle)
	return GanacheImageViewerGanacheImageViewerIssuesViewControllerFromID(rv)
}

func (g GanacheImageViewerGanacheImageViewerIssuesViewController) JumpToSender(sender objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("jumpToSender:"), sender)
}
func (g GanacheImageViewerGanacheImageViewerIssuesViewController) NumberOfRowsInTableView(view objectivec.IObject) int64 {
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("numberOfRowsInTableView:"), view)
	return rv
}
func (g GanacheImageViewerGanacheImageViewerIssuesViewController) TableViewViewForTableColumnRow(view objectivec.IObject, column objectivec.IObject, row int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tableView:viewForTableColumn:row:"), view, column, row)
	return objectivec.Object{ID: rv}
}

func (g GanacheImageViewerGanacheImageViewerIssuesViewController) TableView() appkit.NSTableView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tableView"))
	return appkit.NSTableViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerGanacheImageViewerIssuesViewController) SetTableView(value appkit.NSTableView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTableView:"), value)
}
