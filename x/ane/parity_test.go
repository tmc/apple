package ane

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestDarwinNonDarwinAPIParity verifies that every exported type, function,
// method, const, and var declared in darwin-only files has a matching
// declaration in !darwin stub files for cross-platform compilation parity.
func TestDarwinNonDarwinAPIParity(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	darwinSyms := make(map[string]string)
	otherSyms := make(map[string]string)

	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(".", name))
		if err != nil {
			t.Fatalf("ReadFile(%s): %v", name, err)
		}
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			t.Fatalf("ParseFile(%s): %v", name, err)
		}

		tag := buildTagOf(string(src))
		switch {
		case strings.Contains(tag, "!darwin"):
			collectExported(f, otherSyms)
		case strings.Contains(tag, "darwin"):
			collectExported(f, darwinSyms)
		}
	}

	if len(darwinSyms) == 0 {
		t.Fatal("parsed zero darwin symbols")
	}

	var missing []string
	var arityMismatch []string
	for sym, dSig := range darwinSyms {
		oSig, ok := otherSyms[sym]
		if !ok {
			missing = append(missing, sym)
			continue
		}
		if dSig != oSig {
			arityMismatch = append(arityMismatch, sym+": darwin="+dSig+" !darwin="+oSig)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("exported darwin symbols missing from !darwin stubs (%d):\n  %s",
			len(missing), strings.Join(missing, "\n  "))
	}
	sort.Strings(arityMismatch)
	if len(arityMismatch) > 0 {
		t.Errorf("exported symbol arity mismatch between darwin and !darwin (%d):\n  %s",
			len(arityMismatch), strings.Join(arityMismatch, "\n  "))
	}

	var extra []string
	for sym := range otherSyms {
		if _, ok := darwinSyms[sym]; !ok {
			extra = append(extra, sym)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		t.Errorf("exported !darwin stub symbols missing from darwin (%d):\n  %s",
			len(extra), strings.Join(extra, "\n  "))
	}
}

func buildTagOf(src string) string {
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "//go:build ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "//go:build "))
		}
		if strings.HasPrefix(line, "package ") {
			break
		}
	}
	return ""
}

func collectExported(f *ast.File, out map[string]string) {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			sig := funcArity(d.Type)
			if d.Recv != nil && len(d.Recv.List) > 0 {
				recv := recvTypeName(d.Recv.List[0].Type)
				if !ast.IsExported(recv) {
					continue
				}
				out[recv+"."+d.Name.Name] = sig
			} else {
				out["func:"+d.Name.Name] = sig
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() {
						out["type:"+s.Name.Name] = "type"
					}
				case *ast.ValueSpec:
					for _, name := range s.Names {
						if name.IsExported() {
							out["val:"+name.Name] = "val"
						}
					}
				}
			}
		}
	}
}

func funcArity(ft *ast.FuncType) string {
	params := fieldListCount(ft.Params)
	results := fieldListCount(ft.Results)
	variadic := ""
	if ft.Params != nil && len(ft.Params.List) > 0 {
		if _, ok := ft.Params.List[len(ft.Params.List)-1].Type.(*ast.Ellipsis); ok {
			variadic = "..."
		}
	}
	return "func(" + itoa(params) + variadic + ")->" + itoa(results)
}

func fieldListCount(fl *ast.FieldList) int {
	if fl == nil {
		return 0
	}
	n := 0
	for _, f := range fl.List {
		if len(f.Names) == 0 {
			n++
		} else {
			n += len(f.Names)
		}
	}
	return n
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func recvTypeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return recvTypeName(e.X)
	case *ast.Ident:
		return e.Name
	default:
		return ""
	}
}
