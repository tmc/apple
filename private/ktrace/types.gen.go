// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"github.com/tmc/apple/corefoundation"
)

// C struct types

// CFData
type CFData struct {
}

// CFDictionary
type CFDictionary struct {
}

// CFRuntimeBase
type CFRuntimeBase struct {
	Field1 uint64
	Field2 uint64
}

// Aotkey
type Aotkey struct {
	Field1 [32]uint8
}

// KtraceChunk
type KtraceChunk struct {
	Field1  KtraceFileRef
	Field2  uint64
	Field3  [1]uint64
	Field4  uint64
	Field5  uint32
	Field6  uint16
	Field7  uint16
	Field8  KtraceChunkRef
	Field9  KtraceChunkArray
	Field10 [1]uint64
}

// Ktrace_chunk is a type alias for KtraceChunk for use in objc.Send[T] calls.
type Ktrace_chunk = KtraceChunk

// KtraceChunkArray
type KtraceChunkArray struct {
	Field1 *KtraceChunkRef
	Field2 KtraceChunkRef
	Field3 uint64
	Field4 uint64
	Field5 uint64
	Field6 int64
	Field7 int64
}

// Ktrace_chunk_array is a type alias for KtraceChunkArray for use in objc.Send[T] calls.
type Ktrace_chunk_array = KtraceChunkArray

// KtraceConfig
type KtraceConfig struct {
	Field1  *byte
	Field2  *byte
	Field3  *byte
	Field4  [7]uint64
	Field5  [14]uint64
	Field6  [7]uint64
	Field7  int32
	Field8  uint32
	Field9  uint32
	Field10 uint32
	Field11 uint64
	Field12 uint32
}

// Ktrace_config is a type alias for KtraceConfig for use in objc.Send[T] calls.
type Ktrace_config = KtraceConfig

// KtraceFile
type KtraceFile struct {
	Field1  CFRuntimeBase
	Field2  int32
	Field3  int32
	Field4  KtraceChunkArray
	Field5  KtraceChunkArray
	Field6  KtraceChunkRef
	Field7  KtraceChunkRef
	Field8  KtraceChunkRef
	Field9  uint64
	Field10 uint64
	Field11 uint32
	Field12 Timezone
	Field13 [2]uint32
	Field14 int32
	Field15 KtraceFileRef
	Field16 corefoundation.CFDictionaryRef
	Field17 uint32
	Field18 corefoundation.CFDictionaryRef
	Field19 KtraceChunkRef
	Field20 *byte
	Field21 uint64
	Field22 func()
	Field23 func()
	Field24 func()
	Field25 int64
	Field26 int64
	Field27 bool
	Field28 bool
	Field29 bool
	Field30 bool
	Field31 bool
	Field32 bool
}

// Ktrace_file is a type alias for KtraceFile for use in objc.Send[T] calls.
type Ktrace_file = KtraceFile

// KtraceMachine
type KtraceMachine struct {
	Field1  uint64
	Field2  uint64
	Field3  uint64
	Field4  uint64
	Field5  uint64
	Field6  *byte
	Field7  *byte
	Field8  *byte
	Field9  *byte
	Field10 *byte
	Field11 *byte
	Field12 *byte
	Field13 *byte
	Field14 *byte
	Field15 *byte
	Field16 *byte
	Field17 *byte
	Field18 *uint32
	Field19 *uint64
	Field20 *uint32
	Field21 *uint32
	Field22 uint32
	Field23 uint32
	Field24 uint32
	Field25 uint32
	Field26 uint32
	Field27 uint32
	Field28 uint32
	Field29 uint32
	Field30 int32
	Field31 int32
	Field32 int32
	Field33 bool
	Field34 bool
	Field35 bool
	Field36 bool
	Field37 bool
	Field38 uint32
	Field39 corefoundation.CFDictionaryRef
}

// Ktrace_machine is a type alias for KtraceMachine for use in objc.Send[T] calls.
type Ktrace_machine = KtraceMachine

// KtraceTargetProcess
type KtraceTargetProcess struct {
	Field1 int32
}

// Ktrace_target_process is a type alias for KtraceTargetProcess for use in objc.Send[T] calls.
type Ktrace_target_process = KtraceTargetProcess

// Timezone
type Timezone struct {
	Field1 int32
	Field2 int32
}
