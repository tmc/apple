# coreml-inspect

Loads a CoreML model (`.mlmodelc`, `.mlmodel`, or `.mlpackage`) and prints its
input/output feature schemas, multi-array/image constraints, and metadata as
JSON. Uncompiled models are compiled on the fly before loading.

## Usage

```sh
go run ./examples/coreml/coreml-inspect /path/to/Model.mlpackage
```

Or install as a prefixed binary:

```sh
go install ./examples/coreml/coreml-inspect
coreml-inspect /path/to/Model.mlmodelc
```
