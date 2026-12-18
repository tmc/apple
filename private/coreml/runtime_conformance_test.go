//go:build darwin

package coreml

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
	"syscall"
	"testing"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objc/objcinspect"
	"github.com/tmc/apple/objectivec"
)

// Compile-time verification that initializeAndvalidateObjectiveAndNumClassesWithConfiguration:error:
// returns (bool, error) rather than wrapping BOOL as objc.ID.
var _ func(MLTreeEnsembleXGBoostClassifier, objectivec.IObject) (bool, error) = MLTreeEnsembleXGBoostClassifier.InitializeAndvalidateObjectiveAndNumClassesWithConfigurationError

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

func macOSMajorVersion(t testing.TB) int {
	t.Helper()
	ver, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		t.Fatalf("sysctl kern.osproductversion: %v", err)
	}
	majorStr, _, _ := strings.Cut(strings.TrimSpace(ver), ".")
	major, err := strconv.Atoi(majorStr)
	if err != nil {
		t.Fatalf("parse macOS major version from %q: %v", ver, err)
	}
	return major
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

// TestRepairedSelectorsAndDroppedAbsences verifies that repaired property
// getter selectors (isOptional, isUndefined, isContiguous, isValid) are bound
// and absent selectors (validForObjectprint, validForSceneprint) were dropped.
// Documented selectors reach the companion by promotion from the public
// package, so both packages are scanned.
func TestRepairedSelectorsAndDroppedAbsences(t *testing.T) {
	if frameworkHandle == 0 {
		t.Fatal("CoreML framework handle is 0")
	}

	wantPresent := map[string]bool{
		"MLFeatureDescription:isOptional": false,
		"MLFeatureValue:isUndefined":      false,
		"MLMultiArray:isContiguous":       false,
		"_MLNLPFrameworkHandle:isValid":   false,
		"_MLVNFrameworkHandle:isValid":    false,
	}
	forbidSelectors := map[string]bool{
		"validForObjectprint": true,
		"validForSceneprint":  true,
	}

	files, err := filepath.Glob("*.gen.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("Glob(*.gen.go): %v (count=%d)", err, len(files))
	}
	public, err := filepath.Glob("../../coreml/*.gen.go")
	if err != nil || len(public) == 0 {
		t.Fatalf("Glob(../../coreml/*.gen.go): %v (count=%d)", err, len(public))
	}
	files = append(files, public...)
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
				if forbidSelectors[selName] {
					t.Errorf("%s:%d: forbidden absent selector %q is still bound", fpath, fset.Position(call.Pos()).Line, selName)
				}
				key := fileClass + ":" + selName
				if _, tracked := wantPresent[key]; tracked {
					wantPresent[key] = true
				}
			}
			return true
		})
	}

	for key, found := range wantPresent {
		if !found {
			t.Errorf("expected repaired selector %s to be bound in private/coreml", key)
		}
	}
}

// TestRuntimeObjCConformance parses every non-test Go file in private/coreml
// and verifies every bound ObjC class, selector, arity, return type, and
// argument type encoding against the live CoreML.framework runtime.
//
// On older macOS hosts (e.g. macOS 15), classes and selectors introduced in
// newer macOS releases that are dispatched via objc.SendIfResponds are counted
// separately as guarded-absent rather than failing ABI conformance, while
// direct objc.Send calls, core baseline classes, and all live type encodings
// are enforced strictly on every host.
func TestRuntimeObjCConformance(t *testing.T) {
	if frameworkHandle == 0 {
		t.Fatal("CoreML framework handle is 0")
	}
	major := macOSMajorVersion(t)

	coreRequiredClasses := map[string]bool{
		"MLFeatureDescription":         true,
		"MLFeatureValue":               true,
		"MLModelConfiguration":         true,
		"MLMultiArray":                 true,
		"MLPredictionOptions":          true,
		"MLE5ExecutionStream":          true,
		"MLE5ExecutionStreamOperation": true,
	}

	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	goTypeToObjCClass := map[string]string{}
	fileToObjCClass := map[string]string{}
	localIntTypes := map[string]bool{}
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
		if fileObjCClass == "" {
			fileObjCClass = embeddedPublicClass(f)
		}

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
				switch ts.Type.(type) {
				case *ast.StructType:
					if fileObjCClass != "" {
						goTypeToObjCClass[ts.Name.Name] = fileObjCClass
					}
				case *ast.Ident:
					u := exprString(fset, ts.Type)
					if isIntegerBuiltin(u) {
						localIntTypes[ts.Name.Name] = true
					}
				}
			}
		}

		if fileObjCClass != "" {
			fileToObjCClass[name] = fileObjCClass
		}
	}

	if len(goTypeToObjCClass) == 0 {
		t.Fatal("failed to discover any bound ObjC classes")
	}

	var calls []boundSendCall
	for name, f := range parsedFiles {
		if strings.HasSuffix(name, "_protocol.gen.go") || name == "functions.gen.go" || name == "global_vars.gen.go" {
			continue
		}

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
		if fileObjCClass == "" {
			fileObjCClass = embeddedPublicClass(f)
		}
		if fileObjCClass == "" {
			continue
		}

		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}

			paramTypes := map[string]string{}
			if fd.Type.Params != nil {
				for _, field := range fd.Type.Params.List {
					typStr := exprString(fset, field.Type)
					for _, id := range field.Names {
						paramTypes[id.Name] = typStr
					}
				}
			}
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
				if recvStr == "errorPtr" || recvStr == "rv" {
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
				} else if strings.HasPrefix(recvStr, "instance.") {
					isClassSel = false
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
			// Swift root classes (CoreML.*, _TtC*) inherit from Swift._SwiftObject
			// rather than NSObject, so boilerplate init/new wrappers have no live IMP.
			if (c.selector == "init" || c.selector == "new") &&
				(strings.HasPrefix(c.objcClass, "CoreML.") || strings.HasPrefix(c.objcClass, "_TtC")) {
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

		if isNonTrivialCxxStructEncoding(sig.Return.Encoding) {
			t.Errorf("%s:%d (%s): [%s %s] non-trivial C++ value return encoding %q", c.file, c.line, c.funcName, c.objcClass, c.selector, sig.Return.Encoding)
		}
		if err := checkGoTypeMatchesEncoding(c.goRetType, sig.Return, true, localIntTypes); err != nil {
			t.Errorf("%s:%d (%s): [%s %s] return mismatch (enc=%q): %v",
				c.file, c.line, c.funcName, c.objcClass, c.selector, enc, err)
		}

		for i, rtArg := range runtimeArgs {
			if isNonTrivialCxxStructEncoding(rtArg.Encoding) {
				t.Errorf("%s:%d (%s): [%s %s] non-trivial C++ value arg %d encoding %q", c.file, c.line, c.funcName, c.objcClass, c.selector, i, rtArg.Encoding)
			}
			if err := checkGoTypeMatchesEncoding(c.goArgTypes[i], rtArg, false, localIntTypes); err != nil {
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

	if checked < 3000 {
		t.Fatalf("verified only %d live calls, want >= 3000", checked)
	}
	t.Logf("verified %d live calls (%d direct, %d SendIfResponds) across %d bound Go types; guarded-absent: %d classes, %d calls (macOS %d)",
		checked, checkedDirect, checkedGuarded, len(goTypeToObjCClass), len(guardedAbsentClasses), guardedAbsentCalls, major)
}

// embeddedPublicClass returns X when f declares a companion type X that
// embeds publicapi.X. A companion with no SPI class methods has no
// getXClass, so its Objective-C class is the name of the type it extends.
func embeddedPublicClass(f *ast.File) string {
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts := spec.(*ast.TypeSpec)
			st, ok := ts.Type.(*ast.StructType)
			if !ok || len(st.Fields.List) != 1 || len(st.Fields.List[0].Names) != 0 {
				continue
			}
			sel, ok := st.Fields.List[0].Type.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != ts.Name.Name {
				continue
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "publicapi" {
				return ts.Name.Name
			}
		}
	}
	return ""
}

func isNonTrivialCxxStructEncoding(enc string) bool {
	if !strings.HasPrefix(enc, "{") {
		return false
	}
	for _, needle := range []string{
		"shared_ptr<", "unique_ptr<", "vector<", "map<", "set<",
		"basic_string<", "optional<", "__compressed_pair<",
		"{?=^vi}", "{_KDBoundingBox=", "{Path=",
	} {
		if strings.Contains(enc, needle) {
			return true
		}
	}
	return false
}

func isIntegerBuiltin(s string) bool {
	switch s {
	case "int", "uint", "int8", "uint8", "byte", "int16", "uint16", "int32", "uint32", "int64", "uint64", "uintptr":
		return true
	}
	return false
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
		case "objectivec.ObjectSliceToNSArray", "objectivec.IObjectSliceToNSArray", "objectivec.StringSliceToNSArray":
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

func checkGoTypeMatchesEncoding(goType string, rt objcinspect.Type, isReturn bool, localIntTypes map[string]bool) error {
	switch rt.Kind {
	case objcinspect.KindVoid:
		if goType != "struct{}" {
			return fmt.Errorf("Go type %q does not match void encoding %q (want struct{})", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindId, objcinspect.KindClass, objcinspect.KindBlock, objcinspect.KindProtocol:
		// Unrepresentable block returns (@?) may discard the return value via struct{}.
		if isReturn && rt.Kind == objcinspect.KindBlock && goType == "struct{}" {
			return nil
		}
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
		if goType != "bool" && goType != "int8" && goType != "uint8" && goType != "byte" && !localIntTypes[goType] {
			return fmt.Errorf("Go type %q does not match char/BOOL encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindShort, objcinspect.KindUShort:
		if goType != "int16" && goType != "uint16" && !localIntTypes[goType] {
			return fmt.Errorf("Go type %q does not match 16-bit integer encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindInt, objcinspect.KindUInt:
		if goType != "int32" && goType != "uint32" && !localIntTypes[goType] && !strings.Contains(goType, ".") {
			return fmt.Errorf("Go type %q does not match 32-bit integer encoding %q", goType, rt.Encoding)
		}
		return nil

	case objcinspect.KindLong, objcinspect.KindULong, objcinspect.KindLongLong, objcinspect.KindULongLong:
		if goType != "int64" && goType != "uint64" && goType != "int" && goType != "uint" && goType != "uintptr" &&
			!localIntTypes[goType] && !strings.Contains(goType, ".") {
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
		if rt.Encoding == "^@" {
			// ObjC object out-params (^@) must be passed as *objc.ID or unsafe.Pointer
			// (or objc.CArray -> unsafe.Pointer), never objc.ID, uintptr, or raw Go slices.
			if goType == "unsafe.Pointer" || strings.HasPrefix(goType, "*") {
				return nil
			}
			return fmt.Errorf("Go type %q does not match ObjC out-param encoding %q", goType, rt.Encoding)
		}
		// Opaque C pointers (^?, ^v, ^{e5rt_*=}) returned as objc.ID are 8-byte pointers in x0.
		if isReturn && goType == "objc.ID" && (rt.Encoding == "^?" || rt.Encoding == "^v" || strings.HasPrefix(rt.Encoding, "^{")) {
			return nil
		}
		// Pre-existing const struct vimage2espresso_param * passed as 60B AAPCS64 indirect struct.
		if !isReturn && goType == "appleneuralengine.Vimage2espressoParam" && strings.HasPrefix(rt.Encoding, "^{vimage2espresso_param=") {
			return nil
		}
		if goType == "objc.ID" || goType == "uintptr" {
			return fmt.Errorf("Go type %q does not match pointer encoding %q", goType, rt.Encoding)
		}
		if goType == "unsafe.Pointer" || strings.HasPrefix(goType, "*") ||
			strings.HasSuffix(goType, "Ref") || strings.HasPrefix(goType, "[]") {
			return nil
		}
		return fmt.Errorf("Go type %q does not match pointer encoding %q", goType, rt.Encoding)

	case objcinspect.KindStruct:
		if goType == "struct{}" || goType == "objc.ID" || goType == "uintptr" ||
			goType == "unsafe.Pointer" || strings.HasPrefix(goType, "*") ||
			goType == "bool" || goType == "float32" || goType == "float64" ||
			isIntegerBuiltin(goType) || goType == "string" {
			return fmt.Errorf("Go type %q does not match struct encoding %q", goType, rt.Encoding)
		}
		return nil
	}
	return nil
}
