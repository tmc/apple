package swiftgate

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"
)

func TestCoverageRejectsDamagedEvidence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*packageBaseline, *census, *ledger)
		want   string
	}{
		{name: "intact"},
		{"old census schema", func(_ *packageBaseline, c *census, _ *ledger) { c.DeclarationIdentityVersion = 0 }, "declaration identity version 0"},
		{"old ledger schema", func(_ *packageBaseline, _ *census, l *ledger) { l.DeclarationIdentityVersion = 0 }, "ledger declaration identity version"},
		{"dirty generator", func(_ *packageBaseline, c *census, _ *ledger) { c.GeneratorModified = true }, "wrong generator revision"},
		{"duplicate census ID", func(_ *packageBaseline, c *census, _ *ledger) {
			c.Declarations = append(c.Declarations, c.Declarations[0])
		}, "duplicate census declaration"},
		{"duplicate ledger ID", func(_ *packageBaseline, _ *census, l *ledger) {
			l.Declarations[2] = l.Declarations[0]
		}, "duplicate ledger declaration"},
		{"outside census", func(_ *packageBaseline, _ *census, l *ledger) { l.OperationCounts.OutsideCensus++ }, "operation counts"},
		{"unaccounted", func(_ *packageBaseline, _ *census, l *ledger) {
			l.Declarations[1].Generation = "unaccounted"
		}, "unaccounted"},
		{"unexplained skip", func(_ *packageBaseline, _ *census, l *ledger) {
			l.Declarations[1].SkipReasons = []string{""}
		}, "empty skip reason"},
		{"stale denominator", func(b *packageBaseline, _ *census, _ *ledger) { b.Available-- }, "available declaration population"},
		{"changed availability", func(_ *packageBaseline, _ *census, l *ledger) {
			l.Declarations[0].IntroducedMacOS = "25.0"
		}, "does not match census"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hash, revision := strings.Repeat("a", 64), strings.Repeat("b", 40)
			metadata := fmt.Sprintf(`"module":"Demo","target":"arm64e-apple-macosx14.0","macosFilter":"26.0","interfaceSHA256":%q,"compiler":"Swift Compiler"`, hash)
			const generated = `"id":"call","name":"live","kind":"function","public":true,"verdict":"direct","introducedMacOS":"26.0"`
			const skipped = `"id":"skip","name":"other","kind":"function","public":true,"verdict":"direct"`
			const unavailable = `"id":"later","name":"later","kind":"function","public":true,"verdict":"unavailable"`
			var c census
			mustDecode(t, &c, fmt.Sprintf(`{%s,"declarationIdentityVersion":1,"generatorRevision":%q,"declarations":[{%s},{%s},{%s}]}`, metadata, revision, generated, skipped, unavailable))
			var l ledger
			mustDecode(t, &l, fmt.Sprintf(`{
				"target":"arm64-apple-macos14.0","interfaces":[{%s}],"declarationIdentityVersion":1,
				"counts":{"generated":1,"skipped":1,"unavailable":1},
				"operationCounts":{"matched":1,"outsideCensus":0,"noDeclarationID":0},
				"declarations":[
					{%s,"module":"Demo","generation":"generated","operations":[{"name":"Live","symbol":"$sLive"}]},
					{%s,"module":"Demo","generation":"skipped","skipReasons":["unsupported Swift type"]},
					{%s,"module":"Demo","generation":"unavailable"}
				]
			}`, metadata, generated, skipped, unavailable))
			b := packageBaseline{
				GeneratorRevision: revision, GenerationTarget: l.Target,
				Interfaces: slices.Clone(l.Interfaces), Population: 3, Available: 2,
				Counts: map[string]int{"generated": 1, "skipped": 1, "unavailable": 1}, MatchedOperations: 1,
			}
			if tc.change != nil {
				tc.change(&b, &c, &l)
			}
			_, err := checkCoverage(b, []census{c}, l)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func mustDecode(t *testing.T, dst any, src string) {
	t.Helper()
	if err := json.Unmarshal([]byte(src), dst); err != nil {
		t.Fatal(err)
	}
}

func TestMetadataSpecializations(t *testing.T) {
	const src = `package demo
var opts = []swiftgo.Option{swiftgo.WithMinimumMacOS("14.0")}
func (t GenericType) SwiftType(args ...Type) (Type, error) {
	acc, err := t.lib.Resolve("$sGenericMa")
	return t.lib.InstantiateGeneric(acc, args)
}
func (t GenericIntType) SwiftType() (Type, error) {
	acc, err := t.lib.Resolve("$sGenericMa")
	arg, err := t.lib.TypeByMangledName("Si")
	return t.lib.InstantiateGeneric(acc, arg)
}
func (t GenericStringType) SwiftType() (Type, error) {
	acc, err := t.lib.Resolve("$sGenericMa")
	arg, err := t.lib.TypeByMangledName("SS")
	return t.lib.InstantiateGeneric(acc, arg)
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "specialized.gen.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if errs := checkSyntax(fset, []*ast.File{file}, version{major: 14}, nil, nil); len(errs) != 0 {
		t.Fatal(errs)
	}
	file, err = parser.ParseFile(fset, "duplicate_specialization.gen.go", strings.Replace(src, `"SS"`, `"Si"`, 1), parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	errs := checkSyntax(fset, []*ast.File{file}, version{major: 14}, nil, nil)
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "GenericIntType and GenericStringType") {
		t.Fatalf("got %v, want duplicate Int specialization", errs)
	}
}

func TestBindingsRejectUnsafeResolution(t *testing.T) {
	const original = `package demo
var opts = []swiftgo.Option{swiftgo.WithMinimumMacOS("14.0")}
var planFuture = swiftcall.Plan{Symbol: "$sFuture"}
func (t DemoType) SwiftType() (Type, error) {
	if !swiftgo.MacOSAtLeast(26, 0) { return Type{}, swiftgo.ErrUnavailable }
	return t.lib.TypeByAccessor("$sDemoMa")
}
func (l Library) Future() int {
	if !swiftgo.MacOSAtLeast(26, 1) { l.recordError(swiftgo.ErrUnavailable); return 0 }
	return l.call(planFuture)
}
`
	rows := map[string]ledgerRow{
		"call": {
			declaration: declaration{IntroducedMacOS: "26.1"},
			Operations:  []operation{{Name: "Future", Symbol: "$sFuture"}},
		},
		"meta": {
			declaration:    declaration{IntroducedMacOS: "26.0"},
			GoType:         "Demo",
			MetadataSymbol: "$sDemoMa",
		},
	}
	for _, tc := range []struct {
		name, old, new, want string
	}{
		{name: "intact"},
		{"duplicate", original, original + `
func (t AliasType) SwiftType() (Type, error) {
	if !swiftgo.MacOSAtLeast(26, 0) { return Type{}, swiftgo.ErrUnavailable }
	return t.lib.Resolve("$sDemoMa")
}
`, "bound by DemoType and AliasType"},
		{"too low", "MacOSAtLeast(26, 1)", "MacOSAtLeast(26, 0)", "without a preceding macOS 26.1 guard"},
		{"redundant", "MacOSAtLeast(26, 1)", "MacOSAtLeast(14, 0)", "redundant macOS 14.0 guard"},
		{"wrong package version", `WithMinimumMacOS("14.0")`, `WithMinimumMacOS("13.0")`, "differs from baseline"},
		{"nested", "if !swiftgo.MacOSAtLeast(26, 0) { return Type{}, swiftgo.ErrUnavailable }",
			"if t.ok { if !swiftgo.MacOSAtLeast(26, 0) { return Type{}, swiftgo.ErrUnavailable } }", "without a preceding macOS 26.0 guard"},
		{"late", `if !swiftgo.MacOSAtLeast(26, 0) { return Type{}, swiftgo.ErrUnavailable }
	return t.lib.TypeByAccessor("$sDemoMa")`,
			`typ, err := t.lib.TypeByAccessor("$sDemoMa")
	if !swiftgo.MacOSAtLeast(26, 0) { return Type{}, swiftgo.ErrUnavailable }
	return typ, err`, "without a preceding macOS 26.0 guard"},
		{"unlocated op", "planFuture)", "planUnknown)", "cannot locate macOS 26.1 binding"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := original
			if tc.old != "" {
				src = strings.Replace(src, tc.old, tc.new, 1)
			}
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "demo.gen.go", src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			errs := checkSyntax(fset, []*ast.File{file}, version{major: 14}, nil, rows)
			if tc.want == "" {
				if len(errs) != 0 {
					t.Fatal(errs)
				}
			} else if !slices.ContainsFunc(errs, func(err error) bool {
				return strings.Contains(err.Error(), tc.want)
			}) {
				t.Errorf("got %v, want error containing %q", errs, tc.want)
			}
		})
	}
}

func TestBindingsUseRuntimeSymbols(t *testing.T) {
	const src = `package demo
var opts = []swiftgo.Option{swiftgo.WithMinimumMacOS("14.0")}
var async = swiftasync.Plan{Symbol: "$sAsyncTu"}
var first = swiftcall.Plan{Symbol: "$sFirst"}
var second = swiftcall.Plan{Symbol: "$sSecond"}
func (l Library) Async() error {
	if !swiftgo.MacOSAtLeast(26, 0) { return swiftgo.ErrUnavailable }
	return l.asyncFunc(async.Symbol)
}
func (l Library) Chain() error {
	if !swiftgo.MacOSAtLeast(26, 0) { return swiftgo.ErrUnavailable }
	return l.chain(first, second)
}
func (l Library) Empty() error {
	if !swiftgo.MacOSAtLeast(26, 0) { return swiftgo.ErrUnavailable }
	return l.newValue()
}
`
	rows := map[string]ledgerRow{"runtime": {
		declaration: declaration{IntroducedMacOS: "26.0"},
		Operations: []operation{
			{Name: "Async", Symbol: "$sAsync", BindingSymbols: []string{"$sAsyncTu"}},
			{Name: "Chain", Symbol: "$sChain", BindingSymbols: []string{"$sFirst", "$sSecond"}},
			{Name: "Empty", Symbol: "$sEmpty", BindingSymbols: []string{}},
		},
	}}
	scan := func(src string) []error {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "runtime.gen.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return checkSyntax(fset, []*ast.File{file}, version{major: 14}, nil, rows)
	}
	if errs := scan(src); len(errs) != 0 {
		t.Fatal(errs)
	}
	const guard = "if !swiftgo.MacOSAtLeast(26, 0) { return swiftgo.ErrUnavailable }"
	mutated := strings.Replace(src, guard, "_ = l.chain(first, second)", 1)
	mutated = strings.Replace(mutated, "return l.asyncFunc(async.Symbol)", guard+"\n\treturn l.asyncFunc(async.Symbol)", 1)
	// Plan references in the wrong method cannot satisfy the pinned binding.
	mutated = strings.Replace(mutated, "return l.chain(first, second)", "return nil", 1)
	errs := scan(mutated)
	if len(errs) != 2 {
		t.Fatalf("got %v, want both missing chain binding symbols", errs)
	}
	for _, err := range errs {
		if !strings.Contains(err.Error(), "cannot locate macOS 26.0 binding") {
			t.Fatal(err)
		}
	}
}
