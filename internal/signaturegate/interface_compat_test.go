// Copyright 2026 The tmc/apple Authors. All rights reserved.

package signaturegate

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Exported I* interfaces in github.com/tmc/apple are bidirectional API contracts:
//
//   - Removing a method or embedded interface breaks callers invoking methods
//     through the interface.
//   - Adding a method or embedded interface breaks external types implementing
//     the interface (e.g., an external wrapper implementing
//     IANEInMemoryModelDescriptor against v0.7.2 broke when 54df013ca added
//     PerFileHashes to the interface).
//   - Removing a concrete method from the corresponding exported struct breaks
//     callers using the concrete type.
//   - Adding a new method ONLY to the concrete struct (without modifying the I*
//     interface) is non-breaking and allowed.
//
// interfaceBaselineRev is pinned to v0.7.4 (the published release after
// 19345c47a moved 59 new private/appleneuralengine methods off IANE* interfaces
// back onto the concrete ANE* types to restore v0.7.2 interface compatibility).
// It differs from baselineRev (v0.7.3) because v0.7.3 briefly carried those 59
// interface additions. Set APPLE_GATE_BASE to compare against another revision
// (for example v0.7.2 or v0.7.3) for a one-off check.
const interfaceBaselineRev = "1e6a9c8936494f5af133ac49643febca92f60f82"

// knownInterfaceFindings lists accepted interface compatibility findings
// against interfaceBaselineRev, keyed by the exact finding string.
// Any entry that no longer reproduces fails the test so stale entries are
// removed promptly.
var knownInterfaceFindings = map[string]string{}

func TestInterfaceCompatibilityAgainstBaseline(t *testing.T) {
	if testing.Short() {
		t.Skip("compares every generated file at two revisions; run without -short")
	}
	root := repoRoot(t)
	base := os.Getenv("APPLE_GATE_BASE")
	if base == "" {
		base = interfaceBaselineRev
	}
	if _, err := git(root, "rev-parse", "--verify", base+"^{commit}"); err != nil {
		t.Fatalf("baseline %q does not resolve: %v", base, err)
	}
	if os.Getenv("APPLE_GATE_BASE") == "" {
		if _, err := git(root, "merge-base", "--is-ancestor", base, "HEAD"); err != nil {
			left, _ := git(root, "rev-list", "--count", base+"..HEAD")
			right, _ := git(root, "rev-list", "--count", "HEAD.."+base)
			t.Fatalf("interfaceBaselineRev %s is not an ancestor of HEAD: %s commit(s) on HEAD are not in it "+
				"and %s commit(s) in it are not on HEAD",
				base, strings.TrimSpace(string(left)), strings.TrimSpace(string(right)))
		}
	}

	files := generatedFiles(t, root)
	if len(files) == 0 {
		t.Fatal("no generated files found; the gate would pass without comparing anything")
	}

	names := make([]string, len(files))
	for i, path := range files {
		names[i] = rel(root, path)
	}
	baseSrc, err := gitBlobs(root, base, names)
	if err != nil {
		t.Fatalf("reading %s: %v", base, err)
	}

	pkgMethodsCache := map[string]map[string]map[string]bool{}
	pkgMethodsFor := func(filePath string) func() map[string]map[string]bool {
		return func() map[string]map[string]bool {
			dir := filepath.Dir(filePath)
			if m, ok := pkgMethodsCache[dir]; ok {
				return m
			}
			m := packageConcreteMethods(dir)
			pkgMethodsCache[dir] = m
			return m
		}
	}

	var (
		compared  int
		identical int
		added     int
		removed   int
		unparsed  int
		findings  []string
	)
	for i, path := range files {
		name := names[i]
		oldSrc, ok := baseSrc[name]
		if !ok {
			added++
			continue
		}
		newSrc, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			removed++
			continue
		}
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if bytes.Equal(oldSrc, newSrc) {
			compared++
			identical++
			continue
		}
		oldFile, err1 := parseGo(name, oldSrc)
		newFile, err2 := parseGo(name, newSrc)
		if err1 != nil || err2 != nil {
			unparsed++
			continue
		}
		compared++
		findings = append(findings, interfaceCompatFindingsWithPkg(name, oldFile, newFile, pkgMethodsFor(path))...)
	}

	t.Logf("compared %d file(s) against %s (%d byte-identical); %d not in baseline, %d removed since listing, %d unparsable",
		compared, base, identical, added, removed, unparsed)
	if compared == 0 {
		t.Fatalf("every generated file was skipped; nothing was compared")
	}

	sort.Strings(findings)
	seen := map[string]bool{}
	var unexpected []string
	for _, f := range findings {
		if _, known := knownInterfaceFindings[f]; known {
			seen[f] = true
			continue
		}
		unexpected = append(unexpected, f)
	}
	t.Logf("%d interface compatibility finding(s): %d listed in knownInterfaceFindings, %d new",
		len(findings), len(seen), len(unexpected))

	if len(unexpected) > 0 {
		t.Errorf("%d of %d interface compatibility finding(s) against %s are not in knownInterfaceFindings:\n%s",
			len(unexpected), len(findings), base, strings.Join(unexpected, "\n"))
	}

	var stale []string
	for f := range knownInterfaceFindings {
		if !seen[f] {
			stale = append(stale, f)
		}
	}
	if len(stale) > 0 {
		sort.Strings(stale)
		t.Errorf("%d of %d entry(s) in knownInterfaceFindings no longer reproduce; delete them:\n%s",
			len(stale), len(knownInterfaceFindings), strings.Join(stale, "\n"))
	}
}

func TestNoUncommittedInterfaceBreakage(t *testing.T) {
	root := repoRoot(t)

	files := generatedFiles(t, root)
	if len(files) == 0 {
		t.Fatal("no generated files found; the gate would pass without comparing anything")
	}

	out, err := git(root, "diff", "--name-only", "--diff-filter=d", "HEAD", "--", "*.gen.go")
	if err != nil {
		t.Fatalf("listing modified files: %v", err)
	}
	expected := map[string]bool{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		if line != "" && !inNestedModule(root, line) {
			expected[line] = true
		}
	}
	if len(expected) == 0 {
		t.Logf("compared 0 modified file(s) against HEAD; 0 interface compatibility finding(s)")
		return
	}

	var modified []string
	for _, path := range files {
		name := rel(root, path)
		if expected[name] {
			modified = append(modified, name)
		}
	}
	headSrc, err := gitBlobs(root, "HEAD", modified)
	if err != nil {
		t.Fatalf("reading HEAD: %v", err)
	}

	pkgMethodsCache := map[string]map[string]map[string]bool{}
	pkgMethodsFor := func(filePath string) func() map[string]map[string]bool {
		return func() map[string]map[string]bool {
			dir := filepath.Dir(filePath)
			if m, ok := pkgMethodsCache[dir]; ok {
				return m
			}
			m := packageConcreteMethods(dir)
			pkgMethodsCache[dir] = m
			return m
		}
	}

	var (
		compared int
		findings []string
	)
	for _, name := range modified {
		oldSrc, ok := headSrc[name]
		if !ok {
			continue
		}
		fullPath := filepath.Join(root, name)
		newSrc, err := os.ReadFile(fullPath)
		if err != nil {
			continue
		}
		if bytes.Equal(oldSrc, newSrc) {
			continue
		}
		oldFile, err1 := parseGo(name, oldSrc)
		newFile, err2 := parseGo(name, newSrc)
		if err1 != nil || err2 != nil {
			continue
		}
		compared++
		delete(expected, name)
		findings = append(findings, interfaceCompatFindingsWithPkg(name, oldFile, newFile, pkgMethodsFor(fullPath))...)
	}

	if len(expected) > 0 {
		var missed []string
		for name := range expected {
			missed = append(missed, name)
		}
		sort.Strings(missed)
		t.Errorf("git reports %d modified generated file(s) this test did not compare:\n%s",
			len(missed), strings.Join(missed, "\n"))
	}

	sort.Strings(findings)
	t.Logf("compared %d modified file(s) against HEAD; %d interface compatibility finding(s)", compared, len(findings))
	if len(findings) > 0 {
		t.Errorf("%d interface compatibility finding(s) in the working tree that HEAD does not carry:\n%s",
			len(findings), strings.Join(findings, "\n"))
	}
}

type ifaceDecl struct {
	embeds  map[string]bool
	methods map[string]string // method name -> canonical signature
}

// interfaceCompatFindings checks bidirectional compatibility of exported I*
// interfaces and concrete method availability on their corresponding exported
// struct types between oldFile and newFile.
func interfaceCompatFindings(name string, oldFile, newFile *ast.File) []string {
	return interfaceCompatFindingsWithPkg(name, oldFile, newFile, nil)
}

// interfaceCompatFindingsWithPkg is like interfaceCompatFindings, but when a
// concrete method is absent from newFile it optionally consults pkgMethods
// (all non-test .go files in the same package directory) so methods relocated
// to a hand-written compatibility file (such as legacy_compat.go) remain
// recognized as available on the concrete type.
func interfaceCompatFindingsWithPkg(name string, oldFile, newFile *ast.File, pkgMethods func() map[string]map[string]bool) []string {
	oldIfaces := exportedClassInterfaces(oldFile)
	newIfaces := exportedClassInterfaces(newFile)

	var out []string
	for ifaceName, oldIface := range oldIfaces {
		newIface, ok := newIfaces[ifaceName]
		if !ok {
			out = append(out, fmt.Sprintf("%s: %s: exported interface removed", name, ifaceName))
			continue
		}
		for emb := range oldIface.embeds {
			if !newIface.embeds[emb] {
				out = append(out, fmt.Sprintf("%s: %s: embedded interface %s removed", name, ifaceName, emb))
			}
		}
		for emb := range newIface.embeds {
			if !oldIface.embeds[emb] {
				out = append(out, fmt.Sprintf("%s: %s: embedded interface %s added", name, ifaceName, emb))
			}
		}
		for method, oldSig := range oldIface.methods {
			newSig, ok := newIface.methods[method]
			if !ok {
				out = append(out, fmt.Sprintf("%s: %s.%s: interface method removed", name, ifaceName, method))
				continue
			}
			if newSig != oldSig {
				out = append(out, fmt.Sprintf("%s: %s.%s: interface method signature changed: %s -> %s", name, ifaceName, method, oldSig, newSig))
			}
		}
		for method := range newIface.methods {
			if _, ok := oldIface.methods[method]; !ok {
				out = append(out, fmt.Sprintf("%s: %s.%s: interface method added", name, ifaceName, method))
			}
		}
	}

	// Check concrete method availability on exported struct types corresponding
	// to exported I* interfaces (e.g. IANEInMemoryModelDescriptor ->
	// ANEInMemoryModelDescriptor). Concrete-only additions are non-breaking;
	// concrete removals break callers using the concrete type.
	oldStructs := exportedStructs(oldFile)
	newStructs := exportedStructs(newFile)
	oldMethods := exportedConcreteMethods(oldFile)
	newMethods := exportedConcreteMethods(newFile)

	checkedStructs := map[string]bool{}
	checkConcrete := func(ifaceName string) {
		structName := strings.TrimPrefix(ifaceName, "I")
		if checkedStructs[structName] || !oldStructs[structName] {
			return
		}
		checkedStructs[structName] = true
		if !newStructs[structName] {
			out = append(out, fmt.Sprintf("%s: %s: concrete struct removed", name, structName))
			return
		}
		for method := range oldMethods[structName] {
			if newMethods[structName][method] {
				continue
			}
			if pkgMethods != nil && pkgMethods()[structName][method] {
				continue
			}
			out = append(out, fmt.Sprintf("%s: %s.%s: concrete method removed", name, structName, method))
		}
	}
	for ifaceName := range oldIfaces {
		checkConcrete(ifaceName)
	}
	for ifaceName := range newIfaces {
		checkConcrete(ifaceName)
	}

	sort.Strings(out)
	return out
}

// packageConcreteMethods collects all exported concrete methods declared in
// non-test .go files directly inside dir.
func packageConcreteMethods(dir string) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		file, err := parseGo(name, src)
		if err != nil {
			continue
		}
		for recv, methods := range exportedConcreteMethods(file) {
			if out[recv] == nil {
				out[recv] = map[string]bool{}
			}
			for m := range methods {
				out[recv][m] = true
			}
		}
	}
	return out
}

func isExportedClassInterface(name string) bool {
	return len(name) >= 2 && name[0] == 'I' && name[1] >= 'A' && name[1] <= 'Z'
}

func exportedClassInterfaces(file *ast.File) map[string]ifaceDecl {
	out := map[string]ifaceDecl{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || !isExportedClassInterface(ts.Name.Name) {
				continue
			}
			it, ok := ts.Type.(*ast.InterfaceType)
			if !ok {
				continue
			}
			d := ifaceDecl{
				embeds:  map[string]bool{},
				methods: map[string]string{},
			}
			if it.Methods != nil {
				for _, field := range it.Methods.List {
					if len(field.Names) == 0 {
						d.embeds[render(field.Type)] = true
						continue
					}
					ft, ok := field.Type.(*ast.FuncType)
					if !ok {
						continue
					}
					sig := canonicalFuncSig(ft)
					for _, id := range field.Names {
						d.methods[id.Name] = sig
					}
				}
			}
			out[ts.Name.Name] = d
		}
	}
	return out
}

func exportedStructs(file *ast.File) map[string]bool {
	out := map[string]bool{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || !ts.Name.IsExported() {
				continue
			}
			if _, ok := ts.Type.(*ast.StructType); ok {
				out[ts.Name.Name] = true
			}
		}
	}
	return out
}

func exportedConcreteMethods(file *ast.File) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !fn.Name.IsExported() || fn.Recv == nil || len(fn.Recv.List) != 1 {
			continue
		}
		recv := strings.TrimPrefix(render(fn.Recv.List[0].Type), "*")
		if out[recv] == nil {
			out[recv] = map[string]bool{}
		}
		out[recv][fn.Name.Name] = true
	}
	return out
}

// canonicalFuncSig renders a function signature without parameter or result
// names, expanding grouped parameters (e.g. "a, b int" -> "int, int") so
// parameter renames do not look like interface signature changes.
func canonicalFuncSig(ft *ast.FuncType) string {
	var b strings.Builder
	b.WriteByte('(')
	writeFieldTypes(&b, ft.Params)
	b.WriteByte(')')
	if resCount := count(ft.Results); resCount > 0 {
		b.WriteByte(' ')
		if resCount > 1 {
			b.WriteByte('(')
		}
		writeFieldTypes(&b, ft.Results)
		if resCount > 1 {
			b.WriteByte(')')
		}
	}
	return b.String()
}

func writeFieldTypes(b *strings.Builder, fields *ast.FieldList) {
	if fields == nil {
		return
	}
	first := true
	for _, field := range fields.List {
		rendered := render(field.Type)
		n := len(field.Names)
		if n == 0 {
			n = 1
		}
		for range n {
			if !first {
				b.WriteString(", ")
			}
			first = false
			b.WriteString(rendered)
		}
	}
}

func TestInterfaceCompatFindings(t *testing.T) {
	const base = `package appleneuralengine

type ANEInMemoryModelDescriptor struct{ objectivec.Object }

type IANEInMemoryModelDescriptor interface {
	objectivec.IObject
	HexStringIdentifier() objectivec.IObject
	NetworkTextHash() string
}

func (a ANEInMemoryModelDescriptor) HexStringIdentifier() objectivec.IObject { return nil }
func (a ANEInMemoryModelDescriptor) NetworkTextHash() string { return "" }
`

	tests := []struct {
		name string
		old  string
		new  string
		want []string
	}{
		{
			name: "added method on exported I* interface breaks external implementers",
			old:  base,
			new: `package appleneuralengine

type ANEInMemoryModelDescriptor struct{ objectivec.Object }

type IANEInMemoryModelDescriptor interface {
	objectivec.IObject
	HexStringIdentifier() objectivec.IObject
	NetworkTextHash() string
	PerFileHashes() foundation.INSDictionary
}

func (a ANEInMemoryModelDescriptor) HexStringIdentifier() objectivec.IObject { return nil }
func (a ANEInMemoryModelDescriptor) NetworkTextHash() string { return "" }
func (a ANEInMemoryModelDescriptor) PerFileHashes() foundation.INSDictionary { return nil }
`,
			want: []string{"IANEInMemoryModelDescriptor.PerFileHashes: interface method added"},
		},
		{
			name: "removed method on exported I* interface breaks callers",
			old:  base,
			new: `package appleneuralengine

type ANEInMemoryModelDescriptor struct{ objectivec.Object }

type IANEInMemoryModelDescriptor interface {
	objectivec.IObject
	NetworkTextHash() string
}

func (a ANEInMemoryModelDescriptor) HexStringIdentifier() objectivec.IObject { return nil }
func (a ANEInMemoryModelDescriptor) NetworkTextHash() string { return "" }
`,
			want: []string{"IANEInMemoryModelDescriptor.HexStringIdentifier: interface method removed"},
		},
		{
			name: "removed concrete method breaks concrete callers",
			old: base + `func (a ANEInMemoryModelDescriptor) PerFileHashes() foundation.INSDictionary { return nil }
`,
			new:  base,
			want: []string{"ANEInMemoryModelDescriptor.PerFileHashes: concrete method removed"},
		},
		{
			name: "added concrete-only method is non-breaking",
			old:  base,
			new: base + `func (a ANEInMemoryModelDescriptor) PerFileHashes() foundation.INSDictionary { return nil }
`,
			want: nil,
		},
		{
			name: "added embedded interface breaks external implementers",
			old:  base,
			new: `package appleneuralengine

type ANEInMemoryModelDescriptor struct{ objectivec.Object }

type IANEInMemoryModelDescriptor interface {
	objectivec.IObject
	foundation.INSCoding
	HexStringIdentifier() objectivec.IObject
	NetworkTextHash() string
}

func (a ANEInMemoryModelDescriptor) HexStringIdentifier() objectivec.IObject { return nil }
func (a ANEInMemoryModelDescriptor) NetworkTextHash() string { return "" }
`,
			want: []string{"IANEInMemoryModelDescriptor: embedded interface foundation.INSCoding added"},
		},
		{
			name: "removed embedded interface breaks callers",
			old:  base,
			new: `package appleneuralengine

type ANEInMemoryModelDescriptor struct{ objectivec.Object }

type IANEInMemoryModelDescriptor interface {
	HexStringIdentifier() objectivec.IObject
	NetworkTextHash() string
}

func (a ANEInMemoryModelDescriptor) HexStringIdentifier() objectivec.IObject { return nil }
func (a ANEInMemoryModelDescriptor) NetworkTextHash() string { return "" }
`,
			want: []string{"IANEInMemoryModelDescriptor: embedded interface objectivec.IObject removed"},
		},
		{
			name: "interface method signature change is caught",
			old:  base,
			new: `package appleneuralengine

type ANEInMemoryModelDescriptor struct{ objectivec.Object }

type IANEInMemoryModelDescriptor interface {
	objectivec.IObject
	HexStringIdentifier() string
	NetworkTextHash() string
}

func (a ANEInMemoryModelDescriptor) HexStringIdentifier() string { return "" }
func (a ANEInMemoryModelDescriptor) NetworkTextHash() string { return "" }
`,
			want: []string{"IANEInMemoryModelDescriptor.HexStringIdentifier: interface method signature changed: () objectivec.IObject -> () string"},
		},
		{
			name: "parameter rename and grouped parameter spelling are non-breaking",
			old: `package p

type Foo struct{}
type IFoo interface {
	Do(a, b int) (ok bool, err error)
}
func (f Foo) Do(a, b int) (bool, error) { return true, nil }
`,
			new: `package p

type Foo struct{}
type IFoo interface {
	Do(x int, y int) (bool, error)
}
func (f Foo) Do(x int, y int) (bool, error) { return true, nil }
`,
			want: nil,
		},
		{
			name: "removed exported interface is caught",
			old:  base,
			new: `package appleneuralengine

type ANEInMemoryModelDescriptor struct{ objectivec.Object }

func (a ANEInMemoryModelDescriptor) HexStringIdentifier() objectivec.IObject { return nil }
func (a ANEInMemoryModelDescriptor) NetworkTextHash() string { return "" }
`,
			want: []string{"IANEInMemoryModelDescriptor: exported interface removed"},
		},
		{
			name: "unexported interface changes are ignored",
			old:  "package p\n\ntype iHelper interface { A() }\n",
			new:  "package p\n\ntype iHelper interface { A(); B() }\n",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldFile, err := parseGo("old.go", []byte(tt.old))
			if err != nil {
				t.Fatal(err)
			}
			newFile, err := parseGo("new.go", []byte(tt.new))
			if err != nil {
				t.Fatal(err)
			}
			got := interfaceCompatFindings("f.gen.go", oldFile, newFile)
			if len(got) != len(tt.want) {
				t.Fatalf("interfaceCompatFindings() = %v, want %v", got, tt.want)
			}
			for i, w := range tt.want {
				if !strings.Contains(got[i], w) {
					t.Fatalf("interfaceCompatFindings()[%d] = %q, want it to contain %q", i, got[i], w)
				}
			}
		})
	}
}

func TestInterfaceCompatMovedConcreteMethod(t *testing.T) {
	oldSrc := `package appleneuralengine

type ANEModel struct{}
type IANEModel interface {
	Legacy()
}
func (m ANEModel) Legacy() {}
func (m ANEModel) ConcreteOnly() {}
`
	newSrc := `package appleneuralengine

type ANEModel struct{}
type IANEModel interface {
	Legacy()
}
func (m ANEModel) Legacy() {}
`
	oldFile, err := parseGo("ane_model.gen.go", []byte(oldSrc))
	if err != nil {
		t.Fatal(err)
	}
	newFile, err := parseGo("ane_model.gen.go", []byte(newSrc))
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "legacy_compat.go"), []byte("package appleneuralengine\n\nfunc (m ANEModel) ConcreteOnly() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A method moved to a sibling non-test .go file in the same package is still available.
	got := interfaceCompatFindingsWithPkg("ane_model.gen.go", oldFile, newFile, func() map[string]map[string]bool {
		return packageConcreteMethods(dir)
	})
	if len(got) != 0 {
		t.Fatalf("interfaceCompatFindingsWithPkg() with sibling compat file = %v, want none", got)
	}

	// Without the sibling file, the removal is caught.
	emptyDir := t.TempDir()
	got = interfaceCompatFindingsWithPkg("ane_model.gen.go", oldFile, newFile, func() map[string]map[string]bool {
		return packageConcreteMethods(emptyDir)
	})
	if len(got) != 1 || !strings.Contains(got[0], "ANEModel.ConcreteOnly: concrete method removed") {
		t.Fatalf("interfaceCompatFindingsWithPkg() without sibling file = %v, want ConcreteOnly removal", got)
	}
}
