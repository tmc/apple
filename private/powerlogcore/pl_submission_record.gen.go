// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissionRecord] class.
var (
	_PLSubmissionRecordClass     PLSubmissionRecordClass
	_PLSubmissionRecordClassOnce sync.Once
)

func getPLSubmissionRecordClass() PLSubmissionRecordClass {
	_PLSubmissionRecordClassOnce.Do(func() {
		_PLSubmissionRecordClass = PLSubmissionRecordClass{class: objc.GetClass("PLSubmissionRecord")}
	})
	return _PLSubmissionRecordClass
}

// GetPLSubmissionRecordClass returns the class object for PLSubmissionRecord.
func GetPLSubmissionRecordClass() PLSubmissionRecordClass {
	return getPLSubmissionRecordClass()
}

type PLSubmissionRecordClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionRecordClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionRecordClass) Alloc() PLSubmissionRecord {
	rv := objc.SendIfResponds[PLSubmissionRecord](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissionRecord.Cleanup]
//   - [PLSubmissionRecord.RemoveFileAtPath]
//   - [PLSubmissionRecord.EncodeWithCoder]
//   - [PLSubmissionRecord.EmitAttemptEvent]
//   - [PLSubmissionRecord.EmitSuccessEvent]
//   - [PLSubmissionRecord.InitWithCoder]
//   - [PLSubmissionRecord.InitWithCKFilePathTagUUIDTagConfigConfigUUIDConfigDateReceivedConfigDateApplied]
//   - [PLSubmissionRecord.TagUUID]
//   - [PLSubmissionRecord.SetTagUUID]
//   - [PLSubmissionRecord.ConfigUUID]
//   - [PLSubmissionRecord.ConfigDateApplied]
//   - [PLSubmissionRecord.ConfigDateReceived]
//   - [PLSubmissionRecord.FilePath]
//   - [PLSubmissionRecord.SetFilePath]
//   - [PLSubmissionRecord.CkFileDirPath]
//   - [PLSubmissionRecord.SetCkFileDirPath]
//   - [PLSubmissionRecord.DaFileDirPath]
//   - [PLSubmissionRecord.SetDaFileDirPath]
//   - [PLSubmissionRecord.TagConfig]
//   - [PLSubmissionRecord.SetTagConfig]
//   - [PLSubmissionRecord.InSubmission]
//   - [PLSubmissionRecord.SetInSubmission]
type PLSubmissionRecord struct {
	objectivec.Object
}

// PLSubmissionRecordFromID constructs a [PLSubmissionRecord] from an objc.ID.
func PLSubmissionRecordFromID(id objc.ID) PLSubmissionRecord {
	return PLSubmissionRecord{objectivec.Object{ID: id}}
}

// Ensure PLSubmissionRecord implements IPLSubmissionRecord.
var _ IPLSubmissionRecord = PLSubmissionRecord{}

// An interface definition for the [PLSubmissionRecord] class.
//
// # Methods
//
//   - [IPLSubmissionRecord.Cleanup]
//   - [IPLSubmissionRecord.RemoveFileAtPath]
//   - [IPLSubmissionRecord.EncodeWithCoder]
//   - [IPLSubmissionRecord.EmitAttemptEvent]
//   - [IPLSubmissionRecord.EmitSuccessEvent]
//   - [IPLSubmissionRecord.InitWithCoder]
//   - [IPLSubmissionRecord.InitWithCKFilePathTagUUIDTagConfigConfigUUIDConfigDateReceivedConfigDateApplied]
//   - [IPLSubmissionRecord.TagUUID]
//   - [IPLSubmissionRecord.SetTagUUID]
//   - [IPLSubmissionRecord.ConfigUUID]
//   - [IPLSubmissionRecord.ConfigDateApplied]
//   - [IPLSubmissionRecord.ConfigDateReceived]
//   - [IPLSubmissionRecord.FilePath]
//   - [IPLSubmissionRecord.SetFilePath]
//   - [IPLSubmissionRecord.CkFileDirPath]
//   - [IPLSubmissionRecord.SetCkFileDirPath]
//   - [IPLSubmissionRecord.DaFileDirPath]
//   - [IPLSubmissionRecord.SetDaFileDirPath]
//   - [IPLSubmissionRecord.TagConfig]
//   - [IPLSubmissionRecord.SetTagConfig]
//   - [IPLSubmissionRecord.InSubmission]
//   - [IPLSubmissionRecord.SetInSubmission]
type IPLSubmissionRecord interface {
	objectivec.IObject

	// Topic: Methods

	Cleanup()
	RemoveFileAtPath(path objectivec.IObject)
	EncodeWithCoder(coder foundation.INSCoder)
	EmitAttemptEvent()
	EmitSuccessEvent()
	InitWithCoder(coder foundation.INSCoder) PLSubmissionRecord
	InitWithCKFilePathTagUUIDTagConfigConfigUUIDConfigDateReceivedConfigDateApplied(path objectivec.IObject, uuid objectivec.IObject, config objectivec.IObject, uuid2 objectivec.IObject, received objectivec.IObject, applied objectivec.IObject) PLSubmissionRecord
	TagUUID() string
	SetTagUUID(value string)
	ConfigUUID() foundation.NSUUID
	ConfigDateApplied() foundation.NSDate
	ConfigDateReceived() foundation.NSDate
	FilePath() string
	SetFilePath(value string)
	CkFileDirPath() string
	SetCkFileDirPath(value string)
	DaFileDirPath() string
	SetDaFileDirPath(value string)
	TagConfig() foundation.INSDictionary
	SetTagConfig(value foundation.INSDictionary)
	InSubmission() bool
	SetInSubmission(value bool)
}

// Init initializes the instance.
func (p PLSubmissionRecord) Init() PLSubmissionRecord {
	rv := objc.SendIfResponds[PLSubmissionRecord](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissionRecord) Autorelease() PLSubmissionRecord {
	rv := objc.SendIfResponds[PLSubmissionRecord](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissionRecord creates a new PLSubmissionRecord instance.
func NewPLSubmissionRecord() PLSubmissionRecord {
	class := getPLSubmissionRecordClass()
	rv := objc.SendIfResponds[PLSubmissionRecord](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSubmissionRecordWithCKFilePathTagUUIDTagConfigConfigUUIDConfigDateReceivedConfigDateApplied(path objectivec.IObject, uuid objectivec.IObject, config objectivec.IObject, uuid2 objectivec.IObject, received objectivec.IObject, applied objectivec.IObject) PLSubmissionRecord {
	instance := getPLSubmissionRecordClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCKFilePath:tagUUID:tagConfig:configUUID:configDateReceived:configDateApplied:"), path, uuid, config, uuid2, received, applied)
	return PLSubmissionRecordFromID(rv)
}

func NewPLSubmissionRecordWithCoder(coder objectivec.IObject) PLSubmissionRecord {
	instance := getPLSubmissionRecordClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PLSubmissionRecordFromID(rv)
}

func (p PLSubmissionRecord) Cleanup() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cleanup"))
}
func (p PLSubmissionRecord) RemoveFileAtPath(path objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("removeFileAtPath:"), path)
}
func (p PLSubmissionRecord) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (p PLSubmissionRecord) EmitAttemptEvent() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("emitAttemptEvent"))
}
func (p PLSubmissionRecord) EmitSuccessEvent() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("emitSuccessEvent"))
}
func (p PLSubmissionRecord) InitWithCoder(coder foundation.INSCoder) PLSubmissionRecord {
	rv := objc.SendIfResponds[PLSubmissionRecord](p.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (p PLSubmissionRecord) InitWithCKFilePathTagUUIDTagConfigConfigUUIDConfigDateReceivedConfigDateApplied(path objectivec.IObject, uuid objectivec.IObject, config objectivec.IObject, uuid2 objectivec.IObject, received objectivec.IObject, applied objectivec.IObject) PLSubmissionRecord {
	rv := objc.SendIfResponds[PLSubmissionRecord](p.ID, objc.Sel("initWithCKFilePath:tagUUID:tagConfig:configUUID:configDateReceived:configDateApplied:"), path, uuid, config, uuid2, received, applied)
	return rv
}

func (_PLSubmissionRecordClass PLSubmissionRecordClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLSubmissionRecordClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_PLSubmissionRecordClass PLSubmissionRecordClass) GetCKSubmissionDirPathForTag(tag objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSubmissionRecordClass.class), objc.Sel("getCKSubmissionDirPathForTag:"), tag)
	return objectivec.Object{ID: rv}
}
func (_PLSubmissionRecordClass PLSubmissionRecordClass) GetDASubmissionDirPathForTag(tag objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSubmissionRecordClass.class), objc.Sel("getDASubmissionDirPathForTag:"), tag)
	return objectivec.Object{ID: rv}
}

func (p PLSubmissionRecord) TagUUID() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tagUUID"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionRecord) SetTagUUID(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTagUUID:"), objc.String(value))
}
func (p PLSubmissionRecord) ConfigUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (p PLSubmissionRecord) ConfigDateApplied() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configDateApplied"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionRecord) ConfigDateReceived() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configDateReceived"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionRecord) FilePath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filePath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionRecord) SetFilePath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilePath:"), objc.String(value))
}
func (p PLSubmissionRecord) CkFileDirPath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("ckFileDirPath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionRecord) SetCkFileDirPath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCkFileDirPath:"), objc.String(value))
}
func (p PLSubmissionRecord) DaFileDirPath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("daFileDirPath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionRecord) SetDaFileDirPath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDaFileDirPath:"), objc.String(value))
}
func (p PLSubmissionRecord) TagConfig() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tagConfig"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionRecord) SetTagConfig(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTagConfig:"), value)
}
func (p PLSubmissionRecord) InSubmission() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("inSubmission"))
	return rv
}
func (p PLSubmissionRecord) SetInSubmission(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInSubmission:"), value)
}
