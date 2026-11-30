// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"unsafe"

	publicapi "github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// AVAudioFile extends [publicapi.AVAudioFile] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privavfaudio.AVAudioFile{AVAudioFile: x}
//
// # Methods
//
//   - [AVAudioFile.InitForReadingFromExtAudioFileCommonFormatInterleavedError]
//   - [AVAudioFile.InitForReadingFromExtAudioFileError]
//   - [AVAudioFile.InitSecondaryReaderFormatError]
type AVAudioFile struct {
	publicapi.AVAudioFile
}

var _ publicapi.IAVAudioFile = AVAudioFile{}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioFile) InitForReadingFromExtAudioFileCommonFormatInterleavedError(file OpaqueExtAudioFileRef, format uint64, interleaved bool) (publicapi.AVAudioFile, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("initForReadingFromExtAudioFile:commonFormat:interleaved:error:"), file, format, interleaved, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.AVAudioFile{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.AVAudioFileFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioFile) InitForReadingFromExtAudioFileError(file OpaqueExtAudioFileRef) (publicapi.AVAudioFile, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("initForReadingFromExtAudioFile:error:"), file, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.AVAudioFile{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.AVAudioFileFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVAudioFile) InitSecondaryReaderFormatError(reader objectivec.IObject, format objectivec.IObject) (publicapi.AVAudioFile, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](a.ID, objc.Sel("initSecondaryReader:format:error:"), reader, format, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.AVAudioFile{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.AVAudioFileFromID(rv), nil

}
