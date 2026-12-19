//go:build darwin

package espresso

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/objc"
)

type objcRuntimeAPI struct {
	classGetInstanceMethod func(cls objc.Class, sel objc.SEL) uintptr
	classGetClassMethod    func(cls objc.Class, sel objc.SEL) uintptr
	methodGetTypeEncoding  func(m uintptr) *byte
	methodGetNumArgs       func(m uintptr) uint32
	methodCopyReturnType   func(m uintptr) *byte
	methodCopyArgType      func(m uintptr, idx uint32) *byte
	classGetInstanceVar    func(cls objc.Class, name *byte) uintptr
	ivarGetTypeEncoding    func(iv uintptr) *byte
	freePtr                func(p *byte)
}

func loadObjCRuntimeAPI(t *testing.T) objcRuntimeAPI {
	t.Helper()
	h, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY)
	if err != nil {
		t.Fatalf("dlopen libobjc: %v", err)
	}
	libc, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY)
	if err != nil {
		t.Fatalf("dlopen libSystem: %v", err)
	}
	var api objcRuntimeAPI
	purego.RegisterLibFunc(&api.classGetInstanceMethod, h, "class_getInstanceMethod")
	purego.RegisterLibFunc(&api.classGetClassMethod, h, "class_getClassMethod")
	purego.RegisterLibFunc(&api.methodGetTypeEncoding, h, "method_getTypeEncoding")
	purego.RegisterLibFunc(&api.methodGetNumArgs, h, "method_getNumberOfArguments")
	purego.RegisterLibFunc(&api.methodCopyReturnType, h, "method_copyReturnType")
	purego.RegisterLibFunc(&api.methodCopyArgType, h, "method_copyArgumentType")
	purego.RegisterLibFunc(&api.classGetInstanceVar, h, "class_getInstanceVariable")
	purego.RegisterLibFunc(&api.ivarGetTypeEncoding, h, "ivar_getTypeEncoding")
	purego.RegisterLibFunc(&api.freePtr, libc, "free")
	return api
}

func TestStructLayouts(t *testing.T) {
	if got := unsafe.Sizeof(EspressoBuffer{}); got != 168 {
		t.Fatalf("sizeof(EspressoBuffer) = %d, want 168", got)
	}
	var buf EspressoBuffer
	offsets := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Data", unsafe.Offsetof(buf.Data), 0x00},
		{"Reserved", unsafe.Offsetof(buf.Reserved), 0x08},
		{"Dim", unsafe.Offsetof(buf.Dim), 0x10},
		{"Stride", unsafe.Offsetof(buf.Stride), 0x30},
		{"Width", unsafe.Offsetof(buf.Width), 0x50},
		{"Height", unsafe.Offsetof(buf.Height), 0x58},
		{"Channels", unsafe.Offsetof(buf.Channels), 0x60},
		{"BatchNumber", unsafe.Offsetof(buf.BatchNumber), 0x68},
		{"SequenceLength", unsafe.Offsetof(buf.SequenceLength), 0x70},
		{"StrideWidth", unsafe.Offsetof(buf.StrideWidth), 0x78},
		{"StrideHeight", unsafe.Offsetof(buf.StrideHeight), 0x80},
		{"StrideChannels", unsafe.Offsetof(buf.StrideChannels), 0x88},
		{"StrideBatchNumber", unsafe.Offsetof(buf.StrideBatchNumber), 0x90},
		{"StrideSequenceLength", unsafe.Offsetof(buf.StrideSequenceLength), 0x98},
		{"StorageType", unsafe.Offsetof(buf.StorageType), 0xa0},
	}
	for _, tc := range offsets {
		if tc.got != tc.want {
			t.Errorf("offsetof(EspressoBuffer.%s) = %#x, want %#x", tc.name, tc.got, tc.want)
		}
	}

	if got := unsafe.Sizeof(EspressoNetworkCStruct{}); got != 16 {
		t.Fatalf("sizeof(EspressoNetworkCStruct) = %d, want 16", got)
	}
	var net EspressoNetworkCStruct
	if got := unsafe.Offsetof(net.Field0); got != 0 {
		t.Errorf("offsetof(EspressoNetworkCStruct.Field0) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(net.Field1); got != 8 {
		t.Errorf("offsetof(EspressoNetworkCStruct.Field1) = %d, want 8", got)
	}

	if got := unsafe.Sizeof(EspressoErrorInfo{}); got != 16 {
		t.Fatalf("sizeof(EspressoErrorInfo) = %d, want 16", got)
	}
	var ei EspressoErrorInfo
	if got := unsafe.Offsetof(ei.PlanPhase); got != 0 {
		t.Errorf("offsetof(EspressoErrorInfo.PlanPhase) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(ei.Status); got != 4 {
		t.Errorf("offsetof(EspressoErrorInfo.Status) = %d, want 4", got)
	}
	if got := unsafe.Offsetof(ei.Description); got != 8 {
		t.Errorf("offsetof(EspressoErrorInfo.Description) = %d, want 8", got)
	}

	// Verify live ivar encoding on EspressoDataFrameTensorAttachment.buffer.
	api := loadObjCRuntimeAPI(t)
	cls := objc.GetClass("EspressoDataFrameTensorAttachment")
	if cls == 0 {
		t.Fatal("EspressoDataFrameTensorAttachment class not found")
	}
	name := append([]byte("buffer"), 0)
	iv := api.classGetInstanceVar(cls, &name[0])
	if iv == 0 {
		t.Fatal("EspressoDataFrameTensorAttachment.buffer ivar not found")
	}
	enc := objc.GoString(api.ivarGetTypeEncoding(iv))
	wantEnc := `{?="data"^v"reserved"^v"dim"[4Q]"stride"[4Q]"width"Q"height"Q"channels"Q"batch_number"Q"sequence_length"Q"stride_width"Q"stride_height"Q"stride_channels"Q"stride_batch_number"Q"stride_sequence_length"Q"storage_type"i}`
	if enc != wantEnc {
		t.Errorf("live buffer ivar encoding = %s, want %s", enc, wantEnc)
	}
}

func TestLiveObjCClassesSelectorsEncodings(t *testing.T) {
	api := loadObjCRuntimeAPI(t)

	files, err := filepath.Glob("*.gen.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob *.gen.go: %v (count=%d)", err, len(files))
	}
	fset := token.NewFileSet()
	checkedClasses := 0
	checkedCalls := 0

	for _, fpath := range files {
		base := filepath.Base(fpath)
		if base == "functions.gen.go" || base == "types.gen.go" || base == "typedefs.gen.go" ||
			base == "blocks.gen.go" || base == "doc.gen.go" || base == "undefined_types.gen.go" ||
			strings.HasSuffix(base, "_protocol.gen.go") {
			continue
		}
		f, err := parser.ParseFile(fset, fpath, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", fpath, err)
		}
		var clsName string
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
				if bl, ok := call.Args[0].(*ast.BasicLit); ok {
					clsName = strings.Trim(bl.Value, `"`)
				}
			}
			return true
		})
		if clsName == "" {
			continue
		}
		c := objc.GetClass(clsName)
		if c == 0 {
			if clsName == "ANEServicesLog" {
				// Absent on macOS 26.6.2; handled safely by SendIfResponds and tested separately.
				continue
			}
			t.Errorf("missing live ObjC class %s (%s)", clsName, base)
			continue
		}
		checkedClasses++

		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			isClassMethod := false
			if fn.Recv != nil && len(fn.Recv.List) == 1 {
				if id, ok := fn.Recv.List[0].Type.(*ast.Ident); ok && strings.HasSuffix(id.Name, "Class") {
					isClassMethod = true
				}
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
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
				if id, ok := selExpr.X.(*ast.Ident); !ok || id.Name != "objc" {
					return true
				}
				if selExpr.Sel.Name != "Send" && selExpr.Sel.Name != "SendIfResponds" {
					return true
				}
				if len(call.Args) < 2 {
					return true
				}
				selCall, ok := call.Args[1].(*ast.CallExpr)
				if !ok || len(selCall.Args) != 1 {
					return true
				}
				bl, ok := selCall.Args[0].(*ast.BasicLit)
				if !ok {
					return true
				}
				selStr := strings.Trim(bl.Value, `"`)
				if selStr == "alloc" || selStr == "init" || selStr == "autorelease" || selStr == "new" || selStr == "retain" {
					return true
				}

				m := uintptr(0)
				if isClassMethod {
					m = api.classGetClassMethod(c, objc.Sel(selStr))
				} else {
					m = api.classGetInstanceMethod(c, objc.Sel(selStr))
				}
				if m == 0 {
					if isClassMethod {
						m = api.classGetInstanceMethod(c, objc.Sel(selStr))
					} else {
						m = api.classGetClassMethod(c, objc.Sel(selStr))
					}
					if m == 0 {
						t.Errorf("%s.%s (%s:%d): selector %q not found on live class", clsName, fn.Name.Name, base, fset.Position(call.Pos()).Line, selStr)
						return true
					}
				}
				checkedCalls++

				rtP := api.methodCopyReturnType(m)
				rt := objc.GoString(rtP)
				api.freePtr(rtP)

				nArgs := api.methodGetNumArgs(m)
				if int(nArgs)-2 != len(call.Args)-2 {
					t.Errorf("%s.%s (%s:%d): selector %q arity mismatch: live=%d go=%d", clsName, fn.Name.Name, base, fset.Position(call.Pos()).Line, selStr, int(nArgs)-2, len(call.Args)-2)
				}

				var retGo string
				switch x := idx.Index.(type) {
				case *ast.Ident:
					retGo = x.Name
				case *ast.SelectorExpr:
					if id, ok := x.X.(*ast.Ident); ok {
						retGo = id.Name + "." + x.Sel.Name
					}
				case *ast.StructType:
					retGo = "struct{}"
				}
				if rt == "v" && retGo != "struct{}" {
					t.Errorf("%s.%s (%s:%d): void selector %q uses Send[%s], want struct{}", clsName, fn.Name.Name, base, fset.Position(call.Pos()).Line, selStr, retGo)
				}
				if strings.Contains(rt, "shared_ptr") || strings.Contains(rt, "vector<") ||
					strings.Contains(rt, "map<") {
					t.Errorf("%s.%s (%s:%d): unguarded non-trivial C++ struct return %s", clsName, fn.Name.Name, base, fset.Position(call.Pos()).Line, rt)
				}
				if strings.Contains(rt, "[4Q][4Q]QQQQQQQQQQi") && retGo != "EspressoBuffer" {
					t.Errorf("%s.%s (%s:%d): espresso_buffer_t return uses Send[%s], want EspressoBuffer", clsName, fn.Name.Name, base, fset.Position(call.Pos()).Line, retGo)
				}
				for i := uint32(2); i < nArgs; i++ {
					ap := api.methodCopyArgType(m, i)
					ae := objc.GoString(ap)
					api.freePtr(ap)
					if strings.Contains(ae, "shared_ptr") || strings.Contains(ae, "vector<") ||
						strings.Contains(ae, "map<") {
						t.Errorf("%s.%s (%s:%d): unguarded non-trivial C++ struct arg[%d] %s", clsName, fn.Name.Name, base, fset.Position(call.Pos()).Line, i-2, ae)
					}
				}
				return true
			})
		}
	}

	if checkedClasses < 100 {
		t.Fatalf("checked only %d live classes, expected >= 100", checkedClasses)
	}
	if checkedCalls < 300 {
		t.Fatalf("checked only %d live ObjC calls, expected >= 300", checkedCalls)
	}

	// Spot-check fixed S1 selector encodings.
	mfCls := objc.GetClass("EspressoDataFrameMappedFile")
	mfMethod := api.classGetInstanceMethod(mfCls, objc.Sel("setBasePtr:"))
	if mfMethod == 0 {
		t.Fatal("EspressoDataFrameMappedFile.setBasePtr: not found")
	}
	ap := api.methodCopyArgType(mfMethod, 2)
	argEnc := objc.GoString(ap)
	api.freePtr(ap)
	if argEnc != "*" {
		t.Errorf("setBasePtr: arg0 encoding = %q, want \"*\"", argEnc)
	}

	etCls := objc.GetClass("ETTask")
	etMethod := api.classGetInstanceMethod(etCls, objc.Sel("moveToGPU:error:"))
	if etMethod == 0 {
		t.Fatal("ETTask.moveToGPU:error: not found")
	}
	ap2 := api.methodCopyArgType(etMethod, 2)
	argEnc2 := objc.GoString(ap2)
	api.freePtr(ap2)
	if argEnc2 != "i" {
		t.Errorf("moveToGPU:error: arg0 encoding = %q, want \"i\"", argEnc2)
	}
}

func TestANEServicesLogAbsentSafe(t *testing.T) {
	cls := GetANEServicesLogClass()
	_ = cls.Class()
	_ = cls.Alloc()
	_ = NewANEServicesLog()
	_ = cls.Handle()
	_ = cls.Services()
	_ = cls.Test()
	_ = cls.Verbose()
}

func TestMappedFileBasePtrType(t *testing.T) {
	// Compile-time assertions that BasePtr/SetBasePtr use unsafe.Pointer (raw
	// mmap base address), NOT string/C-string (which would store a dangling Go
	// pointer that dealloc later munmaps).
	var _ func(EspressoDataFrameMappedFile) unsafe.Pointer = EspressoDataFrameMappedFile.BasePtr
	var _ func(EspressoDataFrameMappedFile, unsafe.Pointer) = EspressoDataFrameMappedFile.SetBasePtr
}

func TestLiveQueryBlobDimensions(t *testing.T) {
	dir := t.TempDir()
	netPath := filepath.Join(dir, "model.espresso.net")
	shapePath := filepath.Join(dir, "model.espresso.shape")
	weightsPath := filepath.Join(dir, "model.espresso.weights")

	const netJSON = `{
  "storage": "model.espresso.weights",
  "format_version": 200,
  "layers": [
    {
      "name": "relu0",
      "type": "activation",
      "mode": 0,
      "bottom": "x",
      "top": "y",
      "weights": {}
    }
  ]
}
`
	const shapeJSON = `{
  "layer_shapes": {
    "x": { "k": 1, "w": 4, "n": 1, "h": 1, "_rank": 4 },
    "y": { "k": 1, "w": 4, "n": 1, "h": 1, "_rank": 4 }
  }
}
`
	if err := os.WriteFile(netPath, []byte(netJSON), 0o600); err != nil {
		t.Fatalf("write net: %v", err)
	}
	if err := os.WriteFile(shapePath, []byte(shapeJSON), 0o600); err != nil {
		t.Fatalf("write shape: %v", err)
	}
	if err := os.WriteFile(weightsPath, make([]byte, 16), 0o600); err != nil {
		t.Fatalf("write weights: %v", err)
	}

	ctx, err := EspressoCreateContext(EspressoPlatformCPU, -1)
	if err != nil || ctx == 0 {
		t.Fatalf("EspressoCreateContext(CPU) = (%#x, %v)", ctx, err)
	}
	defer EspressoContextDestroy(ctx)

	plan, err := EspressoCreatePlan(ctx, 0)
	if err != nil || plan == 0 {
		t.Fatalf("EspressoCreatePlan = (%#x, %v)", plan, err)
	}
	defer EspressoPlanDestroy(plan)

	pathBytes := append([]byte(netPath), 0)
	var net EspressoNetworkCStruct
	rc, err := EspressoPlanAddNetwork(uintptr(plan), &pathBytes[0], uint64(EspressoStorageFP32), &net)
	if err != nil || rc != 0 {
		t.Fatalf("EspressoPlanAddNetwork = (%d, %v)", rc, err)
	}
	if rc, err := EspressoPlanBuild(plan); err != nil || rc != 0 {
		t.Fatalf("EspressoPlanBuild = (%d, %v)", rc, err)
	}

	blobX := append([]byte("x"), 0)
	var dims [4]uint64
	rc, err = EspressoNetworkQueryBlobDimensions(uintptr(net.Field0), uintptr(net.Field1), uintptr(unsafe.Pointer(&blobX[0])), &dims)
	if err != nil || rc != 0 {
		t.Fatalf("EspressoNetworkQueryBlobDimensions(x) = (%d, %v)", rc, err)
	}
	want := [4]uint64{4, 1, 1, 1}
	if dims != want {
		t.Errorf("EspressoNetworkQueryBlobDimensions(x) = %v, want %v", dims, want)
	}
}

func TestCSymbolResolution(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "functions.gen.go", nil, 0)
	if err != nil {
		t.Fatalf("parse functions.gen.go: %v", err)
	}
	symRe := regexp.MustCompile(`^(espresso|e5rt)_`)
	var syms []string
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok || len(call.Args) < 4 {
			return true
		}
		// Direct FFI calls register a symbol address instead of a Go function.
		if id.Name != "registerFunc" && id.Name != "registerSymbol" {
			return true
		}
		if bl, ok := call.Args[3].(*ast.BasicLit); ok {
			sym := strings.Trim(bl.Value, `"`)
			if symRe.MatchString(sym) {
				syms = append(syms, sym)
			}
		}
		return true
	})
	if len(syms) < 350 {
		t.Fatalf("found only %d registered C symbols, expected >= 350", len(syms))
	}
	for _, sym := range syms {
		addr, err := SymbolAddress(sym)
		if err != nil || addr == 0 {
			t.Errorf("SymbolAddress(%q) = (%#x, %v), want non-zero address", sym, addr, err)
		}
	}
}

func TestLiveCAPIContextPlanAndErrorInfo(t *testing.T) {
	// Verify live EspressoPlatform constants with espresso_create_context.
	for _, tc := range []struct {
		name     string
		platform int32
	}{
		{"CPU", EspressoPlatformCPU},
		{"ANE", EspressoPlatformANE},
		{"GPU", EspressoPlatformGPU},
	} {
		ctx, err := EspressoCreateContext(tc.platform, -1)
		if err != nil {
			t.Fatalf("EspressoCreateContext(%s=%d): %v", tc.name, tc.platform, err)
		}
		if ctx == 0 {
			t.Errorf("EspressoCreateContext(%s=%d) returned 0", tc.name, tc.platform)
			continue
		}
		if err := EspressoContextDestroy(ctx); err != nil {
			t.Errorf("EspressoContextDestroy(%s): %v", tc.name, err)
		}
	}

	// Verify EspressoPlanGetErrorInfo (16B struct return) and EspressoPlanAddNetwork (*EspressoNetworkCStruct).
	ctx, err := EspressoCreateContext(EspressoPlatformCPU, -1)
	if err != nil || ctx == 0 {
		t.Fatalf("EspressoCreateContext(CPU) = (%#x, %v)", ctx, err)
	}
	defer EspressoContextDestroy(ctx)

	plan, err := EspressoCreatePlan(ctx, 0)
	if err != nil || plan == 0 {
		t.Fatalf("EspressoCreatePlan = (%#x, %v)", plan, err)
	}
	defer EspressoPlanDestroy(plan)

	info0, err := EspressoPlanGetErrorInfo(uintptr(plan))
	if err != nil {
		t.Fatalf("EspressoPlanGetErrorInfo initial: %v", err)
	}
	if info0.Status != 0 {
		t.Errorf("initial plan status = %d, want 0", info0.Status)
	}

	badPath := append([]byte("/nonexistent/model.espresso.net"), 0)
	var net EspressoNetworkCStruct
	rc, err := EspressoPlanAddNetwork(uintptr(plan), &badPath[0], uint64(EspressoStorageFP32), &net)
	if err != nil {
		t.Fatalf("EspressoPlanAddNetwork error: %v", err)
	}
	if rc == 0 {
		t.Error("EspressoPlanAddNetwork on nonexistent path returned 0, want non-zero")
	}

	info1, err := EspressoPlanGetErrorInfo(uintptr(plan))
	if err != nil {
		t.Fatalf("EspressoPlanGetErrorInfo after error: %v", err)
	}
	if info1.Status == 0 {
		t.Errorf("plan error status after bad add_network = 0, want non-zero")
	}
	if desc := info1.DescriptionString(); desc == "" {
		t.Errorf("plan error description after bad add_network is empty (x1 dropped?)")
	}

	// Verify EspressoBuffer layout & storage type constants via EspressoBufferPackTensorShape + EspressoBufferGetSize.
	dims := [4]uint64{1, 2, 3, 4}
	for _, tc := range []struct {
		name        string
		storageType int32
		elemBytes   uint64
	}{
		{"FP16", EspressoStorageFP16, 2},
		{"FP32", EspressoStorageFP32, 4},
		{"INT8", EspressoStorageINT8, 1},
		{"INT32", EspressoStorageINT32, 4},
		{"UINT8", EspressoStorageUINT8, 1},
	} {
		var b EspressoBuffer
		packRC, err := EspressoBufferPackTensorShape(uintptr(unsafe.Pointer(&b)), 4, uintptr(unsafe.Pointer(&dims[0])))
		if err != nil {
			t.Fatalf("EspressoBufferPackTensorShape(%s): %v", tc.name, err)
		}
		if packRC != 0 {
			t.Fatalf("EspressoBufferPackTensorShape(%s) rc = %d, want 0", tc.name, packRC)
		}
		b.StorageType = tc.storageType
		var sz uint64
		rc, err := EspressoBufferGetSize(&b, &sz)
		if err != nil {
			t.Fatalf("EspressoBufferGetSize(%s): %v", tc.name, err)
		}
		if rc != 0 {
			t.Errorf("EspressoBufferGetSize(%s) rc = %d, want 0", tc.name, rc)
		}
		want := uint64(4*3*2*1) * tc.elemBytes
		if sz != want {
			t.Errorf("EspressoBufferGetSize(%s) = %d, want %d", tc.name, sz, want)
		}
	}
}
