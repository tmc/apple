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
//   - [PLSubmissionRecord.CkFileDirPath]
//   - [PLSubmissionRecord.SetCkFileDirPath]
//   - [PLSubmissionRecord.Cleanup]
//   - [PLSubmissionRecord.ConfigDateApplied]
//   - [PLSubmissionRecord.ConfigDateReceived]
//   - [PLSubmissionRecord.ConfigUUID]
//   - [PLSubmissionRecord.DaFileDirPath]
//   - [PLSubmissionRecord.SetDaFileDirPath]
//   - [PLSubmissionRecord.EmitAttemptEvent]
//   - [PLSubmissionRecord.EmitSuccessEvent]
//   - [PLSubmissionRecord.EncodeWithCoder]
//   - [PLSubmissionRecord.FilePath]
//   - [PLSubmissionRecord.SetFilePath]
//   - [PLSubmissionRecord.InSubmission]
//   - [PLSubmissionRecord.SetInSubmission]
//   - [PLSubmissionRecord.RemoveFileAtPath]
//   - [PLSubmissionRecord.TagConfig]
//   - [PLSubmissionRecord.SetTagConfig]
//   - [PLSubmissionRecord.TagUUID]
//   - [PLSubmissionRecord.SetTagUUID]
//   - [PLSubmissionRecord.InitWithCKFilePathTagUUIDTagConfigConfigUUIDConfigDateReceivedConfigDateApplied]
//   - [PLSubmissionRecord.InitWithCoder]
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
//   - [IPLSubmissionRecord.CkFileDirPath]
//   - [IPLSubmissionRecord.SetCkFileDirPath]
//   - [IPLSubmissionRecord.Cleanup]
//   - [IPLSubmissionRecord.ConfigDateApplied]
//   - [IPLSubmissionRecord.ConfigDateReceived]
//   - [IPLSubmissionRecord.ConfigUUID]
//   - [IPLSubmissionRecord.DaFileDirPath]
//   - [IPLSubmissionRecord.SetDaFileDirPath]
//   - [IPLSubmissionRecord.EmitAttemptEvent]
//   - [IPLSubmissionRecord.EmitSuccessEvent]
//   - [IPLSubmissionRecord.EncodeWithCoder]
//   - [IPLSubmissionRecord.FilePath]
//   - [IPLSubmissionRecord.SetFilePath]
//   - [IPLSubmissionRecord.InSubmission]
//   - [IPLSubmissionRecord.SetInSubmission]
//   - [IPLSubmissionRecord.RemoveFileAtPath]
//   - [IPLSubmissionRecord.TagConfig]
//   - [IPLSubmissionRecord.SetTagConfig]
//   - [IPLSubmissionRecord.TagUUID]
//   - [IPLSubmissionRecord.SetTagUUID]
//   - [IPLSubmissionRecord.InitWithCKFilePathTagUUIDTagConfigConfigUUIDConfigDateReceivedConfigDateApplied]
//   - [IPLSubmissionRecord.InitWithCoder]
type IPLSubmissionRecord interface {
	objectivec.IObject

	// Topic: Methods

	CkFileDirPath() string
	SetCkFileDirPath(value string)
	Cleanup()
	ConfigDateApplied() foundation.NSDate
	ConfigDateReceived() foundation.NSDate
	ConfigUUID() foundation.NSUUID
	DaFileDirPath() string
	SetDaFileDirPath(value string)
	EmitAttemptEvent()
	EmitSuccessEvent()
	EncodeWithCoder(coder foundation.INSCoder)
	FilePath() string
	SetFilePath(value string)
	InSubmission() bool
	SetInSubmission(value bool)
	RemoveFileAtPath(path objectivec.IObject)
	TagConfig() foundation.INSDictionary
	SetTagConfig(value foundation.INSDictionary)
	TagUUID() string
	SetTagUUID(value string)
	InitWithCKFilePathTagUUIDTagConfigConfigUUIDConfigDateReceivedConfigDateApplied(path objectivec.IObject, uuid objectivec.IObject, config objectivec.IObject, uuid2 objectivec.IObject, received objectivec.IObject, applied objectivec.IObject) PLSubmissionRecord
	InitWithCoder(coder foundation.INSCoder) PLSubmissionRecord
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCKFilePath:tagUUID:tagConfig:configUUID:configDateReceived:configDateApplied:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionRecord{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCKFilePath:tagUUID:tagConfig:configUUID:configDateReceived:configDateApplied:"), path, uuid, config, uuid2, received, applied)
	return PLSubmissionRecordFromID(rv)
}

func NewPLSubmissionRecordWithCoder(coder objectivec.IObject) PLSubmissionRecord {
	instance := getPLSubmissionRecordClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionRecord{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return PLSubmissionRecordFromID(rv)
}

func (p PLSubmissionRecord) Cleanup() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("cleanup"))
}
func (p PLSubmissionRecord) EmitAttemptEvent() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitAttemptEvent"))
}
func (p PLSubmissionRecord) EmitSuccessEvent() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("emitSuccessEvent"))
}
func (p PLSubmissionRecord) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (p PLSubmissionRecord) RemoveFileAtPath(path objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("removeFileAtPath:"), path)
}
func (p PLSubmissionRecord) InitWithCKFilePathTagUUIDTagConfigConfigUUIDConfigDateReceivedConfigDateApplied(path objectivec.IObject, uuid objectivec.IObject, config objectivec.IObject, uuid2 objectivec.IObject, received objectivec.IObject, applied objectivec.IObject) PLSubmissionRecord {
	rv := objc.SendIfResponds[PLSubmissionRecord](p.ID, objc.Sel("initWithCKFilePath:tagUUID:tagConfig:configUUID:configDateReceived:configDateApplied:"), path, uuid, config, uuid2, received, applied)
	return rv
}
func (p PLSubmissionRecord) InitWithCoder(coder foundation.INSCoder) PLSubmissionRecord {
	rv := objc.SendIfResponds[PLSubmissionRecord](p.ID, objc.Sel("initWithCoder:"), coder)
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
func (_PLSubmissionRecordClass PLSubmissionRecordClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLSubmissionRecordClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (p PLSubmissionRecord) CkFileDirPath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("ckFileDirPath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionRecord) SetCkFileDirPath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCkFileDirPath:"), objc.String(value))
}
func (p PLSubmissionRecord) ConfigDateApplied() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configDateApplied"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionRecord) ConfigDateReceived() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configDateReceived"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (p PLSubmissionRecord) ConfigUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("configUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (p PLSubmissionRecord) DaFileDirPath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("daFileDirPath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionRecord) SetDaFileDirPath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDaFileDirPath:"), objc.String(value))
}
func (p PLSubmissionRecord) FilePath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filePath"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionRecord) SetFilePath(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFilePath:"), objc.String(value))
}
func (p PLSubmissionRecord) InSubmission() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("inSubmission"))
	return rv
}
func (p PLSubmissionRecord) SetInSubmission(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInSubmission:"), value)
}
func (p PLSubmissionRecord) TagConfig() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tagConfig"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLSubmissionRecord) SetTagConfig(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTagConfig:"), value)
}
func (p PLSubmissionRecord) TagUUID() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tagUUID"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionRecord) SetTagUUID(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTagUUID:"), objc.String(value))
}
