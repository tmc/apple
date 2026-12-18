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

// Exported structs in github.com/tmc/apple are part of the public Go API and,
// for C/Objective-C bridge records, carry native ABI layout contracts:
//
//   - Changing an exported field's type or pointer depth (for example *float64
//     to **float64) breaks callers reading or writing the field and changes
//     how native memory is interpreted.
//   - Removing an exported struct or exported field breaks callers referencing
//     that type or field.
//   - Reordering fields changes both C struct ABI layout and positional
//     composite literals.
//   - Adding a field to an exported struct whose fields were all exported (and
//     non-empty) breaks external callers using unkeyed/positional struct
//     literals (for example Config{fn}).
//
// structBaselineRev tracks the same pinned baseline as interfaceBaselineRev.
// Set APPLE_GATE_BASE to compare against another revision (for example v0.7.5)
// for a one-off audit.
const structBaselineRev = interfaceBaselineRev

// knownStructFindings lists accepted struct field compatibility findings
// against structBaselineRev, keyed by the exact finding string.
// Any entry that no longer reproduces fails the test so stale entries are
// removed promptly.
var knownStructFindings = map[string]string{}

func TestStructFieldCompatibilityAgainstBaseline(t *testing.T) {
	if testing.Short() {
		t.Skip("compares every generated file at two revisions; run without -short")
	}
	root := repoRoot(t)
	base := os.Getenv("APPLE_GATE_BASE")
	if base == "" {
		base = structBaselineRev
	}
	if _, err := git(root, "rev-parse", "--verify", base+"^{commit}"); err != nil {
		t.Fatalf("baseline %q does not resolve: %v", base, err)
	}
	if os.Getenv("APPLE_GATE_BASE") == "" {
		if _, err := git(root, "merge-base", "--is-ancestor", base, "HEAD"); err != nil {
			left, _ := git(root, "rev-list", "--count", base+"..HEAD")
			right, _ := git(root, "rev-list", "--count", "HEAD.."+base)
			t.Fatalf("structBaselineRev %s is not an ancestor of HEAD: %s commit(s) on HEAD are not in it "+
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
		findings = append(findings, structCompatFindings(name, oldFile, newFile)...)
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
		if _, known := knownStructFindings[f]; known {
			seen[f] = true
			continue
		}
		unexpected = append(unexpected, f)
	}
	t.Logf("%d struct field compatibility finding(s): %d listed in knownStructFindings, %d new",
		len(findings), len(seen), len(unexpected))

	if len(unexpected) > 0 {
		t.Errorf("%d of %d struct field compatibility finding(s) against %s are not in knownStructFindings:\n%s",
			len(unexpected), len(findings), base, strings.Join(unexpected, "\n"))
	}

	var stale []string
	for f := range knownStructFindings {
		if !seen[f] {
			stale = append(stale, f)
		}
	}
	if len(stale) > 0 {
		sort.Strings(stale)
		t.Errorf("%d of %d entry(s) in knownStructFindings no longer reproduce; delete them:\n%s",
			len(stale), len(knownStructFindings), strings.Join(stale, "\n"))
	}
}

func TestNoUncommittedStructFieldBreakage(t *testing.T) {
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
		t.Logf("compared 0 modified file(s) against HEAD; 0 struct field compatibility finding(s)")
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
		findings = append(findings, structCompatFindings(name, oldFile, newFile)...)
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
	t.Logf("compared %d modified file(s) against HEAD; %d struct field compatibility finding(s)", compared, len(findings))
	if len(findings) > 0 {
		t.Errorf("%d struct field compatibility finding(s) in the working tree that HEAD does not carry:\n%s",
			len(findings), strings.Join(findings, "\n"))
	}
}

type structFieldDecl struct {
	name     string
	typ      string
	exported bool
	embedded bool
}

type structDecl struct {
	fields      []structFieldDecl
	byName      map[string]structFieldDecl
	allExported bool
	hasAnyField bool
}

// structCompatFindings reports breaking changes to exported struct definitions
// between oldFile and newFile:
//   - exported struct removals
//   - exported field removals
//   - exported field type and pointer-depth changes
//   - relative reordering of surviving exported fields
//   - field additions that can break unkeyed/positional struct literals
func structCompatFindings(name string, oldFile, newFile *ast.File) []string {
	oldStructs := exportedStructDecls(oldFile)
	newStructs := exportedStructDecls(newFile)

	var out []string
	for structName, oldS := range oldStructs {
		newS, ok := newStructs[structName]
		if !ok {
			out = append(out, fmt.Sprintf("%s: %s: exported struct removed", name, structName))
			continue
		}

		// 1. Check removals and type / pointer-depth changes on exported fields.
		var oldSurviving []string
		for _, oldF := range oldS.fields {
			if !oldF.exported {
				continue
			}
			newF, exists := newS.byName[oldF.name]
			if !exists {
				out = append(out, fmt.Sprintf("%s: %s.%s: exported struct field removed (was %s)", name, structName, oldF.name, oldF.typ))
				continue
			}
			oldSurviving = append(oldSurviving, oldF.name)
			if oldF.typ != newF.typ {
				oldDepth, oldBase := pointerDepth(oldF.typ)
				newDepth, newBase := pointerDepth(newF.typ)
				if oldBase == newBase && oldDepth != newDepth {
					out = append(out, fmt.Sprintf("%s: %s.%s: exported struct field pointer depth changed: %s -> %s (depth %d -> %d)",
						name, structName, oldF.name, oldF.typ, newF.typ, oldDepth, newDepth))
				} else {
					out = append(out, fmt.Sprintf("%s: %s.%s: exported struct field type changed: %s -> %s",
						name, structName, oldF.name, oldF.typ, newF.typ))
				}
			}
		}

		// 2. Check whether surviving exported fields changed relative order.
		var newSurviving []string
		for _, newF := range newS.fields {
			if !newF.exported {
				continue
			}
			if _, exists := oldS.byName[newF.name]; exists {
				newSurviving = append(newSurviving, newF.name)
			}
		}
		if len(oldSurviving) == len(newSurviving) {
			for i := range oldSurviving {
				if oldSurviving[i] != newSurviving[i] {
					out = append(out, fmt.Sprintf("%s: %s: exported struct field order changed: [%s] -> [%s]",
						name, structName, strings.Join(oldSurviving, ", "), strings.Join(newSurviving, ", ")))
					break
				}
			}
		}

		// 3. Check field additions.
		// In Go, an external package may construct a non-empty struct with an
		// unkeyed/positional literal iff every field in the struct is exported.
		// Adding any field (exported or unexported) to such a struct breaks
		// existing positional literals.
		if oldS.hasAnyField && oldS.allExported {
			for _, newF := range newS.fields {
				if _, existed := oldS.byName[newF.name]; existed {
					continue
				}
				if newF.exported {
					out = append(out, fmt.Sprintf("%s: %s.%s: exported struct field added (%s; breaks unkeyed/positional struct literals)",
						name, structName, newF.name, newF.typ))
				} else {
					out = append(out, fmt.Sprintf("%s: %s.%s: unexported struct field added (%s; breaks unkeyed/positional struct literals)",
						name, structName, newF.name, newF.typ))
				}
			}
		}
	}

	sort.Strings(out)
	return out
}

func exportedStructDecls(file *ast.File) map[string]structDecl {
	out := map[string]structDecl{}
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
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			sd := structDecl{
				byName:      map[string]structFieldDecl{},
				allExported: true,
			}
			if st.Fields != nil {
				for _, field := range st.Fields.List {
					typ := canonicalTypeExpr(field.Type)
					if len(field.Names) == 0 {
						fname := embeddedFieldName(field.Type)
						exp := ast.IsExported(fname)
						if !exp {
							sd.allExported = false
						}
						fd := structFieldDecl{
							name:     fname,
							typ:      typ,
							exported: exp,
							embedded: true,
						}
						sd.fields = append(sd.fields, fd)
						sd.byName[fname] = fd
						sd.hasAnyField = true
						continue
					}
					for _, id := range field.Names {
						exp := id.IsExported()
						if !exp {
							sd.allExported = false
						}
						fd := structFieldDecl{
							name:     id.Name,
							typ:      typ,
							exported: exp,
						}
						sd.fields = append(sd.fields, fd)
						sd.byName[id.Name] = fd
						sd.hasAnyField = true
					}
				}
			}
			out[ts.Name.Name] = sd
		}
	}
	return out
}

func embeddedFieldName(expr ast.Expr) string {
	for {
		star, ok := expr.(*ast.StarExpr)
		if !ok {
			break
		}
		expr = star.X
	}
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	default:
		return render(expr)
	}
}

// canonicalTypeExpr renders a Go type expression while normalizing function
// parameter and result names (so renaming a callback parameter does not look
// like a type change).
func canonicalTypeExpr(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.FuncType:
		return "func" + canonicalFuncSig(e)
	case *ast.StarExpr:
		return "*" + canonicalTypeExpr(e.X)
	case *ast.ArrayType:
		if e.Len == nil {
			return "[]" + canonicalTypeExpr(e.Elt)
		}
		return "[" + render(e.Len) + "]" + canonicalTypeExpr(e.Elt)
	default:
		return render(expr)
	}
}

func pointerDepth(typ string) (depth int, base string) {
	for strings.HasPrefix(typ, "*") {
		depth++
		typ = typ[1:]
	}
	return depth, typ
}

func TestStructCompatFindings(t *testing.T) {
	tests := []struct {
		name string
		old  string
		new  string
		want []string
	}{
		{
			name: "pointer depth change on exported field",
			old: `package coreml

type SvmModel struct {
	Field4 *SvmNodeRef
	Field5 *float64
	Field6 *float64
}
`,
			new: `package coreml

type SvmModel struct {
	Field4 *SvmNodeRef
	Field5 **float64
	Field6 *float64
}
`,
			want: []string{
				"SvmModel.Field5: exported struct field pointer depth changed: *float64 -> **float64 (depth 1 -> 2)",
			},
		},
		{
			name: "pointer depth decrease on exported field",
			old: `package p

type Rec struct {
	Data **byte
}
`,
			new: `package p

type Rec struct {
	Data *byte
}
`,
			want: []string{
				"Rec.Data: exported struct field pointer depth changed: **byte -> *byte (depth 2 -> 1)",
			},
		},
		{
			name: "exported field type change",
			old: `package p

type Rec struct {
	Count int32
}
`,
			new: `package p

type Rec struct {
	Count uint64
}
`,
			want: []string{
				"Rec.Count: exported struct field type changed: int32 -> uint64",
			},
		},
		{
			name: "exported field removal",
			old: `package p

type Rec struct {
	A int32
	B float64
}
`,
			new: `package p

type Rec struct {
	A int32
}
`,
			want: []string{
				"Rec.B: exported struct field removed (was float64)",
			},
		},
		{
			name: "exported struct removal",
			old: `package p

type Rec struct {
	A int32
}
`,
			new: `package p
`,
			want: []string{
				"Rec: exported struct removed",
			},
		},
		{
			name: "exported field additions break positional struct literals",
			old: `package coreml

type MLTaskStateTransitionDelegateConfig struct {
	OnCancellation func()
}
`,
			new: `package coreml

type MLTaskStateTransitionDelegateConfig struct {
	OnCancellation              func()
	OnCompletionWithTaskContext func(context objectivec.IObject)
	OnFailureWithTaskContext    func(context objectivec.IObject)
}
`,
			want: []string{
				"MLTaskStateTransitionDelegateConfig.OnCompletionWithTaskContext: exported struct field added (func(objectivec.IObject); breaks unkeyed/positional struct literals)",
				"MLTaskStateTransitionDelegateConfig.OnFailureWithTaskContext: exported struct field added (func(objectivec.IObject); breaks unkeyed/positional struct literals)",
			},
		},
		{
			name: "unexported field added to all-exported struct breaks positional literals",
			old: `package p

type Point struct {
	X float64
	Y float64
}
`,
			new: `package p

type Point struct {
	X   float64
	Y   float64
	pad uint32
}
`,
			want: []string{
				"Point.pad: unexported struct field added (uint32; breaks unkeyed/positional struct literals)",
			},
		},
		{
			name: "field added to struct with existing unexported field does not break external positional literals",
			old: `package p

type Config struct {
	_    struct{}
	Name string
}
`,
			new: `package p

type Config struct {
	_     struct{}
	Name  string
	Extra bool
}
`,
			want: nil,
		},
		{
			name: "field added to previously empty struct does not break empty literal",
			old: `package p

type Empty struct{}
`,
			new: `package p

type Empty struct {
	Field1 int32
}
`,
			want: nil,
		},
		{
			name: "reordered exported fields are caught",
			old: `package p

type Pair struct {
	First  int32
	Second int32
}
`,
			new: `package p

type Pair struct {
	Second int32
	First  int32
}
`,
			want: []string{
				"Pair: exported struct field order changed: [First, Second] -> [Second, First]",
			},
		},
		{
			name: "func field parameter rename is non-breaking",
			old: `package p

type DelegateConfig struct {
	OnEvent func(ctx objectivec.IObject)
}
`,
			new: `package p

type DelegateConfig struct {
	OnEvent func(context objectivec.IObject)
}
`,
			want: nil,
		},
		{
			name: "grouped field spelling change is non-breaking",
			old: `package p

type Point struct {
	X, Y float64
}
`,
			new: `package p

type Point struct {
	X float64
	Y float64
}
`,
			want: nil,
		},
		{
			name: "unexported struct changes are ignored",
			old: `package p

type helper struct {
	A int
}
`,
			new: `package p

type helper struct {
	B string
}
`,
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
			got := structCompatFindings("f.gen.go", oldFile, newFile)
			if len(got) != len(tt.want) {
				t.Fatalf("structCompatFindings() = %v, want %v", got, tt.want)
			}
			for i, w := range tt.want {
				if !strings.Contains(got[i], w) {
					t.Fatalf("structCompatFindings()[%d] = %q, want it to contain %q", i, got[i], w)
				}
			}
		})
	}
}
