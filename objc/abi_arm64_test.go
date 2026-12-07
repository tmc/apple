//go:build darwin

package objc_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"unsafe"

	"github.com/tmc/apple/virtualization"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var (
	abiProbeOnce  sync.Once
	abiProbeClass objc.Class
	abiProbeErr   string

	lastPointerArg unsafe.Pointer
	lastPointerIdx uint32

	lastObjectArg objc.ID
	lastObjectIdx uint32

	lastStackArgs struct {
		a1 uint64
		a2 uint64
		a3 uint64
		a4 uint64
		a5 uint64
		a6 uint64
		a7 uint64
		a8 uint64
		a9 uint16
	}
)

func ensureABIProbeClass() (objc.Class, string) {
	abiProbeOnce.Do(func() {
		const name = "GoObjCSendABIProbe"
		if cls := objc.GetClass(name); cls != 0 {
			abiProbeClass = cls
			return
		}

		cls := objectivec.Objc_allocateClassPair(objc.GetClass("NSObject"), name, 0)
		if cls == 0 {
			abiProbeErr = "objc_allocateClassPair returned nil"
			return
		}

		if !objc.AddMethod(cls, objc.Sel("takePointer:index:"), objc.NewIMP(abiTakePointer), "v@:^vI") {
			abiProbeErr = "failed adding takePointer:index:"
			return
		}
		if !objc.AddMethod(cls, objc.Sel("takeObject:index:"), objc.NewIMP(abiTakeObject), "v@:@I") {
			abiProbeErr = "failed adding takeObject:index:"
			return
		}
		if !objc.AddMethod(cls, objc.Sel("takeStackA:b:c:d:e:f:g:h:i:"), objc.NewIMP(abiTakeStack), "v@:QQQQQQQQS") {
			abiProbeErr = "failed adding takeStackA:b:c:d:e:f:g:h:i:"
			return
		}

		objc.RegisterClassPair(cls)
		abiProbeClass = cls
	})
	return abiProbeClass, abiProbeErr
}

func newABIProbe(t *testing.T) objc.ID {
	t.Helper()

	cls, err := ensureABIProbeClass()
	if err != "" {
		t.Fatal(err)
	}
	if cls == 0 {
		t.Fatal("probe class is nil")
	}

	id := objc.Send[objc.ID](objc.ID(cls), objc.Sel("alloc"))
	if id == 0 {
		t.Fatal("alloc returned nil")
	}
	id = objc.Send[objc.ID](id, objc.Sel("init"))
	if id == 0 {
		t.Fatal("init returned nil")
	}
	return id
}

func abiTakePointer(_ objc.ID, _ objc.SEL, ptr unsafe.Pointer, idx uint32) {
	lastPointerArg = ptr
	lastPointerIdx = idx
}

func abiTakeObject(_ objc.ID, _ objc.SEL, id objc.ID, idx uint32) {
	lastObjectArg = id
	lastObjectIdx = idx
}

func abiTakeStack(_ objc.ID, _ objc.SEL, a1, a2, a3, a4, a5, a6, a7, a8 uint64, a9 uint16) {
	lastStackArgs = struct {
		a1 uint64
		a2 uint64
		a3 uint64
		a4 uint64
		a5 uint64
		a6 uint64
		a7 uint64
		a8 uint64
		a9 uint16
	}{
		a1: a1,
		a2: a2,
		a3: a3,
		a4: a4,
		a5: a5,
		a6: a6,
		a7: a7,
		a8: a8,
		a9: a9,
	}
}

func TestSendABIPointerAndUint32(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("arm64-specific ABI probe")
	}

	objc.AutoreleasePool(func() {
		probe := newABIProbe(t)
		var report [8]byte
		wantPtr := unsafe.Pointer(&report[0])
		lastPointerArg = nil
		lastPointerIdx = 0

		objc.Send[struct{}](probe, objc.Sel("takePointer:index:"), wantPtr, uint32(7))

		if lastPointerArg != wantPtr {
			t.Fatalf("pointer arg = %p, want %p", lastPointerArg, wantPtr)
		}
		if lastPointerIdx != 7 {
			t.Fatalf("pointer index = %d, want 7", lastPointerIdx)
		}
	})
}

func TestSendABIObjectAndUint32(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("arm64-specific ABI probe")
	}

	objc.AutoreleasePool(func() {
		probe := newABIProbe(t)
		want := objc.String("tab")
		lastObjectArg = 0
		lastObjectIdx = 0

		objc.Send[struct{}](probe, objc.Sel("takeObject:index:"), want, uint32(3))

		if lastObjectArg != want {
			t.Fatalf("object arg = %#x, want %#x", lastObjectArg, want)
		}
		if lastObjectIdx != 3 {
			t.Fatalf("object index = %d, want 3", lastObjectIdx)
		}
	})
}

func TestSendABIStackPassedScalars(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("arm64-specific ABI probe")
	}

	objc.AutoreleasePool(func() {
		probe := newABIProbe(t)
		lastStackArgs = struct {
			a1 uint64
			a2 uint64
			a3 uint64
			a4 uint64
			a5 uint64
			a6 uint64
			a7 uint64
			a8 uint64
			a9 uint16
		}{}

		objc.Send[struct{}](probe, objc.Sel("takeStackA:b:c:d:e:f:g:h:i:"),
			uint64(1), uint64(2), uint64(3), uint64(4), uint64(5),
			uint64(6), uint64(7), uint64(8), uint16(0x1234))

		if lastStackArgs.a1 != 1 || lastStackArgs.a2 != 2 || lastStackArgs.a3 != 3 || lastStackArgs.a4 != 4 ||
			lastStackArgs.a5 != 5 || lastStackArgs.a6 != 6 || lastStackArgs.a7 != 7 || lastStackArgs.a8 != 8 ||
			lastStackArgs.a9 != 0x1234 {
			t.Fatalf("stack args = %+v", lastStackArgs)
		}
	})
}

func TestABIProbeMethodEncodings(t *testing.T) {
	cls, err := ensureABIProbeClass()
	if err != "" {
		t.Fatal(err)
	}

	encoding := clangObjectiveCTypeEncodings(t)
	for typ, want := range map[string]string{
		"uint64_t":           "Q",
		"unsigned long":      "Q",
		"unsigned long long": "Q",
		"uint16_t":           "S",
	} {
		if got := encoding[typ]; got != want {
			t.Fatalf("clang @encode(%s) = %q, want %q", typ, got, want)
		}
	}

	prefix := encoding["void"] + encoding["id"] + encoding["SEL"]
	cases := []struct {
		selector string
		want     string
	}{
		{selector: "takePointer:index:", want: prefix + encoding["void *"] + encoding["uint32_t"]},
		{selector: "takeObject:index:", want: prefix + encoding["id"] + encoding["uint32_t"]},
		{selector: "takeStackA:b:c:d:e:f:g:h:i:", want: prefix + strings.Repeat(encoding["uint64_t"], 8) + encoding["uint16_t"]},
	}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			method := objectivec.Class_getInstanceMethod(cls, objectivec.SEL(objc.Sel(tc.selector)))
			if method == 0 {
				t.Fatalf("method %q not found", tc.selector)
			}
			if got := objc.GoString(objectivec.Method_getTypeEncoding(method)); got != tc.want {
				t.Fatalf("encoding = %q, want clang-derived %q", got, tc.want)
			}
		})
	}
}

func clangObjectiveCTypeEncodings(t *testing.T) map[string]string {
	t.Helper()

	const source = `
#include <objc/objc.h>
#include <stdint.h>
#include <stdio.h>

int main(void) {
	printf("void=%s\n", @encode(void));
	printf("id=%s\n", @encode(id));
	printf("SEL=%s\n", @encode(SEL));
	printf("void *=%s\n", @encode(void *));
	printf("uint16_t=%s\n", @encode(uint16_t));
	printf("uint32_t=%s\n", @encode(uint32_t));
	printf("uint64_t=%s\n", @encode(uint64_t));
	printf("unsigned long=%s\n", @encode(unsigned long));
	printf("unsigned long long=%s\n", @encode(unsigned long long));
	return 0;
}
`
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "encoding.m")
	binaryPath := filepath.Join(dir, "encoding")
	if err := os.WriteFile(sourcePath, []byte(source), 0o600); err != nil {
		t.Fatalf("write clang encoding probe: %v", err)
	}
	if out, err := exec.Command("xcrun", "clang", "-Werror", "-x", "objective-c", sourcePath, "-o", binaryPath).CombinedOutput(); err != nil {
		t.Fatalf("compile clang encoding probe: %v\n%s", err, out)
	}
	out, err := exec.Command(binaryPath).Output()
	if err != nil {
		t.Fatalf("run clang encoding probe: %v", err)
	}

	encodings := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		typ, encoding, ok := strings.Cut(line, "=")
		if !ok || typ == "" || encoding == "" {
			t.Fatalf("invalid clang encoding row %q", line)
		}
		encodings[typ] = encoding
	}
	return encodings
}

func TestVirtualMachineSelectorContracts(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("arm64-specific selector probe")
	}

	_ = virtualization.GetVZVirtualMachineClass()
	cls := objc.GetClass("VZVirtualMachine")
	if cls == 0 {
		t.Skip("VZVirtualMachine class unavailable")
	}

	cases := []struct {
		selector string
		wantArgs []string
	}{
		{selector: "sendKeyboardEvents:keyboardID:", wantArgs: []string{"@", ":", "^v", "I"}},
		{selector: "sendPointerNSEvent:pointingDeviceIndex:", wantArgs: []string{"@", ":", "@", "I"}},
		{selector: "sendIOHIDEvents:hidDeviceIndex:", wantArgs: []string{"@", ":", "^v", "I"}},
		{selector: "_processHIDReports:forDevice:deviceType:", wantArgs: []string{"@", ":", "^v", "I", "i"}},
	}

	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			method := objectivec.Class_getInstanceMethod(cls, objectivec.SEL(objc.Sel(tc.selector)))
			if method == 0 {
				if major := darwinMajorVersion(); major > 0 && major < 25 {
					t.Skipf("method %q unavailable on Darwin %d (requires macOS 26+)", tc.selector, major)
				}
				t.Fatalf("method %q not found", tc.selector)
			}

			fullEncoding := objc.GoString(objectivec.Method_getTypeEncoding(method))
			returnType := objc.GoString(objectivec.Method_copyReturnType(method))
			argCount := objectivec.Method_getNumberOfArguments(method)
			argTypes := make([]string, 0, argCount)
			for i := uint32(0); i < argCount; i++ {
				argTypes = append(argTypes, objc.GoString(objectivec.Method_copyArgumentType(method, i)))
			}

			t.Logf("selector=%s encoding=%q return=%q args=%v", tc.selector, fullEncoding, returnType, argTypes)
			if returnType != "v" {
				t.Fatalf("return type = %q, want %q", returnType, "v")
			}
			if len(argTypes) != len(tc.wantArgs) {
				t.Fatalf("arg count = %d, want %d (%v)", len(argTypes), len(tc.wantArgs), tc.wantArgs)
			}
			for i, want := range tc.wantArgs {
				if argTypes[i] != want {
					t.Fatalf("arg %d type = %q, want %q", i, argTypes[i], want)
				}
			}
		})
	}
}

func TestPrivateObjectInputSelectorContracts(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("arm64-specific selector probe")
	}

	cases := []struct {
		class    string
		selector string
		wantArgs []string
	}{
		{class: "_VZKeyboard", selector: "sendKeyEvents:", wantArgs: []string{"@", ":", "@"}},
		{class: "_VZHIDDevice", selector: "sendIOHIDEvents:", wantArgs: []string{"@", ":", "@"}},
		{class: "_VZKeyEvent", selector: "initWithEvent:", wantArgs: []string{"@", ":", "@"}},
		{class: "_VZIOHIDEvent", selector: "initWithIOHIDEvent:", wantArgs: []string{"@", ":", "^{__IOHIDEvent=}"}},
		{class: "_VZIOHIDEvent", selector: "event", wantArgs: []string{"@", ":"}},
	}

	for _, tc := range cases {
		t.Run(tc.class+"."+tc.selector, func(t *testing.T) {
			cls := objc.GetClass(tc.class)
			if cls == 0 {
				t.Skipf("%s unavailable", tc.class)
			}

			method := objectivec.Class_getInstanceMethod(cls, objectivec.SEL(objc.Sel(tc.selector)))
			if method == 0 {
				t.Fatalf("method %q not found on %s", tc.selector, tc.class)
			}

			returnType := objc.GoString(objectivec.Method_copyReturnType(method))
			argCount := objectivec.Method_getNumberOfArguments(method)
			argTypes := make([]string, 0, argCount)
			for i := uint32(0); i < argCount; i++ {
				argTypes = append(argTypes, objc.GoString(objectivec.Method_copyArgumentType(method, i)))
			}

			if tc.selector == "event" {
				if returnType != "^{__IOHIDEvent=}" {
					t.Fatalf("return type = %q, want ^{__IOHIDEvent=}", returnType)
				}
			} else if returnType != "v" && tc.selector[:4] == "init" {
				if returnType != "@" {
					t.Fatalf("return type = %q, want @ for init", returnType)
				}
			} else if returnType != "v" && tc.selector[:4] != "init" {
				t.Fatalf("return type = %q, want v", returnType)
			}

			if len(argTypes) != len(tc.wantArgs) {
				t.Fatalf("arg count = %d, want %d (%v)", len(argTypes), len(tc.wantArgs), tc.wantArgs)
			}
			for i, want := range tc.wantArgs {
				if argTypes[i] != want {
					t.Fatalf("arg %d type = %q, want %q", i, argTypes[i], want)
				}
			}
		})
	}
}

func darwinMajorVersion() int {
	rel, err := syscall.Sysctl("kern.osrelease")
	if err != nil {
		return 0
	}
	major, _, _ := strings.Cut(rel, ".")
	n, err := strconv.Atoi(major)
	if err != nil {
		return 0
	}
	return n
}
