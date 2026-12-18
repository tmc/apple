// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DITemporaryPassphrase] class.
var (
	_DITemporaryPassphraseClass     DITemporaryPassphraseClass
	_DITemporaryPassphraseClassOnce sync.Once
)

func getDITemporaryPassphraseClass() DITemporaryPassphraseClass {
	_DITemporaryPassphraseClassOnce.Do(func() {
		_DITemporaryPassphraseClass = DITemporaryPassphraseClass{class: objc.GetClass("DITemporaryPassphrase")}
	})
	return _DITemporaryPassphraseClass
}

// GetDITemporaryPassphraseClass returns the class object for DITemporaryPassphrase.
func GetDITemporaryPassphraseClass() DITemporaryPassphraseClass {
	return getDITemporaryPassphraseClass()
}

type DITemporaryPassphraseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DITemporaryPassphraseClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DITemporaryPassphraseClass) Alloc() DITemporaryPassphrase {
	rv := objc.SendIfResponds[DITemporaryPassphrase](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DITemporaryPassphrase.Buf]
//   - [DITemporaryPassphrase.SetBuf]
//   - [DITemporaryPassphrase.InitWithPassphrase]
type DITemporaryPassphrase struct {
	objectivec.Object
}

// DITemporaryPassphraseFromID constructs a [DITemporaryPassphrase] from an objc.ID.
func DITemporaryPassphraseFromID(id objc.ID) DITemporaryPassphrase {
	return DITemporaryPassphrase{objectivec.Object{ID: id}}
}

// Ensure DITemporaryPassphrase implements IDITemporaryPassphrase.
var _ IDITemporaryPassphrase = DITemporaryPassphrase{}

// An interface definition for the [DITemporaryPassphrase] class.
//
// # Methods
//
//   - [IDITemporaryPassphrase.Buf]
//   - [IDITemporaryPassphrase.SetBuf]
//   - [IDITemporaryPassphrase.InitWithPassphrase]
type IDITemporaryPassphrase interface {
	objectivec.IObject

	// Topic: Methods

	Buf() string
	SetBuf(value string)
	InitWithPassphrase(passphrase string) DITemporaryPassphrase
}

// Init initializes the instance.
func (d DITemporaryPassphrase) Init() DITemporaryPassphrase {
	rv := objc.SendIfResponds[DITemporaryPassphrase](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DITemporaryPassphrase) Autorelease() DITemporaryPassphrase {
	rv := objc.SendIfResponds[DITemporaryPassphrase](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDITemporaryPassphrase creates a new DITemporaryPassphrase instance.
func NewDITemporaryPassphrase() DITemporaryPassphrase {
	class := getDITemporaryPassphraseClass()
	rv := objc.SendIfResponds[DITemporaryPassphrase](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDITemporaryPassphraseWithPassphrase(passphrase string) DITemporaryPassphrase {
	instance := getDITemporaryPassphraseClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPassphrase:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DITemporaryPassphrase{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPassphrase:"), unsafe.Pointer(unsafe.StringData(passphrase+"\x00")))
	return DITemporaryPassphraseFromID(rv)
}

func (d DITemporaryPassphrase) InitWithPassphrase(passphrase string) DITemporaryPassphrase {
	rv := objc.SendIfResponds[DITemporaryPassphrase](d.ID, objc.Sel("initWithPassphrase:"), unsafe.Pointer(unsafe.StringData(passphrase+"\x00")))
	return rv
}

func (d DITemporaryPassphrase) Buf() string {
	rv := objc.SendIfResponds[*byte](d.ID, objc.Sel("buf"))
	return objc.GoString(rv)
}
func (d DITemporaryPassphrase) SetBuf(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBuf:"), objc.String(value))
}
