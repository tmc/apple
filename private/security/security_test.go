//go:build darwin

package security

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	pubsec "github.com/tmc/apple/security"
)

// cfRefPtr converts a borrowed CoreFoundation object handle (uintptr) to
// unsafe.Pointer for C FFI calls without tripping go vet's unsafeptr check.
func cfRefPtr(r corefoundation.CFStringRef) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&r))
}

func cfDictPtr(d corefoundation.CFDictionaryRef) corefoundation.CFTypeRef {
	return *(*corefoundation.CFTypeRef)(unsafe.Pointer(&d))
}

func TestBorrowedCFStringRefGlobals(t *testing.T) {
	globals := []struct {
		symbol string
		str    string
		ref    corefoundation.CFStringRef
	}{
		// ML-DSA (5 globals)
		{"kSecAttrKeyTypeMLDSA", KSecAttrKeyTypeMLDSA, KSecAttrKeyTypeMLDSARef},
		{"kSecAttrKeySizeMLDSA65", KSecAttrKeySizeMLDSA65, KSecAttrKeySizeMLDSA65Ref},
		{"kSecAttrKeySizeMLDSA87", KSecAttrKeySizeMLDSA87, KSecAttrKeySizeMLDSA87Ref},
		{"kSecKeyAlgorithmMLDSASignatureMessage", KSecKeyAlgorithmMLDSASignatureMessage, KSecKeyAlgorithmMLDSASignatureMessageRef},
		{"kSecKeySignatureParameterContext", KSecKeySignatureParameterContext, KSecKeySignatureParameterContextRef},
		// ML-KEM (4 globals)
		{"kSecAttrKeyTypeMLKEM", KSecAttrKeyTypeMLKEM, KSecAttrKeyTypeMLKEMRef},
		{"kSecAttrKeySizeMLKEM768", KSecAttrKeySizeMLKEM768, KSecAttrKeySizeMLKEM768Ref},
		{"kSecAttrKeySizeMLKEM1024", KSecAttrKeySizeMLKEM1024, KSecAttrKeySizeMLKEM1024Ref},
		{"kSecKeyAlgorithmKEMMLKEM", KSecKeyAlgorithmKEMMLKEM, KSecKeyAlgorithmKEMMLKEMRef},
		// Curve25519 (3 globals)
		{"kSecAttrKeyTypeEd25519", KSecAttrKeyTypeEd25519, KSecAttrKeyTypeEd25519Ref},
		{"kSecKeyAlgorithmEdDSASignatureMessageCurve25519SHA512", KSecKeyAlgorithmEdDSASignatureMessageCurve25519SHA512, KSecKeyAlgorithmEdDSASignatureMessageCurve25519SHA512Ref},
		{"kSecAttrKeyTypeX25519", KSecAttrKeyTypeX25519, KSecAttrKeyTypeX25519Ref},
	}

	keyCB := corefoundation.KCFTypeDictionaryKeyCallBacks
	valCB := corefoundation.KCFTypeDictionaryValueCallBacks

	for _, g := range globals {
		t.Run(g.symbol, func(t *testing.T) {
			if !SymbolAvailable(g.symbol) {
				if g.ref != 0 || g.str != "" {
					t.Fatalf("unavailable symbol %s should have zero ref and empty string, got ref=%#x str=%q", g.symbol, g.ref, g.str)
				}
				t.Skipf("%s unavailable on this macOS version", g.symbol)
			}

			if g.ref == 0 {
				t.Fatalf("%sRef is 0; expected borrowed CFStringRef", g.symbol)
			}
			if g.str == "" {
				t.Fatalf("%s Go string copy is empty", g.symbol)
			}

			// Verify CFEqual and borrowed no-release ownership via CFDictionary round-trip.
			keys := [1]corefoundation.CFStringRef{g.ref}
			vals := [1]corefoundation.CFStringRef{g.ref}
			dict := corefoundation.CFDictionaryCreate(
				corefoundation.KCFAllocatorDefault,
				unsafe.Pointer(&keys[0]),
				unsafe.Pointer(&vals[0]),
				1,
				&keyCB,
				&valCB,
			)
			if dict == 0 {
				t.Fatal("CFDictionaryCreate returned 0")
			}

			got := corefoundation.CFDictionaryGetValue(dict, cfRefPtr(g.ref))
			if got == nil {
				corefoundation.CFRelease(cfDictPtr(dict))
				t.Fatalf("CFDictionaryGetValue(%sRef) returned nil", g.symbol)
			}
			if !corefoundation.CFEqual(corefoundation.CFTypeRef(got), corefoundation.CFTypeRef(cfRefPtr(g.ref))) {
				corefoundation.CFRelease(cfDictPtr(dict))
				t.Fatalf("retrieved value is not CFEqual to %sRef", g.symbol)
			}

			// Release the dictionary; borrowed framework global must remain valid.
			corefoundation.CFRelease(cfDictPtr(dict))
			if !corefoundation.CFEqual(corefoundation.CFTypeRef(cfRefPtr(g.ref)), corefoundation.CFTypeRef(cfRefPtr(g.ref))) {
				t.Fatalf("%sRef invalid after CFDictionary release", g.symbol)
			}
		})
	}
}

func TestPrivateSecurityFunctionSignaturesAndAvailability(t *testing.T) {
	// Compile-time check that function signatures interoperate directly with
	// public security.SecKeyRef / security.SecKeyAlgorithm and CoreFoundation types.
	var (
		_ func(pubsec.SecKeyRef, pubsec.SecKeyAlgorithm, corefoundation.CFDataRef, corefoundation.CFDictionaryRef, *corefoundation.CFErrorRef) (corefoundation.CFDataRef, error) = SecKeyCreateMLDSASignature
		_ func(pubsec.SecKeyRef, pubsec.SecKeyAlgorithm, corefoundation.CFDataRef, *corefoundation.CFErrorRef) (corefoundation.CFDataRef, error)                                 = SecKeyCreateDecapsulatedKey
	)

	for _, sym := range []string{"SecKeyCreateMLDSASignature", "SecKeyCreateDecapsulatedKey"} {
		addr, err := SymbolAddress(sym)
		if !SymbolAvailable(sym) {
			if err == nil || addr != 0 {
				t.Fatalf("%s unavailable but SymbolAddress = (%#x, %v)", sym, addr, err)
			}
			t.Logf("%s unavailable on this macOS version: %v", sym, err)
			continue
		}
		if err != nil || addr == 0 {
			t.Fatalf("SymbolAddress(%q) = (%#x, %v), want non-zero address and nil error", sym, addr, err)
		}
	}
}

func TestAbsentSymbolHandling(t *testing.T) {
	const missing = "kSecAttrKeyTypeDoesNotExistInSecurity"
	if SymbolAvailable(missing) {
		t.Fatalf("SymbolAvailable(%q) = true, want false", missing)
	}
	if addr, err := SymbolAddress(missing); err == nil || addr != 0 {
		t.Fatalf("SymbolAddress(%q) = (%#x, %v), want (0, error)", missing, addr, err)
	} else {
		var unavail *unavailableSymbolError
		if !errors.As(err, &unavail) {
			t.Fatalf("SymbolAddress(%q) error type = %T, want *unavailableSymbolError", missing, err)
		}
	}

	// Simulate older macOS where SecKeyCreateMLDSASignature and
	// SecKeyCreateDecapsulatedKey are not exported: wrappers must return an
	// error gracefully without panicking.
	origMLDSA, origMLDSAErr := _secKeyCreateMLDSASignature, _secKeyCreateMLDSASignatureErr
	origDecap, origDecapErr := _secKeyCreateDecapsulatedKey, _secKeyCreateDecapsulatedKeyErr
	t.Cleanup(func() {
		_secKeyCreateMLDSASignature, _secKeyCreateMLDSASignatureErr = origMLDSA, origMLDSAErr
		_secKeyCreateDecapsulatedKey, _secKeyCreateDecapsulatedKeyErr = origDecap, origDecapErr
	})

	_secKeyCreateMLDSASignature = nil
	_secKeyCreateMLDSASignatureErr = missingSymbolError("SecKeyCreateMLDSASignature", "", nil)
	if out, err := SecKeyCreateMLDSASignature(0, 0, 0, 0, nil); err == nil || out != 0 {
		t.Fatalf("SecKeyCreateMLDSASignature when absent = (%#x, %v), want (0, error)", out, err)
	}

	_secKeyCreateDecapsulatedKey = nil
	_secKeyCreateDecapsulatedKeyErr = missingSymbolError("SecKeyCreateDecapsulatedKey", "", nil)
	if out, err := SecKeyCreateDecapsulatedKey(0, 0, 0, nil); err == nil || out != 0 {
		t.Fatalf("SecKeyCreateDecapsulatedKey when absent = (%#x, %v), want (0, error)", out, err)
	}
}

func TestSPIDocPrefixContract(t *testing.T) {
	const spiDocPrefix = "// SPI: undocumented; may change or disappear between OS releases."
	files, err := filepath.Glob("*.gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no *.gen.go files found")
	}
	checked := 0
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			var doc *ast.CommentGroup
			var what string
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				doc, what = d.Doc, d.Name.Name
			case *ast.GenDecl:
				if d.Tok == token.IMPORT {
					continue
				}
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() && s.Assign == 0 {
							what = s.Name.Name
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								what = n.Name
								break
							}
						}
					}
					if what != "" {
						break
					}
				}
				if what == "" {
					continue
				}
				doc = d.Doc
			}
			checked++
			if doc == nil || doc.List[0].Text != spiDocPrefix {
				t.Errorf("%s: %s: doc comment does not begin with %q", fset.Position(decl.Pos()), what, spiDocPrefix)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no exported declarations checked")
	}
}
