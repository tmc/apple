// Package coremlcompiler compiles CoreML model packages (.mlpackage)
// into compiled model bundles (.mlmodelc) without requiring xcrun or
// Apple's proprietary coremlcompiler binary.
//
// Only mlprogram models (spec version 5+) are supported. Legacy
// NeuralNetwork models must first be converted to mlprogram format
// using coremltools (convert_to="mlprogram").
//
// The compilation path converts mlprogram models: the protobuf-encoded
// MIL program is serialized to MIL text, weights are copied byte-for-byte,
// and a coremldata.bin header is generated. The resulting .mlmodelc bundle
// can be loaded directly by CoreML, but it contains model.mil without an
// Espresso IR network (model.espresso.net) and is not accepted by x/ane's
// ModelTypePackage loader. For direct ANE execution via x/ane, pass MIL text
// with ModelTypeMIL or compile a NeuralNetwork protobuf with
// x/coremlcompiler/nnproto and [CompileMLModelAtURL].
//
// Three entry points cover different use cases:
//
// [Compile] takes a .mlpackage directory or .mlmodel file on disk and
// produces a compiled .mlmodelc bundle. This is the simplest path and
// handles reading the protobuf, locating weights, and writing all
// output files:
//
//	err := coremlcompiler.Compile("model.mlpackage", "model.mlmodelc")
//
// [CompileMLProgram] accepts raw model protobuf bytes and a weight
// directory. Use this when you already have the serialized model in
// memory or need to supply the weight directory separately:
//
//	err := coremlcompiler.CompileMLProgram(protoBytes, weightDir, "model.mlmodelc")
//
// [CompileMILText] takes pre-built MIL text, a [ModelDescription], and
// an optional weight root directory. Use this when you generate MIL
// text programmatically rather than decoding it from a protobuf:
//
//	err := coremlcompiler.CompileMILText(milText, 8, desc, weightRoot, "model.mlmodelc")
//
// A MIL generator reaches [CompileMILText] through
// [TensorFeatureDescription] and [StateFeatureDescription], which build the
// [ModelDescription] from element types spelled the way MIL spells them
// ("fp16", "int32"), and [WriteWeightRoot], which lays out the weight blobs a
// program's BLOBFILE paths name. Between them a generator needs no adapter of
// its own, and this package needs no dependency on the generator.
//
// The Go types in this package model the mlprogram subset of the CoreML
// specification. Fields outside that subset, such as Model.isUpdatable or an
// input's shape flexibility, cannot be constructed from Go, but a model
// decoded from wire bytes keeps them and re-encodes them verbatim.
package coremlcompiler
