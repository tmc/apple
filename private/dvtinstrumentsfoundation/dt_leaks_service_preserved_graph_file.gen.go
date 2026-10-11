// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTLeaksServicePreservedGraphFile] class.
var (
	_DTLeaksServicePreservedGraphFileClass     DTLeaksServicePreservedGraphFileClass
	_DTLeaksServicePreservedGraphFileClassOnce sync.Once
)

func getDTLeaksServicePreservedGraphFileClass() DTLeaksServicePreservedGraphFileClass {
	_DTLeaksServicePreservedGraphFileClassOnce.Do(func() {
		_DTLeaksServicePreservedGraphFileClass = DTLeaksServicePreservedGraphFileClass{class: objc.GetClass("DTLeaksServicePreservedGraphFile")}
	})
	return _DTLeaksServicePreservedGraphFileClass
}

// GetDTLeaksServicePreservedGraphFileClass returns the class object for DTLeaksServicePreservedGraphFile.
func GetDTLeaksServicePreservedGraphFileClass() DTLeaksServicePreservedGraphFileClass {
	return getDTLeaksServicePreservedGraphFileClass()
}

type DTLeaksServicePreservedGraphFileClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTLeaksServicePreservedGraphFileClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTLeaksServicePreservedGraphFileClass) Alloc() DTLeaksServicePreservedGraphFile {
	rv := objc.SendIfResponds[DTLeaksServicePreservedGraphFile](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTLeaksServicePreservedGraphFile.Fd]
//   - [DTLeaksServicePreservedGraphFile.SetFd]
//   - [DTLeaksServicePreservedGraphFile.MetaDict]
//   - [DTLeaksServicePreservedGraphFile.SetMetaDict]
//   - [DTLeaksServicePreservedGraphFile.Size]
//   - [DTLeaksServicePreservedGraphFile.SetSize]
//   - [DTLeaksServicePreservedGraphFile.Token]
//   - [DTLeaksServicePreservedGraphFile.SetToken]
type DTLeaksServicePreservedGraphFile struct {
	objectivec.Object
}

// DTLeaksServicePreservedGraphFileFromID constructs a [DTLeaksServicePreservedGraphFile] from an objc.ID.
func DTLeaksServicePreservedGraphFileFromID(id objc.ID) DTLeaksServicePreservedGraphFile {
	return DTLeaksServicePreservedGraphFile{objectivec.Object{ID: id}}
}

// Ensure DTLeaksServicePreservedGraphFile implements IDTLeaksServicePreservedGraphFile.
var _ IDTLeaksServicePreservedGraphFile = DTLeaksServicePreservedGraphFile{}

// An interface definition for the [DTLeaksServicePreservedGraphFile] class.
//
// # Methods
//
//   - [IDTLeaksServicePreservedGraphFile.Fd]
//   - [IDTLeaksServicePreservedGraphFile.SetFd]
//   - [IDTLeaksServicePreservedGraphFile.MetaDict]
//   - [IDTLeaksServicePreservedGraphFile.SetMetaDict]
//   - [IDTLeaksServicePreservedGraphFile.Size]
//   - [IDTLeaksServicePreservedGraphFile.SetSize]
//   - [IDTLeaksServicePreservedGraphFile.Token]
//   - [IDTLeaksServicePreservedGraphFile.SetToken]
type IDTLeaksServicePreservedGraphFile interface {
	objectivec.IObject

	// Topic: Methods

	Fd() int32
	SetFd(value int32)
	MetaDict() foundation.INSDictionary
	SetMetaDict(value foundation.INSDictionary)
	Size() uint64
	SetSize(value uint64)
	Token() uint64
	SetToken(value uint64)
}

// Init initializes the instance.
func (d DTLeaksServicePreservedGraphFile) Init() DTLeaksServicePreservedGraphFile {
	rv := objc.SendIfResponds[DTLeaksServicePreservedGraphFile](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTLeaksServicePreservedGraphFile) Autorelease() DTLeaksServicePreservedGraphFile {
	rv := objc.SendIfResponds[DTLeaksServicePreservedGraphFile](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTLeaksServicePreservedGraphFile creates a new DTLeaksServicePreservedGraphFile instance.
func NewDTLeaksServicePreservedGraphFile() DTLeaksServicePreservedGraphFile {
	class := getDTLeaksServicePreservedGraphFileClass()
	rv := objc.SendIfResponds[DTLeaksServicePreservedGraphFile](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTLeaksServicePreservedGraphFile) Fd() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("fd"))
	return rv
}
func (d DTLeaksServicePreservedGraphFile) SetFd(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFd:"), value)
}
func (d DTLeaksServicePreservedGraphFile) MetaDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("metaDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTLeaksServicePreservedGraphFile) SetMetaDict(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMetaDict:"), value)
}
func (d DTLeaksServicePreservedGraphFile) Size() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("size"))
	return rv
}
func (d DTLeaksServicePreservedGraphFile) SetSize(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSize:"), value)
}
func (d DTLeaksServicePreservedGraphFile) Token() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("token"))
	return rv
}
func (d DTLeaksServicePreservedGraphFile) SetToken(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setToken:"), value)
}
