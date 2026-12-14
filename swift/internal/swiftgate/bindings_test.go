package swiftgate

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

type requirement struct {
	DeclarationID   string
	Symbol          string
	IntroducedMacOS string
	GoName          string // Operation name. Empty for a type metadata symbol.
}

type version struct {
	major, minor, patch int
}

func parseVersion(s string) (version, error) {
	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return version{}, fmt.Errorf("invalid macOS version %q", s)
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil || major < 1 {
		return version{}, fmt.Errorf("invalid macOS version %q", s)
	}
	minor := 0
	if len(parts) >= 2 {
		minor, err = strconv.Atoi(parts[1])
		if err != nil || minor < 0 {
			return version{}, fmt.Errorf("invalid macOS version %q", s)
		}
	}
	patch := 0
	if len(parts) == 3 {
		patch, err = strconv.Atoi(parts[2])
		if err != nil || patch < 0 {
			return version{}, fmt.Errorf("invalid macOS version %q", s)
		}
	}
	return version{major, minor, patch}, nil
}

func (v version) compare(w version) int {
	if c := cmp.Compare(v.major, w.major); c != 0 {
		return c
	}
	if c := cmp.Compare(v.minor, w.minor); c != 0 {
		return c
	}
	return cmp.Compare(v.patch, w.patch)
}

func (v version) String() string {
	if v.patch != 0 {
		return fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.patch)
	}
	return fmt.Sprintf("%d.%d", v.major, v.minor)
}

type symbolUse struct {
	name     string
	receiver string
	pos      token.Pos
	guard    version
}

func checkBindings(dir string, pin packageBaseline, rows map[string]ledgerRow) []error {
	files, err := filepath.Glob(filepath.Join(dir, "*.gen.go"))
	if err != nil {
		return []error{err}
	}
	if len(files) == 0 {
		return []error{fmt.Errorf("no generated Go in %s", dir)}
	}
	fset := token.NewFileSet()
	var syntax []*ast.File
	for _, path := range files {
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return []error{err}
		}
		syntax = append(syntax, file)
	}
	min, err := parseVersion(pin.MinimumMacOS)
	if err != nil {
		return []error{err}
	}
	return checkSyntax(fset, syntax, min, pin.Availability, rows)
}

func checkSyntax(fset *token.FileSet, files []*ast.File, min version, inventory []requirement, rows map[string]ledgerRow) []error {
	var errs []error
	report := func(pos token.Pos, format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", fset.Position(pos), fmt.Sprintf(format, args...)))
	}

	plans := make(map[string]string)
	minimumCount := 0
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !selected(call.Fun, "swiftgo", "WithMinimumMacOS") {
				return true
			}
			minimumCount++
			got, err := parseVersion(firstString(call))
			if err != nil || got != min {
				report(call.Pos(), "package minimum %q differs from baseline %s", firstString(call), min)
			}
			return true
		})
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				val := spec.(*ast.ValueSpec)
				for i, init := range val.Values {
					if symbol := planSymbol(init); symbol != "" {
						plans[val.Names[i].Name] = symbol
					}
				}
			}
		}
	}
	if minimumCount != 1 {
		errs = append(errs, fmt.Errorf("found %d package minimum options, want one", minimumCount))
	}

	uses := make(map[string][]symbolUse)
	metadata := make(map[string]symbolUse)
	metaByType := make(map[string]string)
	aliases := make(map[string]string)
	enums := make(map[string]bool)
	type method struct{ receiver, name string }
	forwarded := make(map[method]bool)
	add := func(symbol string, use symbolUse, accessorKey string) {
		uses[symbol] = append(uses[symbol], use)
		if accessorKey == "" || use.name != "SwiftType" || use.receiver == "" {
			return
		}
		key := symbol + accessorKey
		if old, ok := metadata[key]; ok && old.receiver != use.receiver {
			report(use.pos, "metadata accessor %q bound by %s and %s (%s)", symbol, old.receiver, use.receiver, fset.Position(old.pos))
		} else {
			metadata[key] = use
		}
		if old := metaByType[use.receiver]; old != "" && old != symbol {
			report(use.pos, "%s binds multiple metadata accessors %q and %q", use.receiver, old, symbol)
		}
		metaByType[use.receiver] = symbol
	}
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			use := symbolUse{name: fn.Name.Name, receiver: receiverName(fn)}
			var recv string
			if use.receiver != "" && len(fn.Recv.List[0].Names) == 1 {
				recv = fn.Recv.List[0].Names[0].Name
			}
			if enum, ok := strings.CutPrefix(use.name, "enumTag"); ok && use.receiver == "Library" && len(fn.Body.List) > 0 {
				enums[enum] = true
			}
			accessorKey := ""
			if use.name == "SwiftType" && use.receiver != "" {
				accessorKey = metadataSignature(fn)
				if target := metadataAlias(fn, recv); target != "" {
					aliases[use.receiver] = target
				}
			}
			recordPlan := func(expr ast.Expr) {
				if sel, ok := expr.(*ast.SelectorExpr); ok && sel.Sel.Name == "Symbol" {
					expr = sel.X
				}
				symbol := planSymbol(expr)
				if id, ok := expr.(*ast.Ident); ok {
					symbol = plans[id.Name]
				}
				if symbol != "" {
					use.pos = expr.Pos()
					add(symbol, use, "")
				}
			}
			for _, stmt := range fn.Body.List {
				ast.Inspect(stmt, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.CallExpr:
						selector, ok := n.Fun.(*ast.SelectorExpr)
						if !ok {
							break
						}
						// A nonthrowing wrapper records the error returned by
						// its private swiftgenCall helper on the same receiver.
						if recv != "" && selected(selector, recv, "swiftgenCall"+use.name) {
							forwarded[method{use.receiver, use.name}] = true
						}
						recordPlan(selector.X)
						for _, arg := range n.Args {
							recordPlan(arg)
							symbol := stringLiteral(arg)
							if isMetadata(symbol) {
								use.pos = arg.Pos()
								key := ""
								switch selector.Sel.Name {
								case "TypeByAccessor":
									key = "\x00nominal"
								case "Resolve":
									key = accessorKey
								}
								add(symbol, use, key)
							} else if strings.HasPrefix(symbol, "$s") &&
								(selector.Sel.Name == "Resolve" || selector.Sel.Name == "asyncFunc") {
								use.pos = arg.Pos()
								add(symbol, use, "")
							}
						}
					case *ast.IfStmt:
						if guard, ok := negativeGuard(n); ok && guard.compare(min) <= 0 {
							report(n.Pos(), "redundant macOS %s guard at package minimum %s", guard, min)
						}
					}
					return true
				})
				if next, ok := negativeGuard(stmt); ok && next.compare(use.guard) > 0 {
					use.guard = next
				}
			}
		}
	}

	errs = append(errs, checkInlineWrappers(files, min, rows)...)

	for name, target := range aliases {
		if aliases[target] != "" || metaByType[target] == "" {
			errs = append(errs, fmt.Errorf("%s.SwiftType forwards to missing accessor %s.SwiftType", name, target))
			continue
		}
		metaByType[name] = metaByType[target]
	}
	type binding struct {
		symbol, name string
	}
	required := make(map[binding]version)
	native := make(map[string]bool)
	note := func(symbol, name string, v version) {
		key := binding{symbol, name}
		if v.compare(required[key]) > 0 {
			required[key] = v
		}
	}
	for _, row := range rows {
		if row.GoType == "" && row.MetadataSymbol == "" && len(row.Operations) == 0 {
			continue
		}
		// Every binding must exist. Only introductions above the package
		// minimum require a runtime guard.
		v := min
		if row.IntroducedMacOS != "" {
			var err error
			v, err = parseVersion(row.IntroducedMacOS)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s.%s: %w", row.Module, row.Name, err))
				continue
			}
		}
		symbol := metaByType[row.GoType+"Type"]
		if row.Kind == "enum" && enums[row.GoType] {
			// Value enums resolve metadata at the call site, if needed.
			symbol = row.MetadataSymbol
			if symbol != "" && symbol == tagOnlyEnums[row.Module+"."+row.GoType] && len(uses[symbol]) == 0 {
				symbol = ""
			}
		} else if row.MetadataSymbol != "" && symbol != row.MetadataSymbol {
			errs = append(errs, fmt.Errorf("%sType.SwiftType binds %q, want %q", row.GoType, symbol, row.MetadataSymbol))
		}
		if symbol != "" {
			note(symbol, "", v)
		}
		for _, op := range row.Operations {
			for _, symbol := range op.bindingSymbols() {
				native[symbol] = true
				note(symbol, op.Name, v)
			}
		}
	}
	for name, symbol := range plans {
		if !native[symbol] {
			errs = append(errs, fmt.Errorf("plan %s binds %s outside the ledger", name, symbol))
		}
	}
	seen := make(map[binding]bool)
	for _, req := range inventory {
		v, err := parseVersion(req.IntroducedMacOS)
		row, ok := rows[req.DeclarationID]
		key := binding{req.DeclarationID, req.Symbol + "\x00" + req.GoName}
		if err != nil || !ok || seen[key] || req.Symbol == "" || (row.IntroducedMacOS != "" && !sameVersion(row.IntroducedMacOS, v)) {
			errs = append(errs, fmt.Errorf("invalid or duplicate availability evidence %+v", req))
			continue
		}
		seen[key] = true
		if req.GoName == "" && row.GoType != "" && isMetadata(req.Symbol) && metaByType[row.GoType+"Type"] == req.Symbol {
			note(req.Symbol, "", v)
			continue
		}
		found := false
		for _, op := range row.Operations {
			if op.Name == req.GoName {
				for _, symbol := range op.bindingSymbols() {
					if symbol == req.Symbol {
						note(req.Symbol, req.GoName, v)
						found = true
					}
				}
			}
		}
		if !found {
			errs = append(errs, fmt.Errorf("availability evidence does not match declaration %s binding %s/%s", req.DeclarationID, req.Symbol, req.GoName))
		}
	}
	for key, want := range required {
		found := false
		for _, use := range uses[key.symbol] {
			if key.name != "" && key.name != use.name &&
				!(use.name == "swiftgenCall"+key.name && forwarded[method{use.receiver, key.name}]) {
				continue
			}
			found = true
			if want.compare(min) > 0 && use.guard.compare(want) < 0 {
				report(use.pos, "%s.%s binds %s without a preceding macOS %s guard", use.receiver, use.name, key.symbol, want)
			}
		}
		if !found {
			errs = append(errs, fmt.Errorf("cannot locate macOS %s binding %s/%s", want, key.symbol, key.name))
		}
	}
	return errs
}

// SwiftGen records nominal metadata even when an enum is represented solely by
// case tags. Pin those descriptors individually. They are never call symbols.
var tagOnlyEnums = map[string]string{
	"Foundation.JSONDecoderDataDecodingStrategy": "$s10Foundation11JSONDecoderC20DataDecodingStrategyOMa",
	"Foundation.JSONDecoderKeyDecodingStrategy":  "$s10Foundation11JSONDecoderC19KeyDecodingStrategyOMa",
	"Foundation.JSONEncoderDataEncodingStrategy": "$s10Foundation11JSONEncoderC20DataEncodingStrategyOMa",
	"Foundation.JSONEncoderKeyEncodingStrategy":  "$s10Foundation11JSONEncoderC19KeyEncodingStrategyOMa",
	"Foundation.SortOrder":                       "$s10Foundation9SortOrderOMa",
	"WeatherKit.MoonPhase":                       "$s10WeatherKit9MoonPhaseOMa",
	"WeatherKit.UVIndexExposureCategory":         "$s10WeatherKit7UVIndexV16ExposureCategoryOMa",
	"WeatherKit.WindCompassDirection":            "$s10WeatherKit4WindV16CompassDirectionOMa",
}

// metadataAlias recognizes return t.lib.Other().SwiftType().
func metadataAlias(fn *ast.FuncDecl, recv string) string {
	if len(fn.Body.List) == 0 {
		return ""
	}
	ret, ok := fn.Body.List[len(fn.Body.List)-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return ""
	}
	call, ok := ret.Results[0].(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return ""
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "SwiftType" {
		return ""
	}
	target, ok := sel.X.(*ast.CallExpr)
	if !ok || len(target.Args) != 0 {
		return ""
	}
	name, ok := target.Fun.(*ast.SelectorExpr)
	if !ok || !selected(name.X, recv, "lib") {
		return ""
	}
	return name.Sel.Name + "Type"
}

// metadataSignature resolves the distinction between Swift nominal metadata
// and a generic metadata accessor instantiated with concrete arguments.
func metadataSignature(fn *ast.FuncDecl) string {
	var args []string
	var generic bool
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		switch selector.Sel.Name {
		case "InstantiateGeneric":
			generic = true
		case "TypeByMangledName", "ProtocolBySymbol":
			if arg := firstString(call); arg != "" {
				args = append(args, selector.Sel.Name+"="+arg)
			}
		}
		return true
	})
	if !generic {
		return "\x00nominal"
	}
	return "\x00generic\x00" + strings.Join(args, "\x00")
}

func (op operation) bindingSymbols() []string {
	if op.BindingSymbols == nil {
		return []string{op.Symbol}
	}
	return op.BindingSymbols
}

func sameVersion(s string, want version) bool {
	v, err := parseVersion(s)
	return err == nil && v == want
}

func selected(e ast.Expr, pkg, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg
}

func firstString(call *ast.CallExpr) string {
	if len(call.Args) == 0 {
		return ""
	}
	return stringLiteral(call.Args[0])
}

func stringLiteral(e ast.Expr) string {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return ""
	}
	value, _ := strconv.Unquote(lit.Value)
	return value
}

func isMetadata(symbol string) bool {
	return strings.HasPrefix(symbol, "$s") && strings.HasSuffix(symbol, "Ma")
}

func planSymbol(e ast.Expr) string {
	lit, ok := e.(*ast.CompositeLit)
	if !ok || (!selected(lit.Type, "swiftcall", "Plan") && !selected(lit.Type, "swiftasync", "Plan")) {
		return ""
	}
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Symbol" {
			return stringLiteral(kv.Value)
		}
	}
	return ""
}

func receiverName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) != 1 {
		return ""
	}
	typ := fn.Recv.List[0].Type
	if ptr, ok := typ.(*ast.StarExpr); ok {
		typ = ptr.X
	}
	switch applied := typ.(type) {
	case *ast.IndexExpr:
		typ = applied.X
	case *ast.IndexListExpr:
		typ = applied.X
	}
	if id, ok := typ.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// negativeGuard recognizes the generated early-return check. A condition in a
// nested block or after a call does not dominate the call.
func negativeGuard(stmt ast.Stmt) (version, bool) {
	cond, ok := stmt.(*ast.IfStmt)
	if !ok || cond.Init != nil || cond.Else != nil || len(cond.Body.List) == 0 {
		return version{}, false
	}
	neg, ok := cond.Cond.(*ast.UnaryExpr)
	if !ok || neg.Op != token.NOT {
		return version{}, false
	}
	call, ok := neg.X.(*ast.CallExpr)
	if !ok || !selected(call.Fun, "swiftgo", "MacOSAtLeast") || len(call.Args) != 2 {
		return version{}, false
	}
	ret, ok := cond.Body.List[len(cond.Body.List)-1].(*ast.ReturnStmt)
	if !ok {
		return version{}, false
	}
	if len(ret.Results) == 0 {
		// Valid for generated void methods.
	} else {
		for _, result := range ret.Results {
			if selected(result, "swiftgo", "ErrUnavailable") {
				return versionFromArgs(call.Args)
			}
		}
		// Non-throwing accessors return a zero value and record the error.
		found := false
		for _, stmt := range cond.Body.List {
			if expr, ok := stmt.(*ast.ExprStmt); ok {
				if report, ok := expr.X.(*ast.CallExpr); ok {
					if sel, ok := report.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "recordError" &&
						len(report.Args) == 1 && selected(report.Args[0], "swiftgo", "ErrUnavailable") {
						found = true
					}
				}
			}
		}
		if !found {
			return version{}, false
		}
	}
	return versionFromArgs(call.Args)
}

func versionFromArgs(args []ast.Expr) (version, bool) {
	var parts []string
	for _, arg := range args {
		lit, ok := arg.(*ast.BasicLit)
		if !ok || lit.Kind != token.INT {
			return version{}, false
		}
		parts = append(parts, lit.Value)
	}
	v, err := parseVersion(strings.Join(parts, "."))
	return v, err == nil
}
