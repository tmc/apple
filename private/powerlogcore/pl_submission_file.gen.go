// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissionFile] class.
var (
	_PLSubmissionFileClass     PLSubmissionFileClass
	_PLSubmissionFileClassOnce sync.Once
)

func getPLSubmissionFileClass() PLSubmissionFileClass {
	_PLSubmissionFileClassOnce.Do(func() {
		_PLSubmissionFileClass = PLSubmissionFileClass{class: objc.GetClass("PLSubmissionFile")}
	})
	return _PLSubmissionFileClass
}

// GetPLSubmissionFileClass returns the class object for PLSubmissionFile.
func GetPLSubmissionFileClass() PLSubmissionFileClass {
	return getPLSubmissionFileClass()
}

type PLSubmissionFileClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionFileClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionFileClass) Alloc() PLSubmissionFile {
	rv := objc.SendIfResponds[PLSubmissionFile](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissionFile.FileType]
//   - [PLSubmissionFile.FilePath]
//   - [PLSubmissionFile.Submit]
//   - [PLSubmissionFile.FileExtension]
//   - [PLSubmissionFile.CreateTagFileWithPathWithInfo]
//   - [PLSubmissionFile.SubmitLogToiCloudWithWithCompress]
//   - [PLSubmissionFile.CleanupTmpDirectory]
//   - [PLSubmissionFile.CreateTagFileWithPath]
//   - [PLSubmissionFile.DecorateFile]
//   - [PLSubmissionFile.DecorateFileAtPath]
//   - [PLSubmissionFile.LogSubmissionResultToCAWithErrorTypeWithFileTypeWithOverrideKeys]
//   - [PLSubmissionFile.SetFileNameWithSubmissionTypeWithID]
//   - [PLSubmissionFile.SubmitLogToDAWithBugType]
//   - [PLSubmissionFile.SubmitLogToiCloudWithCompressWithCompress]
//   - [PLSubmissionFile.InitWithConfig]
//   - [PLSubmissionFile.TaskingConfig]
//   - [PLSubmissionFile.SetTaskingConfig]
//   - [PLSubmissionFile.Directory]
//   - [PLSubmissionFile.SetDirectory]
//   - [PLSubmissionFile.FileName]
//   - [PLSubmissionFile.SetFileName]
//   - [PLSubmissionFile.ICloudUploadEnabled]
//   - [PLSubmissionFile.SetICloudUploadEnabled]
type PLSubmissionFile struct {
	objectivec.Object
}

// PLSubmissionFileFromID constructs a [PLSubmissionFile] from an objc.ID.
func PLSubmissionFileFromID(id objc.ID) PLSubmissionFile {
	return PLSubmissionFile{objectivec.Object{ID: id}}
}

// Ensure PLSubmissionFile implements IPLSubmissionFile.
var _ IPLSubmissionFile = PLSubmissionFile{}

// An interface definition for the [PLSubmissionFile] class.
//
// # Methods
//
//   - [IPLSubmissionFile.FileType]
//   - [IPLSubmissionFile.FilePath]
//   - [IPLSubmissionFile.Submit]
//   - [IPLSubmissionFile.FileExtension]
//   - [IPLSubmissionFile.CreateTagFileWithPathWithInfo]
//   - [IPLSubmissionFile.SubmitLogToiCloudWithWithCompress]
//   - [IPLSubmissionFile.CleanupTmpDirectory]
//   - [IPLSubmissionFile.CreateTagFileWithPath]
//   - [IPLSubmissionFile.DecorateFile]
//   - [IPLSubmissionFile.DecorateFileAtPath]
//   - [IPLSubmissionFile.LogSubmissionResultToCAWithErrorTypeWithFileTypeWithOverrideKeys]
//   - [IPLSubmissionFile.SetFileNameWithSubmissionTypeWithID]
//   - [IPLSubmissionFile.SubmitLogToDAWithBugType]
//   - [IPLSubmissionFile.SubmitLogToiCloudWithCompressWithCompress]
//   - [IPLSubmissionFile.InitWithConfig]
//   - [IPLSubmissionFile.TaskingConfig]
//   - [IPLSubmissionFile.SetTaskingConfig]
//   - [IPLSubmissionFile.Directory]
//   - [IPLSubmissionFile.SetDirectory]
//   - [IPLSubmissionFile.FileName]
//   - [IPLSubmissionFile.SetFileName]
//   - [IPLSubmissionFile.ICloudUploadEnabled]
//   - [IPLSubmissionFile.SetICloudUploadEnabled]
type IPLSubmissionFile interface {
	objectivec.IObject

	// Topic: Methods

	FileType() objectivec.IObject
	FilePath() objectivec.IObject
	Submit()
	FileExtension() objectivec.IObject
	CreateTagFileWithPathWithInfo(path objectivec.IObject, info objectivec.IObject) bool
	SubmitLogToiCloudWithWithCompress(cloud objectivec.IObject, compress bool)
	CleanupTmpDirectory()
	CreateTagFileWithPath(path objectivec.IObject) bool
	DecorateFile()
	DecorateFileAtPath(path objectivec.IObject)
	LogSubmissionResultToCAWithErrorTypeWithFileTypeWithOverrideKeys(type_ int, type_2 objectivec.IObject, keys objectivec.IObject)
	SetFileNameWithSubmissionTypeWithID(type_ objectivec.IObject, id objectivec.IObject)
	SubmitLogToDAWithBugType(type_ objectivec.IObject) int
	SubmitLogToiCloudWithCompressWithCompress(compress bool)
	InitWithConfig(config objectivec.IObject) PLSubmissionFile
	TaskingConfig() IPLSubmissionConfig
	SetTaskingConfig(value IPLSubmissionConfig)
	Directory() string
	SetDirectory(value string)
	FileName() string
	SetFileName(value string)
	ICloudUploadEnabled() bool
	SetICloudUploadEnabled(value bool)
}

// Init initializes the instance.
func (p PLSubmissionFile) Init() PLSubmissionFile {
	rv := objc.SendIfResponds[PLSubmissionFile](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissionFile) Autorelease() PLSubmissionFile {
	rv := objc.SendIfResponds[PLSubmissionFile](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissionFile creates a new PLSubmissionFile instance.
func NewPLSubmissionFile() PLSubmissionFile {
	class := getPLSubmissionFileClass()
	rv := objc.SendIfResponds[PLSubmissionFile](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSubmissionFileWithConfig(config objectivec.IObject) PLSubmissionFile {
	instance := getPLSubmissionFileClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return PLSubmissionFileFromID(rv)
}

func (p PLSubmissionFile) FileType() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fileType"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFile) FilePath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("filePath"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFile) Submit() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submit"))
}
func (p PLSubmissionFile) FileExtension() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fileExtension"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFile) CreateTagFileWithPathWithInfo(path objectivec.IObject, info objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("createTagFileWithPath:withInfo:"), path, info)
	return rv
}
func (p PLSubmissionFile) SubmitLogToiCloudWithWithCompress(cloud objectivec.IObject, compress bool) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submitLogToiCloud:WithCompress:"), cloud, compress)
}
func (p PLSubmissionFile) CleanupTmpDirectory() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("cleanupTmpDirectory"))
}
func (p PLSubmissionFile) CreateTagFileWithPath(path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("createTagFileWithPath:"), path)
	return rv
}
func (p PLSubmissionFile) DecorateFile() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("decorateFile"))
}
func (p PLSubmissionFile) DecorateFileAtPath(path objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("decorateFileAtPath:"), path)
}
func (p PLSubmissionFile) LogSubmissionResultToCAWithErrorTypeWithFileTypeWithOverrideKeys(type_ int, type_2 objectivec.IObject, keys objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("logSubmissionResultToCAWithErrorType:withFileType:withOverrideKeys:"), type_, type_2, keys)
}
func (p PLSubmissionFile) SetFileNameWithSubmissionTypeWithID(type_ objectivec.IObject, id objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("setFileNameWithSubmissionType:withID:"), type_, id)
}
func (p PLSubmissionFile) SubmitLogToDAWithBugType(type_ objectivec.IObject) int {
	rv := objc.SendIfResponds[int](p.ID, objc.Sel("submitLogToDAWithBugType:"), type_)
	return rv
}
func (p PLSubmissionFile) SubmitLogToiCloudWithCompressWithCompress(compress bool) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("submitLogToiCloudWithCompress:"), compress)
}
func (p PLSubmissionFile) InitWithConfig(config objectivec.IObject) PLSubmissionFile {
	rv := objc.SendIfResponds[PLSubmissionFile](p.ID, objc.Sel("initWithConfig:"), config)
	return rv
}

func (p PLSubmissionFile) TaskingConfig() IPLSubmissionConfig {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("taskingConfig"))
	return PLSubmissionConfigFromID(objc.ID(rv))
}
func (p PLSubmissionFile) SetTaskingConfig(value IPLSubmissionConfig) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTaskingConfig:"), value)
}
func (p PLSubmissionFile) Directory() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("directory"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionFile) SetDirectory(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setDirectory:"), objc.String(value))
}
func (p PLSubmissionFile) FileName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("fileName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSubmissionFile) SetFileName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setFileName:"), objc.String(value))
}
func (p PLSubmissionFile) ICloudUploadEnabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("iCloudUploadEnabled"))
	return rv
}
func (p PLSubmissionFile) SetICloudUploadEnabled(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setICloudUploadEnabled:"), value)
}
