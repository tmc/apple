//go:build darwin

package ane

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/appleneuralengine"
)

// Compile compiles a model and returns a ready-to-evaluate Model.
func (c *Client) Compile(opts CompileOptions) (*Model, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, fmt.Errorf("ane: client closed")
	}
	c.mu.Unlock()

	if opts.QoS == 0 {
		opts.QoS = 21
	}

	switch opts.ModelType {
	case ModelTypeMIL:
		k, err := compileMIL(c, opts)
		if err != nil {
			return nil, err
		}
		c.compiles.Add(1)
		return k, nil
	case ModelTypePackage:
		k, err := compilePackage(c, opts)
		if err != nil {
			return nil, err
		}
		c.compiles.Add(1)
		return k, nil
	default:
		return nil, fmt.Errorf("ane: unknown model type %d", opts.ModelType)
	}
}

func compileMIL(c *Client, opts CompileOptions) (*Model, error) {
	// Objects from +classWith... factories are autoreleased, and a Go process
	// has no pool of its own, so without this one they would live until exit
	// and the model would hold its program instance even after unload. The
	// device permits about fifteen live program instances, so leaking them
	// makes the sixteenth compile in a process fail with 0x50004.
	// retainObjects claims what the returned Model keeps.
	defer drainPool(newPool())

	// Build the network text as NSData.
	networkText := foundation.NewDataFromBytes(opts.MILText)

	// Build the weights dictionary. Weightless MIL still expects an empty
	// dictionary here; passing nil can fail descriptor creation for ops like
	// softmax.
	weightFiles, err := compileWeightFiles(opts)
	if err != nil {
		return nil, &ANEError{Op: "compile", Err: err}
	}
	weightsDict := buildWeightsDict(weightFiles)

	// Create the model descriptor.
	descClass := appleneuralengine.GetANEInMemoryModelDescriptorClass()
	descObj := descClass.ModelWithMILTextWeightsOptionsPlist(networkText, weightsDict, nil)
	if descObj == nil || descObj.GetID() == 0 {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("failed to create model descriptor")}
	}

	// Create the in-memory model from the descriptor.
	modelClass := appleneuralengine.GetANEInMemoryModelClass()
	modelObj := modelClass.InMemoryModelWithDescriptor(descObj)
	if modelObj == nil || modelObj.GetID() == 0 {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("failed to create in-memory model")}
	}
	model := appleneuralengine.ANEInMemoryModelFromID(modelObj.GetID())

	// A non-zero mask did not yield counters when this project measured it,
	// and per the source paper may cause the load to be rejected; neither is
	// verified here. See CompileOptions.PerfStatsMask.
	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
	}

	// Pre-populate the temp directory that the Espresso IR translator expects.
	// The directory is a few hundred megabytes for a large model, so ownership
	// passes to the Model below and Close removes it; every path that does not
	// reach the Model removes it here.
	tmpDir, err := prepopulateTempDir(model, opts.MILText, weightFiles)
	if err != nil {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("pre-populate temp dir: %w", err)}
	}
	keepTmpDir := false
	defer func() {
		if !keepTmpDir {
			os.RemoveAll(tmpDir)
		}
	}()

	emptyOpts := foundation.NewNSMutableDictionary()

	// Compile.
	ok, err := model.CompileWithQoSOptionsError(opts.QoS, emptyOpts)
	if err != nil || !ok {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("compile failed: %w", err)}
	}

	// Re-set mask before load; compile preserves it but load clears it.
	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
	}

	// Load (with one retry after 100ms).
	ok, err = model.LoadWithQoSOptionsError(opts.QoS, emptyOpts)
	if err != nil || !ok {
		time.Sleep(100 * time.Millisecond)
		if opts.PerfStatsMask != 0 {
			model.SetPerfStatsMask(opts.PerfStatsMask)
		}
		ok, err = model.LoadWithQoSOptionsError(opts.QoS, emptyOpts)
		if err != nil || !ok {
			return nil, &ANEError{Op: "load", Err: fmt.Errorf("load failed: %w", err)}
		}
	}

	// Re-set mask after load on both the wrapper and inner model.
	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
		if inner := model.Model(); inner != nil {
			inner.SetPerfStatsMask(opts.PerfStatsMask)
		}
	}

	// Parse model attributes to get the compiled tensor layouts.
	aneModel := model.Model()
	if aneModel == nil {
		model.UnloadWithQoSError(opts.QoS)
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("in-memory model has no underlying ANEModel after compile")}
	}
	inputLayouts, outputLayouts, err := parseModelLayouts(aneModel.ModelAttributes())
	if err != nil {
		model.UnloadWithQoSError(opts.QoS)
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("parse model layouts: %w", err)}
	}

	// Create surfaces and request using model-driven layouts.
	request, inputs, outputs, err := createRequestAndSurfaces(inputLayouts, outputLayouts)
	if err != nil {
		model.UnloadWithQoSError(opts.QoS)
		return nil, err
	}

	// Map IOSurfaces.
	ok, err = model.MapIOSurfacesWithRequestCacheInferenceError(request, true)
	if err != nil || !ok {
		ok, err = model.MapIOSurfacesWithRequestCacheInferenceError(request, false)
		if err != nil || !ok {
			releaseSurfaces(inputs)
			releaseSurfaces(outputs)
			model.UnloadWithQoSError(opts.QoS)
			return nil, &ANEError{Op: "map", Err: fmt.Errorf("map IOSurfaces failed: %w", err)}
		}
	}

	m := &Model{
		client:        c,
		modelType:     ModelTypeMIL,
		qos:           opts.QoS,
		inMemModel:    model,
		tmpDir:        tmpDir,
		request:       request,
		inputs:        inputs,
		outputs:       outputs,
		perfStatsMask: opts.PerfStatsMask,
		inputLayouts:  inputLayouts,
		outputLayouts: outputLayouts,
		mapped:        true,
	}
	m.retainObjects()
	keepTmpDir = true
	runtime.SetFinalizer(m, (*Model).Close)
	return m, nil
}

func compileWeightFiles(opts CompileOptions) ([]WeightFile, error) {
	files := make([]WeightFile, 0, len(opts.WeightFiles)+1)
	if len(opts.WeightBlob) > 0 {
		path := opts.WeightPath
		if path == "" {
			path = "@model_path/weights/weight.bin"
		}
		files = append(files, WeightFile{Path: path, Blob: opts.WeightBlob})
	}
	files = append(files, opts.WeightFiles...)

	seen := make(map[string]struct{}, len(files))
	for i := range files {
		wf := &files[i]
		if wf.Blob == nil || len(wf.Blob) == 0 {
			return nil, fmt.Errorf("weight file %q has empty blob", wf.Path)
		}
		rel, err := cleanWeightPath(wf.Path)
		if err != nil {
			return nil, fmt.Errorf("weight file %q: %w", wf.Path, err)
		}
		canonical := "@model_path/" + rel
		if _, ok := seen[canonical]; ok {
			return nil, fmt.Errorf("duplicate weight path %q", wf.Path)
		}
		seen[canonical] = struct{}{}
	}
	return files, nil
}

func cleanWeightPath(p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("empty path")
	}
	const prefix = "@model_path/"
	if !strings.HasPrefix(p, prefix) {
		return "", fmt.Errorf("must start with %q", prefix)
	}
	rel := p[len(prefix):]
	if rel == "" {
		return "", fmt.Errorf("path points to root")
	}
	if strings.Contains(rel, "\\") {
		return "", fmt.Errorf("path contains backslashes")
	}
	cleaned := path.Clean(rel)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("path escapes root")
	}
	parts := strings.Split(cleaned, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("invalid path segment %q", part)
		}
	}
	return cleaned, nil
}

// validatePackageBundle rejects .mlmodelc bundles that contain model.mil
// without an Espresso IR network (model.espresso.net). _ANEEspressoIRTranslator
// requires an Espresso IR net for package-backed models; MIL-only bundles
// produced by pure-Go mlprogram compilation fail to load on the ANE package
// path and must instead use ModelTypeMIL or an Espresso-backed bundle.
func validatePackageBundle(packagePath string) error {
	info, err := os.Stat(filepath.Join(packagePath, "model.mil"))
	if err != nil || info.IsDir() {
		return nil
	}
	if _, err := os.Stat(filepath.Join(packagePath, "model.espresso.net")); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("package %s contains model.mil without model.espresso.net: ModelTypePackage requires an Espresso IR bundle; use ModelTypeMIL for in-memory MIL compilation or compile a NeuralNetwork model with x/coremlcompiler/nnproto and coremlcompiler.CompileMLModelAtURL", packagePath)
	}
	return nil
}

func compilePackage(c *Client, opts CompileOptions) (*Model, error) {
	// Objects from +classWith... factories are autoreleased, and a Go process
	// has no pool of its own, so without this one they would live until exit
	// and the model would hold its program instance even after unload. The
	// device permits about fifteen live program instances, so leaking them
	// makes the sixteenth compile in a process fail with 0x50004.
	// retainObjects claims what the returned Model keeps.
	defer drainPool(newPool())

	if opts.PackagePath == "" {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("PackagePath is required for ModelTypePackage")}
	}
	if err := validatePackageBundle(opts.PackagePath); err != nil {
		return nil, &ANEError{Op: "compile", Err: err}
	}

	modelKey := opts.ModelKey
	if modelKey == "" {
		modelKey = "s"
	}

	// Create the model from the package path.
	modelURL := foundation.NewURLFileURLWithPath(opts.PackagePath)
	modelClass := appleneuralengine.GetANEModelClass()
	keyObj := foundation.NewStringWithString(modelKey)
	modelObj := modelClass.ModelAtURLKey(modelURL, keyObj)
	if modelObj == nil || modelObj.GetID() == 0 {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("failed to create model from %s", opts.PackagePath)}
	}
	model := appleneuralengine.ANEModelFromID(modelObj.GetID())

	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
	}

	aneClient := packageClient(c.aneClient)
	emptyOpts := foundation.NewNSMutableDictionary()

	// Compile.
	ok, err := aneClient.CompileModelOptionsQosError(model, emptyOpts, opts.QoS)
	if err != nil || !ok {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("compile failed: %w", err)}
	}

	// Re-set mask before load.
	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
	}

	// Load (with one retry after 100ms).
	ok, err = aneClient.LoadModelOptionsQosError(model, emptyOpts, opts.QoS)
	if err != nil || !ok {
		time.Sleep(100 * time.Millisecond)
		if opts.PerfStatsMask != 0 {
			model.SetPerfStatsMask(opts.PerfStatsMask)
		}
		ok, err = aneClient.LoadModelOptionsQosError(model, emptyOpts, opts.QoS)
		if err != nil || !ok {
			return nil, &ANEError{Op: "load", Err: fmt.Errorf("load failed: %w", err)}
		}
	}

	// Re-set mask after load.
	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
	}

	// Parse model attributes to get the compiled tensor layouts.
	inputLayouts, outputLayouts, err := parseModelLayouts(model.ModelAttributes())
	if err != nil {
		aneClient.UnloadModelOptionsQosError(model, nil, opts.QoS)
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("parse model layouts: %w", err)}
	}

	// Create surfaces and request.
	request, inputs, outputs, err := createRequestAndSurfaces(inputLayouts, outputLayouts)
	if err != nil {
		aneClient.UnloadModelOptionsQosError(model, nil, opts.QoS)
		return nil, err
	}

	// Map IOSurfaces.
	ok, err = aneClient.MapIOSurfacesWithModelRequestCacheInferenceError(model, request, true)
	if err != nil || !ok {
		ok, err = aneClient.MapIOSurfacesWithModelRequestCacheInferenceError(model, request, false)
		if err != nil || !ok {
			releaseSurfaces(inputs)
			releaseSurfaces(outputs)
			aneClient.UnloadModelOptionsQosError(model, nil, opts.QoS)
			return nil, &ANEError{Op: "map", Err: fmt.Errorf("map IOSurfaces failed: %w", err)}
		}
	}

	m := &Model{
		client:        c,
		modelType:     ModelTypePackage,
		qos:           opts.QoS,
		aneModel:      model,
		aneClient:     aneClient,
		request:       request,
		inputs:        inputs,
		outputs:       outputs,
		perfStatsMask: opts.PerfStatsMask,
		inputLayouts:  inputLayouts,
		outputLayouts: outputLayouts,
		mapped:        true,
	}
	m.retainObjects()
	runtime.SetFinalizer(m, (*Model).Close)
	return m, nil
}

// parseModelLayouts extracts tensor layouts from the compiled model's attributes.
// The attributes dictionary contains NetworkStatusList with LiveInputList and
// LiveOutputList, each entry having Channels, Width, Height, PlaneStride,
// RowStride, and Type fields.
func parseModelLayouts(attrs foundation.INSDictionary) ([]TensorLayout, []TensorLayout, error) {
	if attrs == nil || attrs.GetID() == 0 {
		return nil, nil, fmt.Errorf("model attributes are nil")
	}

	// Get NetworkStatusList (NSArray of NSDictionary).
	netListObj := dictGet(attrs, "NetworkStatusList")
	if netListObj == 0 {
		return nil, nil, fmt.Errorf("no NetworkStatusList in model attributes")
	}
	netList := foundation.NSArrayFromID(netListObj)
	if netList.Count() == 0 {
		return nil, nil, fmt.Errorf("empty NetworkStatusList")
	}

	// Use the first procedure's layout.
	proc := netList.ObjectAtIndex(0)
	inputSymbols, outputSymbols, err := parseProcedureSymbolMaps(attrs)
	if err != nil {
		return nil, nil, err
	}

	// Parse LiveInputList.
	inputListID := dictGet(proc, "LiveInputList")
	if inputListID == 0 {
		return nil, nil, fmt.Errorf("no LiveInputList in model attributes")
	}
	inputList := foundation.NSArrayFromID(inputListID)
	inputLayouts := make([]TensorLayout, inputList.Count())
	for i := uint(0); i < inputList.Count(); i++ {
		entry := inputList.ObjectAtIndex(i)
		l := parseTensorEntry(entry, inputSymbols)
		if err := validateLayout(l); err != nil {
			return nil, nil, fmt.Errorf("%w: input[%d]: %v", ErrUnsupportedLayout, i, err)
		}
		inputLayouts[i] = l
	}

	// Parse LiveOutputList.
	outputListID := dictGet(proc, "LiveOutputList")
	if outputListID == 0 {
		return nil, nil, fmt.Errorf("no LiveOutputList in model attributes")
	}
	outputList := foundation.NSArrayFromID(outputListID)
	outputLayouts := make([]TensorLayout, outputList.Count())
	for i := uint(0); i < outputList.Count(); i++ {
		entry := outputList.ObjectAtIndex(i)
		l := parseTensorEntry(entry, outputSymbols)
		if err := validateLayout(l); err != nil {
			return nil, nil, fmt.Errorf("%w: output[%d]: %v", ErrUnsupportedLayout, i, err)
		}
		outputLayouts[i] = l
	}

	return inputLayouts, outputLayouts, nil
}

// parseTensorEntry extracts a TensorLayout from a single LiveInputList/LiveOutputList entry.
func parseTensorEntry(entry objectivec.IObject, symbolIndices map[string]int) TensorLayout {
	channels := dictGetInt(entry, "Channels")
	width := dictGetInt(entry, "Width")
	height := dictGetInt(entry, "Height")
	planeStride := dictGetInt(entry, "PlaneStride")
	rowStride := dictGetInt(entry, "RowStride")
	typeName := dictGetString(entry, "Type")
	name := dictGetString(entry, "Name")
	symbol := dictGetString(entry, "Symbol")

	elemSize := 2 // fp16 default
	if typeName == "Float32" {
		elemSize = 4
	}

	symbolIndex := -1
	switch {
	case symbol != "":
		if idx, ok := symbolIndices[symbol]; ok {
			symbolIndex = idx
		}
	case name != "":
		if idx, ok := symbolIndices[name]; ok {
			symbolIndex = idx
		}
	}

	return TensorLayout{
		Channels:    channels,
		Width:       width,
		Height:      height,
		ElemSize:    elemSize,
		RowStride:   rowStride,
		PlaneStride: planeStride,
		Name:        name,
		Symbol:      symbol,
		SymbolIndex: symbolIndex,
	}
}

func parseProcedureSymbolMaps(attrs foundation.INSDictionary) (map[string]int, map[string]int, error) {
	descID := dictGet(attrs, "ANEFModelDescription")
	if descID == 0 {
		return nil, nil, nil
	}
	desc := objectivec.ObjectFromID(descID)
	return symbolPositions(stringArrayForKey(desc, "kANEFModelInputSymbolsArrayKey")),
		symbolPositions(stringArrayForKey(desc, "kANEFModelOutputSymbolsArrayKey")),
		nil
}

func stringArrayForKey(dict objectivec.IObject, key string) []string {
	id := dictGet(dict, key)
	if id == 0 {
		return nil
	}
	arr := foundation.NSArrayFromID(id)
	out := make([]string, 0, arr.Count())
	for i := uint(0); i < arr.Count(); i++ {
		out = append(out, foundation.NSStringFromID(arr.ObjectAtIndex(i).GetID()).String())
	}
	return out
}

func symbolPositions(names []string) map[string]int {
	out := make(map[string]int, len(names))
	for i, name := range names {
		out[name] = i
	}
	return out
}

// dictGet returns the objc.ID for a string key in a dictionary, or 0 if not found.
func dictGet(dict objectivec.IObject, key string) objc.ID {
	return objc.Send[objc.ID](dict.GetID(), objc.Sel("objectForKey:"), objc.String(key))
}

// dictGetInt returns the int value for a string key in a dictionary, or 0 if not found.
func dictGetInt(dict objectivec.IObject, key string) int {
	id := dictGet(dict, key)
	if id == 0 {
		return 0
	}
	return int(foundation.NSNumberFromID(id).IntValue())
}

// dictGetString returns the string value for a string key in a dictionary, or "" if not found.
func dictGetString(dict objectivec.IObject, key string) string {
	id := dictGet(dict, key)
	if id == 0 {
		return ""
	}
	return foundation.NSStringFromID(id).UTF8String()
}

// newPerfStats creates a valid ANEPerformanceStats via the class factory.
func newPerfStats() appleneuralengine.ANEPerformanceStats {
	cls := appleneuralengine.GetANEPerformanceStatsClass()
	obj := cls.StatsWithHardwareExecutionNS(0)
	return appleneuralengine.ANEPerformanceStatsFromID(obj.GetID())
}

func releaseSurfaces(refs []coregraphics.IOSurfaceRef) {
	for _, ref := range refs {
		cfRelease(uintptr(ref))
	}
}

// createRequestAndSurfaces creates IOSurfaces from model-driven layouts
// and wraps them in an ANERequest.
func createRequestAndSurfaces(inputLayouts, outputLayouts []TensorLayout) (appleneuralengine.ANERequest, []coregraphics.IOSurfaceRef, []coregraphics.IOSurfaceRef, error) {
	if len(inputLayouts) == 0 || len(outputLayouts) == 0 {
		return appleneuralengine.ANERequest{}, nil, nil, &ANEError{Op: "map", Err: fmt.Errorf("input and output layouts must be specified")}
	}

	// Create input IOSurfaces.
	inputs := make([]coregraphics.IOSurfaceRef, len(inputLayouts))
	for i, layout := range inputLayouts {
		ref, err := createSurfaceForLayout(layout)
		if err != nil {
			releaseSurfaces(inputs[:i])
			return appleneuralengine.ANERequest{}, nil, nil, &ANEError{Op: "map", Err: err}
		}
		inputs[i] = ref
	}

	// Create output IOSurfaces.
	outputs := make([]coregraphics.IOSurfaceRef, len(outputLayouts))
	for i, layout := range outputLayouts {
		ref, err := createSurfaceForLayout(layout)
		if err != nil {
			releaseSurfaces(inputs)
			releaseSurfaces(outputs[:i])
			return appleneuralengine.ANERequest{}, nil, nil, &ANEError{Op: "map", Err: err}
		}
		outputs[i] = ref
	}

	request, err := buildRequest(inputs, outputs, inputLayouts, outputLayouts)
	if err != nil {
		releaseSurfaces(inputs)
		releaseSurfaces(outputs)
		return appleneuralengine.ANERequest{}, nil, nil, err
	}
	return request, inputs, outputs, nil
}

// buildRequest wraps existing IOSurfaces in an ANERequest.
//
// The request holds ANEIOSurfaceObject wrappers built here, not the Go slices,
// so it is a snapshot: changing which surface a Model names does not reach an
// already-built request. Rebinding a surface after compilation therefore means
// building a new request, which is what [ShareSurface] does.
func buildRequest(inputs, outputs []coregraphics.IOSurfaceRef, inputLayouts, outputLayouts []TensorLayout) (appleneuralengine.ANERequest, error) {
	ioClass := appleneuralengine.GetANEIOSurfaceObjectClass()

	inputArr := foundation.NewNSMutableArray()
	inputIdxArr := foundation.NewNSMutableArray()
	for i, ref := range inputs {
		inputArr.AddObject(ioClass.ObjectWithIOSurface(iosurface.IOSurfaceRef(ref)))
		symbolIndex := i
		if inputLayouts[i].SymbolIndex >= 0 {
			symbolIndex = inputLayouts[i].SymbolIndex
		}
		inputIdxArr.AddObject(foundation.GetNSNumberClass().NumberWithInt(int32(symbolIndex)))
	}

	outputArr := foundation.NewNSMutableArray()
	outputIdxArr := foundation.NewNSMutableArray()
	for i, ref := range outputs {
		outputArr.AddObject(ioClass.ObjectWithIOSurface(iosurface.IOSurfaceRef(ref)))
		symbolIndex := i
		if outputLayouts[i].SymbolIndex >= 0 {
			symbolIndex = outputLayouts[i].SymbolIndex
		}
		outputIdxArr.AddObject(foundation.GetNSNumberClass().NumberWithInt(int32(symbolIndex)))
	}

	procIdx := foundation.GetNSNumberClass().NumberWithInt(0)
	txnHandle := foundation.GetNSNumberClass().NumberWithUnsignedLongLong(1)

	// Build the request.
	reqClass := appleneuralengine.GetANERequestClass()
	reqObj := reqClass.RequestWithInputsInputIndicesOutputsOutputIndicesWeightsBufferPerfStatsProcedureIndexSharedEventsTransactionHandle(
		inputArr,
		inputIdxArr,
		outputArr,
		outputIdxArr,
		nil, // weightsBuffer
		nil, // perfStats — attached per-eval via SetPerfStats
		procIdx,
		nil, // sharedEvents — attached per-eval
		txnHandle,
	)
	if reqObj == nil || reqObj.GetID() == 0 {
		reqObj = reqClass.RequestWithInputsInputIndicesOutputsOutputIndicesWeightsBufferPerfStatsProcedureIndex(
			inputArr,
			inputIdxArr,
			outputArr,
			outputIdxArr,
			nil, // weightsBuffer
			nil, // perfStats — attached per-eval via SetPerfStats
			procIdx,
		)
	}
	if reqObj == nil || reqObj.GetID() == 0 {
		return appleneuralengine.ANERequest{}, &ANEError{Op: "map", Err: fmt.Errorf("failed to create request")}
	}
	request := appleneuralengine.ANERequestFromID(reqObj.GetID())
	if request.TransactionHandle().GetID() == 0 {
		request.SetTransactionHandle(txnHandle)
	}

	return request, nil
}

// prepopulateTempDir writes the MIL text and weight blobs to the temp directory
// that the ANE compiler's Espresso IR translator expects to find them at.
// It returns the directory, which the caller owns and must remove.
func prepopulateTempDir(model appleneuralengine.ANEInMemoryModel, milText []byte, weightFiles []WeightFile) (string, error) {
	hexID := model.HexStringIdentifier()
	if hexID == "" {
		return "", fmt.Errorf("model has no hex identifier")
	}

	tmpDir := filepath.Join(os.TempDir(), hexID)

	weightsDir := filepath.Join(tmpDir, "weights")
	if err := os.MkdirAll(weightsDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir %s: %w", weightsDir, err)
	}

	milPath := filepath.Join(tmpDir, "model.mil")
	if err := os.WriteFile(milPath, milText, 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", milPath, err)
	}

	for _, wf := range weightFiles {
		relPath, err := cleanWeightPath(wf.Path)
		if err != nil {
			return "", fmt.Errorf("invalid weight path %q: %w", wf.Path, err)
		}
		blobPath := filepath.Join(tmpDir, filepath.FromSlash(relPath))
		relToTmp, err := filepath.Rel(tmpDir, blobPath)
		if err != nil || relToTmp == ".." || strings.HasPrefix(relToTmp, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("weight path %q escapes temp directory %s", wf.Path, tmpDir)
		}
		blobDir := filepath.Dir(blobPath)
		if err := os.MkdirAll(blobDir, 0o755); err != nil {
			return "", fmt.Errorf("mkdir %s: %w", blobDir, err)
		}
		if err := os.WriteFile(blobPath, wf.Blob, 0o644); err != nil {
			return "", fmt.Errorf("write %s: %w", blobPath, err)
		}
	}

	return tmpDir, nil
}

// validateLayout checks that a TensorLayout has valid dimensions and alignment.
func validateLayout(l TensorLayout) error {
	if l.Channels <= 0 || l.Width <= 0 || l.Height <= 0 {
		return fmt.Errorf("invalid dimensions: C=%d H=%d W=%d", l.Channels, l.Height, l.Width)
	}
	if l.ElemSize != 2 && l.ElemSize != 4 {
		return fmt.Errorf("unsupported element size %d (want 2 or 4)", l.ElemSize)
	}
	if l.RowStride%64 != 0 {
		return fmt.Errorf("RowStride %d is not 64-byte aligned", l.RowStride)
	}
	minStride := RowStrideFor(l.Width, l.ElemSize)
	if l.RowStride < minStride {
		return fmt.Errorf("RowStride %d < minimum %d for Width=%d ElemSize=%d", l.RowStride, minStride, l.Width, l.ElemSize)
	}
	expectedPlane := l.Height * l.RowStride
	if l.PlaneStride < expectedPlane {
		return fmt.Errorf("PlaneStride %d < Height*RowStride (%d*%d = %d)", l.PlaneStride, l.Height, l.RowStride, expectedPlane)
	}
	return nil
}

// CompileWithStats compiles a model and returns a Model along with compilation timing.
func (c *Client) CompileWithStats(opts CompileOptions) (*Model, CompileStats, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, CompileStats{}, fmt.Errorf("ane: client closed")
	}
	c.mu.Unlock()

	if opts.QoS == 0 {
		opts.QoS = 21
	}

	totalStart := time.Now()
	var cs CompileStats

	switch opts.ModelType {
	case ModelTypeMIL:
		k, err := compileMILWithStats(c, opts, &cs)
		if err != nil {
			return nil, CompileStats{}, err
		}
		cs.TotalNS = time.Since(totalStart).Nanoseconds()
		c.compiles.Add(1)
		return k, cs, nil
	case ModelTypePackage:
		k, err := compilePackageWithStats(c, opts, &cs)
		if err != nil {
			return nil, CompileStats{}, err
		}
		cs.TotalNS = time.Since(totalStart).Nanoseconds()
		c.compiles.Add(1)
		return k, cs, nil
	default:
		return nil, CompileStats{}, fmt.Errorf("ane: unknown model type %d", opts.ModelType)
	}
}

func compileMILWithStats(c *Client, opts CompileOptions, cs *CompileStats) (*Model, error) {
	// Objects from +classWith... factories are autoreleased, and a Go process
	// has no pool of its own, so without this one they would live until exit
	// and the model would hold its program instance even after unload. The
	// device permits about fifteen live program instances, so leaking them
	// makes the sixteenth compile in a process fail with 0x50004.
	// retainObjects claims what the returned Model keeps.
	defer drainPool(newPool())

	networkText := foundation.NewDataFromBytes(opts.MILText)

	weightFiles, err := compileWeightFiles(opts)
	if err != nil {
		return nil, &ANEError{Op: "compile", Err: err}
	}
	weightsDict := buildWeightsDict(weightFiles)

	descClass := appleneuralengine.GetANEInMemoryModelDescriptorClass()
	descObj := descClass.ModelWithMILTextWeightsOptionsPlist(networkText, weightsDict, nil)
	if descObj == nil || descObj.GetID() == 0 {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("failed to create model descriptor")}
	}

	modelClass := appleneuralengine.GetANEInMemoryModelClass()
	modelObj := modelClass.InMemoryModelWithDescriptor(descObj)
	if modelObj == nil || modelObj.GetID() == 0 {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("failed to create in-memory model")}
	}
	model := appleneuralengine.ANEInMemoryModelFromID(modelObj.GetID())

	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
	}

	// The directory is a few hundred megabytes for a large model, so ownership
	// passes to the Model below and Close removes it; every path that does not
	// reach the Model removes it here.
	tmpDir, err := prepopulateTempDir(model, opts.MILText, weightFiles)
	if err != nil {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("pre-populate temp dir: %w", err)}
	}
	keepTmpDir := false
	defer func() {
		if !keepTmpDir {
			os.RemoveAll(tmpDir)
		}
	}()

	emptyOpts := foundation.NewNSMutableDictionary()

	// Compile with timing.
	compileStart := time.Now()
	ok, err := model.CompileWithQoSOptionsError(opts.QoS, emptyOpts)
	if err != nil || !ok {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("compile failed: %w", err)}
	}
	cs.CompileNS = time.Since(compileStart).Nanoseconds()

	// Re-set mask before load; load clears it.
	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
	}

	// Load with timing (with one retry after 100ms).
	loadStart := time.Now()
	ok, err = model.LoadWithQoSOptionsError(opts.QoS, emptyOpts)
	if err != nil || !ok {
		time.Sleep(100 * time.Millisecond)
		if opts.PerfStatsMask != 0 {
			model.SetPerfStatsMask(opts.PerfStatsMask)
		}
		ok, err = model.LoadWithQoSOptionsError(opts.QoS, emptyOpts)
		if err != nil || !ok {
			return nil, &ANEError{Op: "load", Err: fmt.Errorf("load failed: %w", err)}
		}
	}
	cs.LoadNS = time.Since(loadStart).Nanoseconds()

	// Re-set mask after load on both wrapper and inner model.
	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
		if inner := model.Model(); inner != nil {
			inner.SetPerfStatsMask(opts.PerfStatsMask)
		}
	}

	aneModel := model.Model()
	if aneModel == nil {
		model.UnloadWithQoSError(opts.QoS)
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("in-memory model has no underlying ANEModel after compile")}
	}
	inputLayouts, outputLayouts, err := parseModelLayouts(aneModel.ModelAttributes())
	if err != nil {
		model.UnloadWithQoSError(opts.QoS)
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("parse model layouts: %w", err)}
	}

	request, inputs, outputs, err := createRequestAndSurfaces(inputLayouts, outputLayouts)
	if err != nil {
		model.UnloadWithQoSError(opts.QoS)
		return nil, err
	}

	ok, err = model.MapIOSurfacesWithRequestCacheInferenceError(request, true)
	if err != nil || !ok {
		ok, err = model.MapIOSurfacesWithRequestCacheInferenceError(request, false)
		if err != nil || !ok {
			releaseSurfaces(inputs)
			releaseSurfaces(outputs)
			model.UnloadWithQoSError(opts.QoS)
			return nil, &ANEError{Op: "map", Err: fmt.Errorf("map IOSurfaces failed: %w", err)}
		}
	}

	m := &Model{
		client:        c,
		modelType:     ModelTypeMIL,
		qos:           opts.QoS,
		inMemModel:    model,
		tmpDir:        tmpDir,
		request:       request,
		inputs:        inputs,
		outputs:       outputs,
		perfStatsMask: opts.PerfStatsMask,
		inputLayouts:  inputLayouts,
		outputLayouts: outputLayouts,
		mapped:        true,
	}
	m.retainObjects()
	keepTmpDir = true
	runtime.SetFinalizer(m, (*Model).Close)
	return m, nil
}

func compilePackageWithStats(c *Client, opts CompileOptions, cs *CompileStats) (*Model, error) {
	// Objects from +classWith... factories are autoreleased, and a Go process
	// has no pool of its own, so without this one they would live until exit
	// and the model would hold its program instance even after unload. The
	// device permits about fifteen live program instances, so leaking them
	// makes the sixteenth compile in a process fail with 0x50004.
	// retainObjects claims what the returned Model keeps.
	defer drainPool(newPool())

	if opts.PackagePath == "" {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("PackagePath is required for ModelTypePackage")}
	}
	if err := validatePackageBundle(opts.PackagePath); err != nil {
		return nil, &ANEError{Op: "compile", Err: err}
	}

	modelKey := opts.ModelKey
	if modelKey == "" {
		modelKey = "s"
	}

	modelURL := foundation.NewURLFileURLWithPath(opts.PackagePath)
	modelClass := appleneuralengine.GetANEModelClass()
	keyObj := foundation.NewStringWithString(modelKey)
	modelObj := modelClass.ModelAtURLKey(modelURL, keyObj)
	if modelObj == nil || modelObj.GetID() == 0 {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("failed to create model from %s", opts.PackagePath)}
	}
	model := appleneuralengine.ANEModelFromID(modelObj.GetID())

	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
	}

	aneClient := packageClient(c.aneClient)
	emptyOpts := foundation.NewNSMutableDictionary()

	// Compile with timing.
	compileStart := time.Now()
	ok, err := aneClient.CompileModelOptionsQosError(model, emptyOpts, opts.QoS)
	if err != nil || !ok {
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("compile failed: %w", err)}
	}
	cs.CompileNS = time.Since(compileStart).Nanoseconds()

	// Re-set mask before load.
	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
	}

	// Load with timing (with one retry after 100ms).
	loadStart := time.Now()
	ok, err = aneClient.LoadModelOptionsQosError(model, emptyOpts, opts.QoS)
	if err != nil || !ok {
		time.Sleep(100 * time.Millisecond)
		if opts.PerfStatsMask != 0 {
			model.SetPerfStatsMask(opts.PerfStatsMask)
		}
		ok, err = aneClient.LoadModelOptionsQosError(model, emptyOpts, opts.QoS)
		if err != nil || !ok {
			return nil, &ANEError{Op: "load", Err: fmt.Errorf("load failed: %w", err)}
		}
	}
	cs.LoadNS = time.Since(loadStart).Nanoseconds()

	// Re-set mask after load.
	if opts.PerfStatsMask != 0 {
		model.SetPerfStatsMask(opts.PerfStatsMask)
	}

	inputLayouts, outputLayouts, err := parseModelLayouts(model.ModelAttributes())
	if err != nil {
		aneClient.UnloadModelOptionsQosError(model, nil, opts.QoS)
		return nil, &ANEError{Op: "compile", Err: fmt.Errorf("parse model layouts: %w", err)}
	}

	request, inputs, outputs, err := createRequestAndSurfaces(inputLayouts, outputLayouts)
	if err != nil {
		aneClient.UnloadModelOptionsQosError(model, nil, opts.QoS)
		return nil, err
	}

	ok, err = aneClient.MapIOSurfacesWithModelRequestCacheInferenceError(model, request, true)
	if err != nil || !ok {
		ok, err = aneClient.MapIOSurfacesWithModelRequestCacheInferenceError(model, request, false)
		if err != nil || !ok {
			releaseSurfaces(inputs)
			releaseSurfaces(outputs)
			aneClient.UnloadModelOptionsQosError(model, nil, opts.QoS)
			return nil, &ANEError{Op: "map", Err: fmt.Errorf("map IOSurfaces failed: %w", err)}
		}
	}

	m := &Model{
		client:        c,
		modelType:     ModelTypePackage,
		qos:           opts.QoS,
		aneModel:      model,
		aneClient:     aneClient,
		request:       request,
		inputs:        inputs,
		outputs:       outputs,
		perfStatsMask: opts.PerfStatsMask,
		inputLayouts:  inputLayouts,
		outputLayouts: outputLayouts,
		mapped:        true,
	}
	m.retainObjects()
	runtime.SetFinalizer(m, (*Model).Close)
	return m, nil
}

func packageClient(fallback appleneuralengine.ANEClient) appleneuralengine.ANEClient {
	if c := appleneuralengine.GetANEClientClass().SharedConnection(); c.ID != 0 {
		return c
	}
	return fallback
}

// buildWeightsDict creates an NSDictionary
// { path: { "offset": 0, relPath: blob }, ... }.
//
// On macOS 27.2.1 (26B131), _ANEInMemoryModelDescriptor computes perFileHashes
// keyed by each inner dictionary's NSData key and _ANEInMemoryModel writes each
// blob to <tmpDir>/<innerKey>. Using a constant key like "data" causes multiple
// weight files to collide in perFileHashes and on disk, failing ANECompilerService
// verifyBundleAtPath with a TOCTOU hash mismatch. Keying each blob by its
// bundle-relative path (e.g. "weights/w0.bin") keeps every file distinct and
// matches the layout written by prepopulateTempDir.
func buildWeightsDict(files []WeightFile) objectivec.IObject {
	outer := foundation.NewNSMutableDictionary()
	for _, wf := range files {
		data := foundation.NewDataFromBytes(wf.Blob)
		offset := foundation.GetNSNumberClass().NumberWithInt(0)

		dataKey := "data"
		if rel, err := cleanWeightPath(wf.Path); err == nil {
			dataKey = rel
		}
		inner := foundation.NewNSMutableDictionary()
		if dataKey != "offset" {
			inner.SetObjectForKey(offset, foundation.NSCopyingObject{Object: objectivec.Object{ID: objc.String("offset")}})
		}
		inner.SetObjectForKey(data, foundation.NSCopyingObject{Object: objectivec.Object{ID: objc.String(dataKey)}})
		outer.SetObjectForKey(inner, foundation.NSCopyingObject{Object: objectivec.Object{ID: objc.String(wf.Path)}})
	}

	return outer
}

// newPool opens an autorelease pool. A Go process has none of its own, so the
// objects the ANE factory methods hand back would otherwise live until exit.
//
// A pool belongs to the thread that pushed it, and draining one from another
// thread walks a stack that thread does not own; the goroutine is pinned until
// drainPool so the compile in between cannot migrate.
func newPool() foundation.NSAutoreleasePool {
	runtime.LockOSThread()
	return foundation.GetNSAutoreleasePoolClass().Alloc().Init()
}

// drainPool closes a pool opened by newPool and unpins the goroutine. The pair
// exists so callers can write defer drainPool(newPool()) on one line.
func drainPool(p foundation.NSAutoreleasePool) {
	p.Drain()
	runtime.UnlockOSThread()
}
