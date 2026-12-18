//go:build darwin

package appleneuralengine

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objc/objcinspect"
	"github.com/tmc/apple/objectivec"
)

func cStringToGo(p *byte) string {
	if p == nil {
		return ""
	}
	var b []byte
	for i := 0; ; i++ {
		c := *(*byte)(unsafe.Add(unsafe.Pointer(p), i))
		if c == 0 {
			break
		}
		b = append(b, c)
	}
	return string(b)
}

func exprString(fset *token.FileSet, expr ast.Expr) string {
	var sb strings.Builder
	_ = printer.Fprint(&sb, fset, expr)
	return sb.String()
}

// TestRuntimeStructABI verifies C struct layouts that must match the live
// AppleNeuralEngine binary ABI.
func TestRuntimeStructABI(t *testing.T) {
	if got, want := unsafe.Sizeof(VMData{}), uintptr(5928); got != want {
		t.Errorf("unsafe.Sizeof(VMData{}) = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(VMData{}.Field16), uintptr(120); got != want {
		t.Errorf("unsafe.Offsetof(VMData.Field16) = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(VMData{}.Field17), uintptr(376); got != want {
		t.Errorf("unsafe.Offsetof(VMData.Field17) = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(VMData{}.Field18), uintptr(632); got != want {
		t.Errorf("unsafe.Offsetof(VMData.Field18) = %d, want %d", got, want)
	}
	if got, want := unsafe.Sizeof(BuildVersionInfo{}), uintptr(192); got != want {
		t.Errorf("unsafe.Sizeof(BuildVersionInfo{}) = %d, want %d", got, want)
	}
	if got, want := unsafe.Sizeof(DeviceExtendedInfo{}), uintptr(88); got != want {
		t.Errorf("unsafe.Sizeof(DeviceExtendedInfo{}) = %d, want %d", got, want)
	}
	if got, want := unsafe.Sizeof(ANEAuditToken{}), uintptr(32); got != want {
		t.Errorf("unsafe.Sizeof(ANEAuditToken{}) = %d, want %d", got, want)
	}
	if got, want := unsafe.Sizeof(VirtANEModel{}), uintptr(2640); got != want {
		t.Errorf("unsafe.Sizeof(VirtANEModel{}) = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(VirtANEModel{}.Field19), uintptr(857); got != want {
		t.Errorf("unsafe.Offsetof(VirtANEModel.Field19) = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(VirtANEModel{}.Field20), uintptr(860); got != want {
		t.Errorf("unsafe.Offsetof(VirtANEModel.Field20) = %d, want %d", got, want)
	}
	if got, want := unsafe.Offsetof(VirtANEModel{}.Field62), uintptr(2632); got != want {
		t.Errorf("unsafe.Offsetof(VirtANEModel.Field62) = %d, want %d", got, want)
	}
}

// TestRuntimeGlobalVars verifies that every bound global string variable
// resolves non-nil against the live AppleNeuralEngine framework.
func TestRuntimeGlobalVars(t *testing.T) {
	if frameworkHandle == 0 {
		t.Fatal("AppleNeuralEngine framework handle is 0")
	}

	globals := []struct {
		name string
		obj  objectivec.Object
	}{
		{"KANEFAOTCacheUrlIdentifierKey", KANEFAOTCacheUrlIdentifierKey},
		{"KANEFBaseModelIdentifierKey", KANEFBaseModelIdentifierKey},
		{"KANEFCompilationInitiatedByE5MLKey", KANEFCompilationInitiatedByE5MLKey},
		{"KANEFCompilerOptionsFilenameKey", KANEFCompilerOptionsFilenameKey},
		{"KANEFConstantSurfaceAlignmentKey", KANEFConstantSurfaceAlignmentKey},
		{"KANEFConstantSurfaceIDKey", KANEFConstantSurfaceIDKey},
		{"KANEFDisableIOFencesUseSharedEventsKey", KANEFDisableIOFencesUseSharedEventsKey},
		{"KANEFEnableFWToFWSignal", KANEFEnableFWToFWSignal},
		{"KANEFEnableLateLatchKey", KANEFEnableLateLatchKey},
		{"KANEFEnablePowerSavingKey", KANEFEnablePowerSavingKey},
		{"KANEFEspressoFileResourcesKey", KANEFEspressoFileResourcesKey},
		{"KANEFHintEnergyEfficientWorkloadKey", KANEFHintEnergyEfficientWorkloadKey},
		{"KANEFHintReportResidentPagesKey", KANEFHintReportResidentPagesKey},
		{"KANEFHintReportSessionStatusKey", KANEFHintReportSessionStatusKey},
		{"KANEFHintReportTotalPagesKey", KANEFHintReportTotalPagesKey},
		{"KANEFHintSessionAbort", KANEFHintSessionAbort},
		{"KANEFHintSessionInfo", KANEFHintSessionInfo},
		{"KANEFHintSessionStart", KANEFHintSessionStart},
		{"KANEFHintSessionStop", KANEFHintSessionStop},
		{"KANEFInMemoryModelIdentifierKey", KANEFInMemoryModelIdentifierKey},
		{"KANEFInMemoryModelIsCachedKey", KANEFInMemoryModelIsCachedKey},
		{"KANEFIntermediateBufferHandleKey", KANEFIntermediateBufferHandleKey},
		{"KANEFKeepModelMemoryWiredKey", KANEFKeepModelMemoryWiredKey},
		{"KANEFMemoryPoolIDKey", KANEFMemoryPoolIDKey},
		{"KANEFModelANECIRValue", KANEFModelANECIRValue},
		{"KANEFModelCacheIdentifierUsingSourceURLKey", KANEFModelCacheIdentifierUsingSourceURLKey},
		{"KANEFModelCoreMLValue", KANEFModelCoreMLValue},
		{"KANEFModelDescriptionKey", KANEFModelDescriptionKey},
		{"KANEFModelHasCacheURLIdentifierKey", KANEFModelHasCacheURLIdentifierKey},
		{"KANEFModelIdentityStrKey", KANEFModelIdentityStrKey},
		{"KANEFModelInput16KAlignmentArrayKey", KANEFModelInput16KAlignmentArrayKey},
		{"KANEFModelInputSymbolIndexArrayKey", KANEFModelInputSymbolIndexArrayKey},
		{"KANEFModelInputSymbolsArrayKey", KANEFModelInputSymbolsArrayKey},
		{"KANEFModelInstanceParameters", KANEFModelInstanceParameters},
		{"KANEFModelIsEncryptedKey", KANEFModelIsEncryptedKey},
		{"KANEFModelLLIRBundleValue", KANEFModelLLIRBundleValue},
		{"KANEFModelLoadPerformanceStatsKey", KANEFModelLoadPerformanceStatsKey},
		{"KANEFModelMILValue", KANEFModelMILValue},
		{"KANEFModelMLIRValue", KANEFModelMLIRValue},
		{"KANEFModelOutput16KAlignmentArrayKey", KANEFModelOutput16KAlignmentArrayKey},
		{"KANEFModelOutputSymbolIndexArrayKey", KANEFModelOutputSymbolIndexArrayKey},
		{"KANEFModelOutputSymbolsArrayKey", KANEFModelOutputSymbolsArrayKey},
		{"KANEFModelPreCompiledValue", KANEFModelPreCompiledValue},
		{"KANEFModelProcedureIDKey", KANEFModelProcedureIDKey},
		{"KANEFModelProcedureNameToIDMapKey", KANEFModelProcedureNameToIDMapKey},
		{"KANEFModelProcedureNameToStatsSizeMapKey", KANEFModelProcedureNameToStatsSizeMapKey},
		{"KANEFModelProceduresArrayKey", KANEFModelProceduresArrayKey},
		{"KANEFModelTypeKey", KANEFModelTypeKey},
		{"KANEFNetPlistFilenameKey", KANEFNetPlistFilenameKey},
		{"KANEFPerformanceStatsMaskKey", KANEFPerformanceStatsMaskKey},
		{"KANEFRetainModelsWithoutSourceURLKey", KANEFRetainModelsWithoutSourceURLKey},
		{"KANEFSkipPreparePhaseKey", KANEFSkipPreparePhaseKey},
		{"KANEModelKeyAllSegmentsValue", KANEModelKeyAllSegmentsValue},
		{"KANEModelKeyEspressoTranslationOptions", KANEModelKeyEspressoTranslationOptions},
		{"KANEModelKeyNoSegmentsValue", KANEModelKeyNoSegmentsValue},
	}

	major := macOSMajorVersion(t)
	baselineRequired := map[string]bool{
		"KANEFDisableIOFencesUseSharedEventsKey": true,
		"KANEFEnableFWToFWSignal":                true,
		"KANEFInMemoryModelIdentifierKey":        true,
		"KANEFModelDescriptionKey":               true,
		"KANEFModelMILValue":                     true,
		"KANEFModelPreCompiledValue":             true,
		"KANEFModelTypeKey":                      true,
		"KANEFPerformanceStatsMaskKey":           true,
	}

	resolved := 0
	absentOnHost := 0
	for _, g := range globals {
		if g.obj.ID == 0 {
			cSym := "k" + g.name[1:]
			if major >= 26 || baselineRequired[g.name] || SymbolAvailable(cSym) {
				t.Errorf("global %s did not resolve (ID == 0)", g.name)
			} else {
				absentOnHost++
			}
			continue
		}
		resolved++
		if g.name == "KANEModelKeyNoSegmentsValue" {
			// kANEModelKeyNoSegmentsValue is intentionally the empty NSString "".
			continue
		}
		if desc := g.obj.Description(); desc == "" {
			t.Errorf("global %s has empty description", g.name)
		}
	}
	t.Logf("verified %d/%d global string vars (%d absent on macOS %d)", resolved, len(globals), absentOnHost, major)
}

// TestRuntimeCSymbols verifies all bound C functions resolve and safe ones
// execute cleanly against the live framework.
func TestRuntimeCSymbols(t *testing.T) {
	if frameworkHandle == 0 {
		t.Fatal("AppleNeuralEngine framework handle is 0")
	}

	major := macOSMajorVersion(t)

	baselineSymbols := []string{
		"ANEGetValidateNetworkSupportedVersion",
		"ANEValidateNetworkCreate",
		"ANEValidateNetworkCreateVMHost",
		"_ANEDaemonInterface",
		"_ANEDaemonInterfacePrivate",
	}
	for _, sym := range baselineSymbols {
		addr, err := SymbolAddress(sym)
		if err != nil || addr == 0 {
			t.Errorf("SymbolAddress(%q) = (%#x, %v), want non-zero address and nil error", sym, addr, err)
		}
	}

	macOS27Symbols := []string{
		"ANECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier",
		"ANECreateValidationResultForMILNetworkOnHost",
		"ANECreateValidationResultForMLIRNetworkOnHost",
	}
	for _, sym := range macOS27Symbols {
		addr, err := SymbolAddress(sym)
		if major >= 27 {
			if err != nil || addr == 0 {
				t.Errorf("SymbolAddress(%q) = (%#x, %v), want non-zero address and nil error on macOS %d", sym, addr, err, major)
			}
		} else if err != nil {
			t.Logf("macOS %d: newer C symbol %s absent (%v)", major, sym, err)
		}
	}

	ver, err := ANEGetValidateNetworkSupportedVersion()
	if err != nil {
		t.Errorf("ANEGetValidateNetworkSupportedVersion() error: %v", err)
	} else if ver == 0 {
		t.Errorf("ANEGetValidateNetworkSupportedVersion() = 0, want > 0")
	}

	iface, err := ANEDaemonInterface()
	if err != nil {
		t.Errorf("ANEDaemonInterface() error: %v", err)
	} else if iface.ID == 0 {
		t.Errorf("ANEDaemonInterface() returned nil interface")
	}

	privIface, err := ANEDaemonInterfacePrivate()
	if err != nil {
		t.Errorf("ANEDaemonInterfacePrivate() error: %v", err)
	} else if privIface.ID == 0 {
		t.Errorf("ANEDaemonInterfacePrivate() returned nil interface")
	}

	if major >= 27 || SymbolAvailable("ANECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier") {
		dict, err := ANECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier(objectivec.Object{ID: objc.String("conformance-test")})
		if err != nil {
			t.Errorf("ANECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier() error: %v", err)
		} else if dict == 0 {
			t.Errorf("ANECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier() returned 0")
		} else {
			objc.Send[struct{}](objc.ID(dict), objc.Sel("release"))
		}
	}
}

// TestRemovedMacOS26SymbolsAndSelectors verifies that C symbols and ObjC
// selectors removed or renamed in macOS 27.2.1 report explicit unavailable
// errors before dispatch, are not bound in generated files, and have their
// macOS 27.2.1 replacements bound instead.
func TestRemovedMacOS26SymbolsAndSelectors(t *testing.T) {
	if frameworkHandle == 0 {
		t.Fatal("AppleNeuralEngine framework handle is 0")
	}

	major := macOSMajorVersion(t)

	removedCSymbols := []string{
		"ANEValidateNetworkCreateGenerateFailedGlobalIdentifier",
		"ANEValidateMILNetworkOnHost",
		"ANEValidateMLIRNetworkOnHost",
	}
	for _, sym := range removedCSymbols {
		if major == 26 {
			continue
		}
		addr, err := SymbolAddress(sym)
		if err == nil || addr != 0 {
			t.Errorf("SymbolAddress(%q) = (%#x, %v), want (0, unavailable error)", sym, addr, err)
		} else if !strings.Contains(err.Error(), "unavailable on this system") {
			t.Errorf("SymbolAddress(%q) error = %q, want unavailable-on-this-system error", sym, err.Error())
		}
		var fn func()
		if err := BindFunc(&fn, sym); err == nil {
			t.Errorf("BindFunc(%q) = nil, want unavailable error", sym)
		} else if !strings.Contains(err.Error(), "unavailable on this system") {
			t.Errorf("BindFunc(%q) error = %q, want unavailable-on-this-system error", sym, err.Error())
		}
		if fn != nil {
			t.Errorf("BindFunc(%q) unexpectedly populated function pointer", sym)
		}
	}

	// Verify removed/renamed macOS 26.6.2 selectors are absent from the live
	// runtime on macOS 27+ and no longer bound in generated files on any host.
	removedSelectors := []struct {
		className  string
		isClassSel bool
		selector   string
	}{
		{"_ANECloneHelper", true, "cloneIfWritable:isEncryptedModel:cloneDirectory:"},
		{"_ANEIOSurfaceObject", true, "objectWithIOSurfaceNoRetain:startOffset:"},
		{"_ANEStrings", true, "trimmedModelPath:trimmedPath:"},
		{"_ANEStrings", true, "vm_tmpBaseDirectory"},
		{"_ANEModel", false, "initWithModelAtURL:sourceURL:UUID:key:identifierSource:cacheURLIdentifier:modelAttributes:standardizeURL:string_id:generateNewStringId:mpsConstants:"},
		{"_ANEModel", false, "updateModelAttributes:state:programHandle:intermediateBufferHandle:queueDepth:"},
		{"_ANEVirtualClient", false, "copyToIOSurface:length:ioSID:"},
		{"_ANEVirtualClient", false, "copyToIOSurface:size:ioSID:"},
		{"_ANEVirtualClient", false, "validateNetworkCreateMLIR:validation_params:"},
		{"_ANEVirtualClient", true, "freeModelFileIOSurfaces:"},
		{"_ANEVirtualClient", true, "getCFDictionaryFromIOSurface:dataLength:"},
	}

	forbid := make(map[string]bool, len(removedSelectors))
	presentOnOlderHost := 0
	for _, s := range removedSelectors {
		forbid[s.className+":"+s.selector] = true
		cls := objc.GetClass(s.className)
		if cls == 0 {
			t.Errorf("class %s not found", s.className)
			continue
		}
		sel := objectivec.SEL(objc.Sel(s.selector))
		var m objectivec.Method
		if s.isClassSel {
			m = objectivec.Class_getClassMethod(cls, sel)
		} else {
			m = objectivec.Class_getInstanceMethod(cls, sel)
		}
		if m != 0 {
			if major >= 27 {
				t.Errorf("expected removed macOS 26 selector [%s %s] to be absent on this host", s.className, s.selector)
			} else {
				presentOnOlderHost++
			}
		}
	}
	if presentOnOlderHost > 0 {
		t.Logf("macOS %d: %d/%d legacy macOS 26 selectors are still present on host (expected prior to macOS 27)", major, presentOnOlderHost, len(removedSelectors))
	}

	wantBound := map[string]bool{
		"_ANECloneHelper:cloneIfWritable:isEncryptedModel:cloneDirectory:useClone:":                                                                                                  false,
		"_ANEStrings:trimmedModelPath:trimmedPathOut:":                                                                                                                               false,
		"_ANEModel:initWithModelAtURL:sourceURL:UUID:key:identifierSource:cacheURLIdentifier:modelAttributes:standardizeURL:string_id:generateNewStringId:mpsConstants:externConstants:programHandle:intermediateBufferHandle:queueDepth:perfStatsMask:state:": false,
		"_ANEModel:updateModelAttributes:state:programHandle:intermediateBufferHandle:queueDepth:numInputs:numOutputs:":                                                              false,
		"_ANEVirtualClient:createIOSurfaceWithData:length:ioSID:":                                                                                                                    false,
		"_ANEVirtualClient:createIOSurfaceWithData:size:ioSID:":                                                                                                                      false,
		"_ANEVirtualClient:createValidationResultForNetworkCreateMLIR:validation_params:":                                                                                            false,
		"_ANEVirtualClient:createCFDictionaryFromIOSurface:dataLength:":                                                                                                              false,
	}

	files, err := filepath.Glob("*.gen.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("Glob(*.gen.go): %v (count=%d)", err, len(files))
	}
	fset := token.NewFileSet()
	for _, fpath := range files {
		f, err := parser.ParseFile(fset, fpath, nil, 0)
		if err != nil {
			t.Fatalf("ParseFile(%s): %v", fpath, err)
		}
		var fileClass string
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "GetClass" && len(call.Args) == 1 {
				if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if cls, err := strconv.Unquote(lit.Value); err == nil {
						fileClass = cls
					}
				}
			}
			if selName, ok := extractSelLit(call); ok {
				key := fileClass + ":" + selName
				if forbid[key] {
					t.Errorf("%s:%d: removed macOS 26 selector %s is still bound", fpath, fset.Position(call.Pos()).Line, key)
				}
				if _, tracked := wantBound[key]; tracked {
					wantBound[key] = true
				}
			}
			return true
		})
	}
	for key, found := range wantBound {
		if !found {
			t.Errorf("expected macOS 27 replacement selector %s to be bound", key)
		}
	}
}

// TestRuntimeSafetyFixes exercises S0/S1 runtime safety fixes directly.
func TestRuntimeSafetyFixes(t *testing.T) {
	// NewANEInMemoryModelDescriptorWithNetworkTextWeightsOptionsPlistIsMILModel
	// with nil inputs must return a zero object without crashing.
	desc := NewANEInMemoryModelDescriptorWithNetworkTextWeightsOptionsPlistIsMILModel(
		objectivec.Object{},
		objectivec.Object{},
		objectivec.Object{},
		true,
	)
	if desc.GetID() != 0 {
		t.Errorf("NewANEInMemoryModelDescriptorWithNetworkTextWeightsOptionsPlistIsMILModel(nil, ...) = %#x, want 0", desc.GetID())
	}

	// ANEModelToken audit_token_t methods pass the 32-byte ANEAuditToken struct
	// by value (AAPCS64 indirect pointer / amd64 stack), so zero-value tokens
	// cannot dereference NULL.
	var zeroTok ANEAuditToken
	tokClass := GetANEModelTokenClass()
	_ = tokClass.CodeSigningIDForProcessIdentifier(zeroTok, 0)
	_ = tokClass.ProcessNameForIdentifier(zeroTok, 0)
	_ = tokClass.TeamIDForProcessIdentifier(zeroTok, 0)
	_ = tokClass.TokenWithAuditTokenModelIdentifierProcessIdentifier(zeroTok, objectivec.Object{}, 0)
	_ = NewANEModelTokenWithAuditTokenModelIdentifierProcessIdentifier(zeroTok, objectivec.Object{}, 0)

	// TrimmedModelPathTrimmedPathOut takes an NSURL* and an NSString** (^@) out-parameter.
	// Passing nil must be rejected safely without crashing.
	testURL := foundation.NewURLFileURLWithPath("/tmp/test/model.mil")
	if ok := GetANEStringsClass().TrimmedModelPathTrimmedPathOut(testURL, nil); ok {
		t.Errorf("TrimmedModelPathTrimmedPathOut(url, nil) = true, want false")
	}
	var trimmed objc.ID
	ok := GetANEStringsClass().TrimmedModelPathTrimmedPathOut(testURL, &trimmed)
	if ok && trimmed == 0 {
		t.Errorf("TrimmedModelPathTrimmedPathOut returned true with trimmed == 0")
	}
	if trimmed != 0 {
		gotStr := foundation.NSStringFromID(trimmed).String()
		if gotStr == "" {
			t.Errorf("TrimmedModelPathTrimmedPathOut populated empty NSString")
		}
	}
}

type boundSendCall struct {
	file           string
	line           int
	funcName       string
	objcClass      string
	isClassSel     bool
	selector       string
	goRetType      string
	goArgTypes     []string
	guarded        bool // guarded by explicit objc.RespondsToSelector
	sendIfResponds bool // dispatched via objc.SendIfResponds
}

// TestRuntimeObjCConformance parses every non-test Go file in this package and
// verifies every bound ObjC class, selector, arity, return type, and argument
// type encoding against the live AppleNeuralEngine.framework runtime.
//
// On older macOS hosts (e.g. macOS 15), classes and selectors introduced in
// newer macOS releases that are dispatched via objc.SendIfResponds are counted
// separately as guarded-absent rather than failing ABI conformance, while
// direct objc.Send calls, core baseline classes, and all live type encodings
// are enforced strictly on every host.
func TestRuntimeObjCConformance(t *testing.T) {
	if frameworkHandle == 0 {
		t.Fatal("AppleNeuralEngine framework handle is 0")
	}
	major := macOSMajorVersion(t)

	coreRequiredClasses := map[string]bool{
		"_ANEClient":                   true,
		"_ANEDeviceInfo":               true,
		"_ANEInMemoryModel":            true,
		"_ANEInMemoryModelDescriptor":  true,
		"_ANEIOSurfaceObject":          true,
		"_ANEModel":                    true,
		"_ANERequest":                  true,
		"_ANEStrings":                  true,
		"_ANEVirtualClient":            true,
	}

	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	// Map Go receiver type names (e.g. "ANEClient", "ANEClientClass") to ObjC class names (e.g. "_ANEClient").
	goTypeToObjCClass := map[string]string{}
	fileToObjCClass := map[string]string{}
	parsedFiles := map[string]*ast.File{}

	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(".", name), nil, 0)
		if err != nil {
			t.Fatalf("ParseFile(%s): %v", name, err)
		}
		parsedFiles[name] = f

		// Discover class mappings from get<Type>Class() -> objc.GetClass("<ObjCClass>")
		var fileObjCClass string
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "objc" && sel.Sel.Name == "GetClass" && len(call.Args) == 1 {
				if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if clsName, err := strconv.Unquote(lit.Value); err == nil {
						fileObjCClass = clsName
					}
				}
			}
			return true
		})
		if fileObjCClass != "" {
			fileToObjCClass[name] = fileObjCClass
			// Record struct types declared in this file.
			for _, decl := range f.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, spec := range gd.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if _, isStruct := ts.Type.(*ast.StructType); isStruct {
						goTypeToObjCClass[ts.Name.Name] = fileObjCClass
					}
				}
			}
		}
	}

	if len(goTypeToObjCClass) == 0 {
		t.Fatal("failed to discover any bound ObjC classes")
	}

	var calls []boundSendCall
	for name, f := range parsedFiles {
		// Skip protocol wrapper files (no concrete class).
		if strings.HasSuffix(name, "_protocol.gen.go") {
			continue
		}

		// File-local class if this is a class file.
		var fileObjCClass string
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			if strings.HasPrefix(fd.Name.Name, "get") && strings.HasSuffix(fd.Name.Name, "Class") {
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "GetClass" && len(call.Args) == 1 {
						if lit, ok := call.Args[0].(*ast.BasicLit); ok {
							fileObjCClass, _ = strconv.Unquote(lit.Value)
						}
					}
					return true
				})
			}
		}

		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}

			// Collect parameter types and local variable types for argument checking.
			paramTypes := map[string]string{}
			if fd.Type.Params != nil {
				for _, field := range fd.Type.Params.List {
					typStr := exprString(fset, field.Type)
					for _, id := range field.Names {
						paramTypes[id.Name] = typStr
					}
				}
			}
			// Track simple local var declarations (`var errorPtr objc.ID`, `sel := objc.Sel("...")`).
			selVars := map[string]string{}
			localTypes := map[string]string{}
			guardedSels := map[string]bool{}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch s := n.(type) {
				case *ast.ValueSpec:
					if s.Type != nil {
						typStr := exprString(fset, s.Type)
						for _, id := range s.Names {
							localTypes[id.Name] = typStr
						}
					}
				case *ast.AssignStmt:
					if len(s.Lhs) == 1 && len(s.Rhs) == 1 {
						if id, ok := s.Lhs[0].(*ast.Ident); ok {
							if selName, ok := extractSelLit(s.Rhs[0]); ok {
								selVars[id.Name] = selName
							}
						}
					}
				case *ast.CallExpr:
					if sel, ok := s.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "RespondsToSelector" && len(s.Args) == 2 {
						if sn, ok := extractSelLit(s.Args[1]); ok {
							guardedSels[sn] = true
						} else if id, ok := s.Args[1].(*ast.Ident); ok {
							if sn, ok := selVars[id.Name]; ok {
								guardedSels[sn] = true
							}
						}
					}
				}
				return true
			})

			// Determine receiver ObjC class and whether this func is a class method.
			recvObjCClass := fileObjCClass
			recvIsClass := false
			if fd.Recv != nil && len(fd.Recv.List) == 1 {
				rt := exprString(fset, fd.Recv.List[0].Type)
				rt = strings.TrimPrefix(rt, "*")
				if cls, ok := goTypeToObjCClass[rt]; ok {
					recvObjCClass = cls
				}
				if strings.HasSuffix(rt, "Class") {
					recvIsClass = true
				}
			}

			ast.Inspect(fd.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				idx, ok := call.Fun.(*ast.IndexExpr)
				if !ok {
					return true
				}
				selExpr, ok := idx.X.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkgID, ok := selExpr.X.(*ast.Ident)
				if !ok || pkgID.Name != "objc" {
					return true
				}
				if selExpr.Sel.Name != "Send" && selExpr.Sel.Name != "SendIfResponds" {
					return true
				}
				if len(call.Args) < 2 {
					return true
				}

				recvStr := exprString(fset, call.Args[0])
				// Skip generic errorPtr.retain / b.requestID calls that are not on a specific class.
				if recvStr == "errorPtr" || recvStr == "b.requestID" {
					return true
				}

				selName, ok := extractSelLit(call.Args[1])
				if !ok {
					if id, ok := call.Args[1].(*ast.Ident); ok {
						selName = selVars[id.Name]
					}
				}
				if selName == "" {
					return true
				}

				isClassSel := recvIsClass
				if strings.Contains(recvStr, ".class") {
					isClassSel = true
				} else if strings.HasPrefix(recvStr, "instance.") || strings.HasPrefix(recvStr, "a.") {
					isClassSel = false
				}

				if recvObjCClass == "" {
					return true
				}

				goArgTypes := make([]string, 0, len(call.Args)-2)
				for _, arg := range call.Args[2:] {
					goArgTypes = append(goArgTypes, inferGoArgType(fset, arg, paramTypes, localTypes))
				}

				pos := fset.Position(call.Pos())
				calls = append(calls, boundSendCall{
					file:           name,
					line:           pos.Line,
					funcName:       fd.Name.Name,
					objcClass:      recvObjCClass,
					isClassSel:     isClassSel,
					selector:       selName,
					goRetType:      exprString(fset, idx.Index),
					goArgTypes:     goArgTypes,
					guarded:        guardedSels[selName],
					sendIfResponds: selExpr.Sel.Name == "SendIfResponds",
				})
				return true
			})
		}
	}

	if len(calls) == 0 {
		t.Fatal("failed to discover any objc.Send/SendIfResponds calls")
	}

	// Track whether any direct (unguarded) objc.Send targets each class.
	classHasDirectSend := map[string]bool{}
	for _, c := range calls {
		if !c.guarded && !c.sendIfResponds {
			classHasDirectSend[c.objcClass] = true
		}
	}

	guardedAbsentClasses := map[string]bool{}
	for fname, clsName := range fileToObjCClass {
		if objc.GetClass(clsName) == 0 {
			if major >= 27 || coreRequiredClasses[clsName] || classHasDirectSend[clsName] {
				t.Errorf("%s: objc.GetClass(%q) == 0", fname, clsName)
			} else {
				guardedAbsentClasses[clsName] = true
			}
		}
	}

	checked := 0
	checkedDirect := 0
	checkedGuarded := 0
	guardedAbsentCalls := 0
	for _, c := range calls {
		cls := objc.GetClass(c.objcClass)
		if cls == 0 {
			if major < 27 && !coreRequiredClasses[c.objcClass] && (c.guarded || c.sendIfResponds) {
				guardedAbsentCalls++
				continue
			}
			t.Errorf("%s:%d (%s): class %s not found", c.file, c.line, c.funcName, c.objcClass)
			continue
		}

		sel := objectivec.SEL(objc.Sel(c.selector))
		var method objectivec.Method
		if c.isClassSel {
			method = objectivec.Class_getClassMethod(cls, sel)
		} else {
			method = objectivec.Class_getInstanceMethod(cls, sel)
		}
		if method == 0 {
			if c.guarded {
				guardedAbsentCalls++
				continue
			}
			if major < 27 && c.sendIfResponds {
				guardedAbsentCalls++
				continue
			}
			kind := "-"
			if c.isClassSel {
				kind = "+"
			}
			t.Errorf("%s:%d (%s): %s[%s %s] not found in live runtime", c.file, c.line, c.funcName, kind, c.objcClass, c.selector)
			continue
		}

		encPtr := objectivec.Method_getTypeEncoding(method)
		if encPtr == nil {
			t.Errorf("%s:%d (%s): method_getTypeEncoding returned nil for [%s %s]", c.file, c.line, c.funcName, c.objcClass, c.selector)
			continue
		}
		enc := cStringToGo(encPtr)
		sig, err := objcinspect.ParseSignature(enc)
		if err != nil {
			t.Errorf("%s:%d (%s): ParseSignature(%q) failed for [%s %s]: %v", c.file, c.line, c.funcName, enc, c.objcClass, c.selector, err)
			continue
		}

		if len(sig.Args) < 2 {
			t.Errorf("%s:%d (%s): [%s %s] encoding %q has fewer than 2 hidden args", c.file, c.line, c.funcName, c.objcClass, c.selector, enc)
			continue
		}
		runtimeArgs := sig.Args[2:]
		if len(c.goArgTypes) != len(runtimeArgs) {
			t.Errorf("%s:%d (%s): [%s %s] arity mismatch: Go passes %d args, runtime encoding %q expects %d",
				c.file, c.line, c.funcName, c.objcClass, c.selector, len(c.goArgTypes), enc, len(runtimeArgs))
			continue
		}

		if err := checkGoTypeMatchesEncoding(c.goRetType, sig.Return, true); err != nil {
			t.Errorf("%s:%d (%s): [%s %s] return mismatch (enc=%q): %v",
				c.file, c.line, c.funcName, c.objcClass, c.selector, enc, err)
		}

		for i, rtArg := range runtimeArgs {
			if err := checkGoTypeMatchesEncoding(c.goArgTypes[i], rtArg, false); err != nil {
				t.Errorf("%s:%d (%s): [%s %s] arg %d mismatch (enc=%q): %v",
					c.file, c.line, c.funcName, c.objcClass, c.selector, i, enc, err)
			}
		}
		checked++
		if c.sendIfResponds {
			checkedGuarded++
		} else {
			checkedDirect++
		}
	}

	if checked < 700 {
		t.Fatalf("verified only %d live calls, want >= 700", checked)
	}
	t.Logf("verified %d live calls (%d direct, %d SendIfResponds) across %d bound Go types; guarded-absent: %d classes, %d calls (macOS %d)",
		checked, checkedDirect, checkedGuarded, len(goTypeToObjCClass), len(guardedAbsentClasses), guardedAbsentCalls, major)
}

func extractSelLit(expr ast.Expr) (string, bool) {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return "", false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Sel" {
		return "", false
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

func inferGoArgType(fset *token.FileSet, arg ast.Expr, paramTypes, localTypes map[string]string) string {
	switch e := arg.(type) {
	case *ast.Ident:
		if t, ok := paramTypes[e.Name]; ok {
			return t
		}
		if t, ok := localTypes[e.Name]; ok {
			return t
		}
		if e.Name == "true" || e.Name == "false" {
			return "bool"
		}
		if e.Name == "nil" {
			return "unsafe.Pointer"
		}
		return e.Name
	case *ast.CallExpr:
		fn := exprString(fset, e.Fun)
		switch fn {
		case "unsafe.Pointer":
			return "unsafe.Pointer"
		case "objc.String":
			return "objc.ID"
		case "objc.ID":
			return "objc.ID"
		case "objc.CArray":
			return "unsafe.Pointer"
		case "objectivec.ObjectSliceToNSArray":
			return "objc.ID"
		}
		return fn
	case *ast.CompositeLit:
		return exprString(fset, e.Type)
	case *ast.BasicLit:
		switch e.Kind {
		case token.INT:
			return "int"
		case token.FLOAT:
			return "float64"
		}
	case *ast.SelectorExpr:
		if e.Sel.Name == "ID" || e.Sel.Name == "GetID" {
			return "objc.ID"
		}
	}
	return exprString(fset, arg)
}

func checkGoTypeMatchesEncoding(goType string, rt objcinspect.Type, isReturn bool) error {
	switch rt.Kind {
	case objcinspect.KindVoid:
		if goType != "struct{}" {
			return fmt.Errorf("Go type %q does not match void encoding %q (want struct{})", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindId, objcinspect.KindClass, objcinspect.KindBlock, objcinspect.KindProtocol:
		// Allowed: objc.ID, objectivec.IObject, objectivec.Object, foundation.*, ANE*, blockID, uintptr, unsafe.Pointer
		if goType == "struct{}" || goType == "bool" || goType == "float32" || goType == "float64" ||
			goType == "int8" || goType == "uint8" || goType == "int16" || goType == "uint16" ||
			goType == "int32" || goType == "uint32" || goType == "int64" || goType == "uint64" {
			return fmt.Errorf("Go type %q does not match object/block encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindSEL:
		if goType != "objc.SEL" && goType != "uintptr" {
			return fmt.Errorf("Go type %q does not match SEL encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindBool:
		if goType != "bool" {
			return fmt.Errorf("Go type %q does not match BOOL encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindChar, objcinspect.KindUChar:
		if goType != "bool" && goType != "int8" && goType != "uint8" && goType != "byte" {
			return fmt.Errorf("Go type %q does not match char/BOOL encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindShort, objcinspect.KindUShort:
		if goType != "int16" && goType != "uint16" {
			return fmt.Errorf("Go type %q does not match 16-bit integer encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindInt, objcinspect.KindUInt:
		if goType != "int32" && goType != "uint32" {
			return fmt.Errorf("Go type %q does not match 32-bit integer encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindLong, objcinspect.KindULong, objcinspect.KindLongLong, objcinspect.KindULongLong:
		if goType != "int64" && goType != "uint64" && goType != "int" && goType != "uint" && goType != "uintptr" {
			return fmt.Errorf("Go type %q does not match 64-bit integer encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindFloat:
		if goType != "float32" {
			return fmt.Errorf("Go type %q does not match float32 encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindDouble:
		if goType != "float64" {
			return fmt.Errorf("Go type %q does not match float64 encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindPointer:
		// Pointer encodings (^@, ^v, ^{__IOSurface}, ^{VMData=...}, etc.).
		// Reject bare objc.ID and uintptr so pointer-vs-object or pointer-vs-int
		// mutations fail loudly.
		if goType == "objc.ID" || goType == "uintptr" {
			return fmt.Errorf("Go type %q does not match pointer encoding %q", goType, rt.Encoding)
		}
		if goType == "unsafe.Pointer" || strings.HasPrefix(goType, "*") ||
			strings.HasSuffix(goType, "Ref") || strings.HasPrefix(goType, "[]") {
			return nil
		}
		return fmt.Errorf("Go type %q does not match pointer encoding %q", goType, rt.Encoding)

	case objcinspect.KindStruct:
		// By-value struct arguments and returns must use a Go struct type,
		// never uintptr, unsafe.Pointer, a pointer, objc.ID, or a scalar.
		if goType == "struct{}" || goType == "objc.ID" || goType == "uintptr" ||
			goType == "unsafe.Pointer" || strings.HasPrefix(goType, "*") ||
			goType == "bool" || goType == "float32" || goType == "float64" ||
			goType == "int" || goType == "uint" || goType == "int8" || goType == "uint8" ||
			goType == "int16" || goType == "uint16" || goType == "int32" || goType == "uint32" ||
			goType == "int64" || goType == "uint64" || goType == "string" {
			return fmt.Errorf("Go type %q does not match struct encoding %q", goType, rt.Encoding)
		}
		return nil
	}
	return nil
}
