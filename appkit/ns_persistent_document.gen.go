// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/coredata"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NSPersistentDocument] class.
var (
	_NSPersistentDocumentClass     NSPersistentDocumentClass
	_NSPersistentDocumentClassOnce sync.Once
)

func getNSPersistentDocumentClass() NSPersistentDocumentClass {
	_NSPersistentDocumentClassOnce.Do(func() {
		_NSPersistentDocumentClass = NSPersistentDocumentClass{class: objc.GetClass("NSPersistentDocument")}
	})
	return _NSPersistentDocumentClass
}

// GetNSPersistentDocumentClass returns the class object for NSPersistentDocument.
func GetNSPersistentDocumentClass() NSPersistentDocumentClass {
	return getNSPersistentDocumentClass()
}

type NSPersistentDocumentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSPersistentDocumentClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSPersistentDocumentClass) Alloc() NSPersistentDocument {
	rv := objc.Send[NSPersistentDocument](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// A document object that can integrate with Core Data.
//
// # Overview
//
// The [NSPersistentDocument] class is a subclass of [NSDocument] that is
// designed to easily integrate into the Core Data framework. It provides
// methods to access a document-wide [NSManagedObjectContext] object, and
// provides default implementations of methods to read and write files using
// the persistence framework. In a persistent document, the undo manager
// functionality is taken over by managed object context.
//
// Standard document behavior is implemented as follows:
//
// - Opening a document invokes
// [NSPersistentDocument.ConfigurePersistentStoreCoordinatorForURLOfTypeModelConfigurationStoreOptionsError]
// with the new URL, and adds a store of the default type (XML). Objects are
// loaded from the persistent store on demand through the document’s
// context. - Saving a new document adds a store of the default type with the
// chosen URL and invokes save: on the context. For an existing document, a
// save just invokes [save()] on the context. - Save As for a new document
// simply invokes save. For an opened document, it migrates the persistent
// store to the new URL and invokes [save()] on the context. - Revert resets
// the document’s managed object context. Objects are subsequently loaded
// from the persistent store on demand, as with opening a new document.
//
// By default an [NSPersistentDocument] instance creates its own ready-to-use
// persistence stack including managed object context, persistent object store
// coordinator and persistent store. There is a one-to-one mapping between the
// document and the backing object store.
//
// You can customize the architecture of the persistence stack by overriding
// the [NSPersistentDocument.ManagedObjectModel] property and
// [NSPersistentDocument.ConfigurePersistentStoreCoordinatorForURLOfTypeModelConfigurationStoreOptionsError]
// method. You might wish to do this, for example, to specify a particular
// managed object model.
//
// # Undo Support
//
// The persistent document uses the managed object context’s undo manager.
//
// The [NSDocument.DocumentEdited] method returns true if the persistent
// document’s managed object context, or editors registered with the
// context, have uncommitted changes, otherwise it returns false.
//
// # Managing the Persistence Objects
//
//   - [NSPersistentDocument.ManagedObjectContext]: The managed object context for the document.
//   - [NSPersistentDocument.SetManagedObjectContext]
//   - [NSPersistentDocument.ManagedObjectModel]: The managed object model of the document.
//   - [NSPersistentDocument.ConfigurePersistentStoreCoordinatorForURLOfTypeModelConfigurationStoreOptionsError]: Configures the receiver’s persistent store coordinator with the appropriate stores for a given URL.
//   - [NSPersistentDocument.PersistentStoreTypeForFileType]: Returns the type of persistent store associated with the specified file type.
//
// See: https://developer.apple.com/documentation/AppKit/NSPersistentDocument
//
// [NSManagedObjectContext]: https://developer.apple.com/documentation/CoreData/NSManagedObjectContext
// [save()]: https://developer.apple.com/documentation/CoreData/NSManagedObjectContext/save()
type NSPersistentDocument struct {
	NSDocument
}

// NSPersistentDocumentFromID constructs a [NSPersistentDocument] from an objc.ID.
//
// A document object that can integrate with Core Data.
func NSPersistentDocumentFromID(id objc.ID) NSPersistentDocument {
	return NSPersistentDocument{NSDocument: NSDocumentFromID(id)}
}

// NOTE: NSPersistentDocument adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSPersistentDocument] class.
//
// # Managing the Persistence Objects
//
//   - [INSPersistentDocument.ManagedObjectContext]: The managed object context for the document.
//   - [INSPersistentDocument.SetManagedObjectContext]
//   - [INSPersistentDocument.ManagedObjectModel]: The managed object model of the document.
//   - [INSPersistentDocument.ConfigurePersistentStoreCoordinatorForURLOfTypeModelConfigurationStoreOptionsError]: Configures the receiver’s persistent store coordinator with the appropriate stores for a given URL.
//   - [INSPersistentDocument.PersistentStoreTypeForFileType]: Returns the type of persistent store associated with the specified file type.
//
// See: https://developer.apple.com/documentation/AppKit/NSPersistentDocument
type INSPersistentDocument interface {
	INSDocument

	// Topic: Managing the Persistence Objects

	// The managed object context for the document.
	ManagedObjectContext() coredata.NSManagedObjectContext
	SetManagedObjectContext(value coredata.NSManagedObjectContext)
	// The managed object model of the document.
	ManagedObjectModel() coredata.NSManagedObjectModel
	// Configures the receiver’s persistent store coordinator with the appropriate stores for a given URL.
	ConfigurePersistentStoreCoordinatorForURLOfTypeModelConfigurationStoreOptionsError(url foundation.NSURL, fileType string, configuration string, storeOptions foundation.INSDictionary) (bool, error)
	// Returns the type of persistent store associated with the specified file type.
	PersistentStoreTypeForFileType(fileType string) string
}

// Init initializes the instance.
func (p NSPersistentDocument) Init() NSPersistentDocument {
	rv := objc.Send[NSPersistentDocument](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p NSPersistentDocument) Autorelease() NSPersistentDocument {
	rv := objc.Send[NSPersistentDocument](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSPersistentDocument creates a new NSPersistentDocument instance.
func NewNSPersistentDocument() NSPersistentDocument {
	class := getNSPersistentDocumentClass()
	rv := objc.Send[NSPersistentDocument](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSPersistentDocument] instead.
//
//go:fix inline
func NewPersistentDocument() NSPersistentDocument {
	return NewNSPersistentDocument()
}

// Initializes a document with the specified contents, and places the
// resulting document’s file at the designated location.
//
// urlOrNil: The location for the document’s file. This value is `nil` for an
// autosaved document that the user never explicitly saved.
//
// contentsURL: The URL of the file that contains the document’s contents. When loading
// an autosaved document, this URL contains the location of the autosave file.
// The contents of this file replace the contents of the file in
// `absoluteDocumentURL`.
//
// typeName: The string that identifies the document type.
//
// # Return Value
//
// The initialized document object, or `nil` if the document could not be
// created.
//
// # Discussion
//
// The system calls this method to open a document that has an associated
// autosave file . You can override this method to handle any document
// initialization specific to autosave contents.
//
// After reading the contents from the specified autosave file, this method
// updates the document’s change count using the [NSChangeReadOtherContents]
// change type.
//
// See: https://developer.apple.com/documentation/AppKit/NSDocument/init(for:withContentsOf:ofType:)
func NewNSPersistentDocumentForURLWithContentsOfURLOfTypeError(urlOrNil foundation.NSURL, contentsURL foundation.NSURL, typeName string) (NSPersistentDocument, error) {
	var errorPtr objc.ID
	instance := getNSPersistentDocumentClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initForURL:withContentsOfURL:ofType:error:"), urlOrNil, contentsURL, objc.String(typeName), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSPersistentDocument{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSPersistentDocument{}, objc.ErrInitFailed
	}
	return NSPersistentDocumentFromID(rv), nil
}

// Deprecated: Use [NewNSPersistentDocumentForURLWithContentsOfURLOfTypeError] instead.
//
//go:fix inline
func NewPersistentDocumentForURLWithContentsOfURLOfTypeError(urlOrNil foundation.NSURL, contentsURL foundation.NSURL, typeName string) (NSPersistentDocument, error) {
	return NewNSPersistentDocumentForURLWithContentsOfURLOfTypeError(urlOrNil, contentsURL, typeName)
}

// Initializes and returns a document object.
//
// # Discussion
//
// Initializes and returns an NSDocument object of document type `docType`
// containing data stored in the file `fileName`. In opening the file, invokes
// the [readFromFile:ofType:] method. If the document successfully opens the
// file, it updates [NSDocument.FileURL] and [NSDocument.FileType]. If the
// file cannot be opened, or the document is unable to load the contents of
// the file, this method returns `nil`. This initializer is typically invoked
// by the [NSDocumentController] method
// [makeDocumentWithContentsOfFile:ofType:].
//
// See: https://developer.apple.com/documentation/AppKit/NSDocument/initWithContentsOfFile:ofType:
//
// [makeDocumentWithContentsOfFile:ofType:]: https://developer.apple.com/documentation/AppKit/NSDocumentController/makeDocumentWithContentsOfFile:ofType:
// [readFromFile:ofType:]: https://developer.apple.com/documentation/AppKit/NSDocument/readFromFile:ofType:
func NewNSPersistentDocumentWithContentsOfFileOfType(absolutePath string, typeName string) NSPersistentDocument {
	instance := getNSPersistentDocumentClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfFile:ofType:"), objc.String(absolutePath), objc.String(typeName))
	return NSPersistentDocumentFromID(rv)
}

// Deprecated: Use [NewNSPersistentDocumentWithContentsOfFileOfType] instead.
//
//go:fix inline
func NewPersistentDocumentWithContentsOfFileOfType(absolutePath string, typeName string) NSPersistentDocument {
	return NewNSPersistentDocumentWithContentsOfFileOfType(absolutePath, typeName)
}

// Initializes and returns a document object of a given type.
//
// # Discussion
//
// Initializes and returns an [NSDocument] object of document type `docType`
// containing data stored at `aURL`. In opening the location, invokes the
// [readFromURL:ofType:] method. If the document successfully opens the
// location, it updates [NSDocument.FileURL] and [NSDocument.FileType]. If the
// location cannot be opened, or the document is unable to load the contents
// of the location, this method returns `nil`. This initializer is typically
// invoked by the [NSDocumentController] method
// [makeDocumentWithContentsOfURL:ofType:].
//
// See: https://developer.apple.com/documentation/AppKit/NSDocument/initWithContentsOfURL:ofType:
//
// [makeDocumentWithContentsOfURL:ofType:]: https://developer.apple.com/documentation/AppKit/NSDocumentController/makeDocumentWithContentsOfURL:ofType:
// [readFromURL:ofType:]: https://developer.apple.com/documentation/AppKit/NSDocument/readFromURL:ofType:
func NewNSPersistentDocumentWithContentsOfURLOfType(url foundation.NSURL, typeName string) NSPersistentDocument {
	instance := getNSPersistentDocumentClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:ofType:"), url, objc.String(typeName))
	return NSPersistentDocumentFromID(rv)
}

// Deprecated: Use [NewNSPersistentDocumentWithContentsOfURLOfType] instead.
//
//go:fix inline
func NewPersistentDocumentWithContentsOfURLOfType(url foundation.NSURL, typeName string) NSPersistentDocument {
	return NewNSPersistentDocumentWithContentsOfURLOfType(url, typeName)
}

// Initializes a document located by a URL of a specified type.
//
// url: The URL from which the contents of the document are obtained.
//
// typeName: The string that identifies the document type.
//
// # Return Value
//
// The initialized [NSDocument] object, or, if the document could not be
// created, `nil`.
//
// # Discussion
//
// You can override this method to customize the reopening of autosaved
// documents.
//
// This method is invoked by the [NSDocumentController] method
// [NSDocumentController.DocumentWithContentsOfURLOfTypeError]. The default
// implementation of this method calls the [NSPersistentDocument.Init] and
// [NSDocument.ReadFromDataOfTypeError] methods and sets values for the
// [NSDocument.FileURL], [NSDocument.FileType], and
// [NSDocument.FileModificationDate] properties.
//
// For backward binary compatibility with OS X v10.3 and earlier, the default
// implementation of this method instead invokes
// [NSPersistentDocument.InitWithContentsOfFileOfType] if it is overridden and
// the URL uses the “ scheme. It still updates the
// [NSDocument.FileModificationDate] property in this situation.
//
// See: https://developer.apple.com/documentation/AppKit/NSDocument/init(contentsOf:ofType:)
func NewNSPersistentDocumentWithContentsOfURLOfTypeError(url foundation.NSURL, typeName string) (NSPersistentDocument, error) {
	var errorPtr objc.ID
	instance := getNSPersistentDocumentClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:ofType:error:"), url, objc.String(typeName), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSPersistentDocument{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSPersistentDocument{}, objc.ErrInitFailed
	}
	return NSPersistentDocumentFromID(rv), nil
}

// Deprecated: Use [NewNSPersistentDocumentWithContentsOfURLOfTypeError] instead.
//
//go:fix inline
func NewPersistentDocumentWithContentsOfURLOfTypeError(url foundation.NSURL, typeName string) (NSPersistentDocument, error) {
	return NewNSPersistentDocumentWithContentsOfURLOfTypeError(url, typeName)
}

// Initializes a document of a specified type.
//
// typeName: The string that identifies the document type.
//
// # Return Value
//
// The initialized [NSDocument] object, or, if the document could not be
// created, `nil`.
//
// # Discussion
//
// The default implementation of this method just invokes `[self init]` and
// `[self typeName]`.
//
// You can override this method to perform initialization that must be done
// when creating new documents but should not be done when opening existing
// documents. Your override should typically invoke `super`, or at least it
// must invoke [NSPersistentDocument.Init], the [NSDocument] designated
// initializer, to initialize the [NSDocument] private instance variables.
//
// See: https://developer.apple.com/documentation/AppKit/NSDocument/init(type:)
func NewNSPersistentDocumentWithTypeError(typeName string) (NSPersistentDocument, error) {
	var errorPtr objc.ID
	instance := getNSPersistentDocumentClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithType:error:"), objc.String(typeName), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return NSPersistentDocument{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSPersistentDocument{}, objc.ErrInitFailed
	}
	return NSPersistentDocumentFromID(rv), nil
}

// Deprecated: Use [NewNSPersistentDocumentWithTypeError] instead.
//
//go:fix inline
func NewPersistentDocumentWithTypeError(typeName string) (NSPersistentDocument, error) {
	return NewNSPersistentDocumentWithTypeError(typeName)
}

// Configures the receiver’s persistent store coordinator with the
// appropriate stores for a given URL.
//
// url: An URL that specifies the location of the document’s store.
//
// fileType: The document type.
//
// configuration: The name of the managed object model configuration to use. (The managed
// object model is associated with the persistent store coordinator.) Pass
// `nil` if you do not want to specify a configuration.
//
// storeOptions: Options for the store. See “Store Options” in
// [NSPersistentStoreCoordinator] for possible values.
//
// # Discussion
//
// This method is invoked automatically when an existing document is opened.
// You override this method to customize creation of a persistent store for a
// given document or store type. You can retrieve the persistent store
// coordinator with the following code:
//
// You can override this method to create the store to save to or load from
// (invoked from within the other [NSDocument] methods to read/write files),
// which gives developers the ability to load/save from/to different
// persistent store types (default type is XML).
//
// See: https://developer.apple.com/documentation/AppKit/NSPersistentDocument/configurePersistentStoreCoordinator(for:ofType:modelConfiguration:storeOptions:)
//
// [NSPersistentStoreCoordinator]: https://developer.apple.com/documentation/CoreData/NSPersistentStoreCoordinator
func (p NSPersistentDocument) ConfigurePersistentStoreCoordinatorForURLOfTypeModelConfigurationStoreOptionsError(url foundation.NSURL, fileType string, configuration string, storeOptions foundation.INSDictionary) (bool, error) {
	var errorPtr objc.ID
	rv := objc.Send[bool](p.ID, objc.Sel("configurePersistentStoreCoordinatorForURL:ofType:modelConfiguration:storeOptions:error:"), url, objc.String(fileType), objc.String(configuration), storeOptions, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("configurePersistentStoreCoordinatorForURL:ofType:modelConfiguration:storeOptions:error: returned NO with nil NSError")
	}
	return rv, nil

}

// Returns the type of persistent store associated with the specified file
// type.
//
// fileType: A document file type.
//
// # Return Value
//
// The type of persistent store associated with `fileType`. For possible
// values, see [NSPersistentStoreCoordinator].
//
// # Discussion
//
// You set the persistent store type in the application’s property list.
//
// See: https://developer.apple.com/documentation/AppKit/NSPersistentDocument/persistentStoreType(forFileType:)
//
// [NSPersistentStoreCoordinator]: https://developer.apple.com/documentation/CoreData/NSPersistentStoreCoordinator
func (p NSPersistentDocument) PersistentStoreTypeForFileType(fileType string) string {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("persistentStoreTypeForFileType:"), objc.String(fileType))
	return foundation.NSStringFromID(rv).String()
}

// The managed object context for the document.
//
// # Discussion
//
// If a managed object context for the document does not exist, one is created
// automatically. If you want to customize the creation of the persistence
// stack, reimplement this property in your custom subclass and use your
// implementation to create the appropriate objects.
//
// See: https://developer.apple.com/documentation/AppKit/NSPersistentDocument/managedObjectContext
func (p NSPersistentDocument) ManagedObjectContext() coredata.NSManagedObjectContext {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("managedObjectContext"))
	return coredata.NSManagedObjectContextFromID(objc.ID(rv))
}
func (p NSPersistentDocument) SetManagedObjectContext(value coredata.NSManagedObjectContext) {
	objc.Send[struct{}](p.ID, objc.Sel("setManagedObjectContext:"), value)
}

// The managed object model of the document.
//
// # Discussion
//
// By default the Core Data framework creates a merged model from all models
// in the application bundle (`[NSBundle mainBundle]`). You can reimplement
// this property and return a specific model to use to create persistent
// stores. A typical implementation might include code similar to the
// following fragment:
//
// # Special Considerations
//
// In applications built in OS X v10.4, by default the Core Data framework
// creates a merged model from all the models found in the application bundle
// and the frameworks against which the application is linked.
//
// See: https://developer.apple.com/documentation/AppKit/NSPersistentDocument/managedObjectModel
func (p NSPersistentDocument) ManagedObjectModel() coredata.NSManagedObjectModel {
	rv := objc.Send[objc.ID](p.ID, objc.Sel("managedObjectModel"))
	return coredata.NSManagedObjectModelFromID(objc.ID(rv))
}
