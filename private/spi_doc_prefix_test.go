package private

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// spiDocPrefix is the doc contract of design/private-companions.md: the
// first line of every exported companion declaration.
const spiDocPrefix = "// SPI: undocumented; may change or disappear between OS releases."

// companions are the packages generated with applegen --private-companion.
var companions = []string{"avfaudio", "coreml", "network", "quartzcore", "security", "virtualization"}

func TestCompanionSPIDocPrefix(t *testing.T) {
	for _, pkg := range companions {
		t.Run(pkg, func(t *testing.T) {
			files, err := filepath.Glob(filepath.Join(pkg, "*.gen.go"))
			if err != nil {
				t.Fatal(err)
			}
			if len(files) == 0 {
				t.Fatalf("no generated files in %s", pkg)
			}
			checked := 0
			for _, name := range files {
				checked += checkSPIDocPrefix(t, name)
			}
			if checked == 0 {
				t.Fatalf("%s: no exported declarations checked", pkg)
			}
		})
	}
}

// checkSPIDocPrefix reports exported declarations in the file whose doc
// comment does not begin with spiDocPrefix, and returns how many it checked.
// Aliases of public declarations are documented API and are exempt.
func checkSPIDocPrefix(t *testing.T, name string) int {
	t.Helper()
	src, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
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
			what = exportedNonAlias(d)
			if d.Tok == token.IMPORT || what == "" {
				continue
			}
			doc = d.Doc
		}
		checked++
		if doc == nil || doc.List[0].Text != spiDocPrefix {
			t.Errorf("%s: %s: doc comment does not begin with %q", fset.Position(decl.Pos()), what, spiDocPrefix)
		}
	}
	return checked
}

// exportedNonAlias returns the first exported name d declares that is not a
// type alias, or "".
func exportedNonAlias(d *ast.GenDecl) string {
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			if s.Name.IsExported() && s.Assign == 0 {
				return s.Name.Name
			}
		case *ast.ValueSpec:
			for _, n := range s.Names {
				if n.IsExported() {
					return n.Name
				}
			}
		}
	}
	return ""
}

func TestCompanionSPISkippedIsSorted(t *testing.T) {
	for _, pkg := range companions {
		data, err := os.ReadFile(filepath.Join(pkg, "spi_skipped.txt"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		var prev string
		for line := range strings.Lines(string(data)) {
			if strings.HasPrefix(line, "#") {
				continue
			}
			if line < prev {
				t.Errorf("%s/spi_skipped.txt: %q sorts before %q", pkg, line, prev)
			}
			prev = line
		}
	}
}
