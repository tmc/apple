// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerExportViewController] class.
var (
	_GanacheImageViewerGanacheImageViewerExportViewControllerClass     GanacheImageViewerGanacheImageViewerExportViewControllerClass
	_GanacheImageViewerGanacheImageViewerExportViewControllerClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerExportViewControllerClass() GanacheImageViewerGanacheImageViewerExportViewControllerClass {
	_GanacheImageViewerGanacheImageViewerExportViewControllerClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerExportViewControllerClass = GanacheImageViewerGanacheImageViewerExportViewControllerClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerExportViewController")}
	})
	return _GanacheImageViewerGanacheImageViewerExportViewControllerClass
}

// GetGanacheImageViewerGanacheImageViewerExportViewControllerClass returns the class object for GanacheImageViewer.GanacheImageViewerExportViewController.
func GetGanacheImageViewerGanacheImageViewerExportViewControllerClass() GanacheImageViewerGanacheImageViewerExportViewControllerClass {
	return getGanacheImageViewerGanacheImageViewerExportViewControllerClass()
}

type GanacheImageViewerGanacheImageViewerExportViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerExportViewControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerExportViewControllerClass) Alloc() GanacheImageViewerGanacheImageViewerExportViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerExportViewController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerGanacheImageViewerExportViewController.ExportView]
//   - [GanacheImageViewerGanacheImageViewerExportViewController.SetExportView]
type GanacheImageViewerGanacheImageViewerExportViewController struct {
	appkit.NSViewController
}

// GanacheImageViewerGanacheImageViewerExportViewControllerFromID constructs a [GanacheImageViewerGanacheImageViewerExportViewController] from an objc.ID.
func GanacheImageViewerGanacheImageViewerExportViewControllerFromID(id objc.ID) GanacheImageViewerGanacheImageViewerExportViewController {
	return GanacheImageViewerGanacheImageViewerExportViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageViewerExportViewController implements IGanacheImageViewerGanacheImageViewerExportViewController.
var _ IGanacheImageViewerGanacheImageViewerExportViewController = GanacheImageViewerGanacheImageViewerExportViewController{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerExportViewController] class.
//
// # Methods
//
//   - [IGanacheImageViewerGanacheImageViewerExportViewController.ExportView]
//   - [IGanacheImageViewerGanacheImageViewerExportViewController.SetExportView]
type IGanacheImageViewerGanacheImageViewerExportViewController interface {
	appkit.INSViewController

	// Topic: Methods

	ExportView() unsafe.Pointer
	SetExportView(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerExportViewController) Init() GanacheImageViewerGanacheImageViewerExportViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerExportViewController](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerExportViewController) Autorelease() GanacheImageViewerGanacheImageViewerExportViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerExportViewController](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerExportViewController creates a new GanacheImageViewerGanacheImageViewerExportViewController instance.
func NewGanacheImageViewerGanacheImageViewerExportViewController() GanacheImageViewerGanacheImageViewerExportViewController {
	class := getGanacheImageViewerGanacheImageViewerExportViewControllerClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerExportViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheImageViewerGanacheImageViewerExportViewControllerWithCoder(coder objectivec.IObject) GanacheImageViewerGanacheImageViewerExportViewController {
	instance := getGanacheImageViewerGanacheImageViewerExportViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerGanacheImageViewerExportViewControllerFromID(rv)
}

func NewGanacheImageViewerGanacheImageViewerExportViewControllerWithNibNameBundle(name objectivec.IObject, bundle objectivec.IObject) GanacheImageViewerGanacheImageViewerExportViewController {
	instance := getGanacheImageViewerGanacheImageViewerExportViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNibName:bundle:"), name, bundle)
	return GanacheImageViewerGanacheImageViewerExportViewControllerFromID(rv)
}

func (g GanacheImageViewerGanacheImageViewerExportViewController) ExportView() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("exportView"))
	return rv
}
func (g GanacheImageViewerGanacheImageViewerExportViewController) SetExportView(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExportView:"), value)
}
