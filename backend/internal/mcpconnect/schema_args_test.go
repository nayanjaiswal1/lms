package mcpconnect

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestEveryArgumentAToolReadsIsAdvertised checks, for every op, that each
// argument its Call and BeforeState read is in the schema it advertises. The
// action dispatcher rejects any key that is not, so a missing one would make
// the op unusable through its published tool. Reads are followed into the
// package's helper functions, and string constants are resolved.
func TestEveryArgumentAToolReadsIsAdvertised(t *testing.T) {
	pkg := parsePackage(t)
	checked := 0
	for _, file := range pkg.files {
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			name, fns := toolNameAndFuncs(lit)
			if name == "" || len(fns) == 0 {
				return true
			}
			op, found := findTool(name)
			if !found {
				return true
			}
			props, _ := advertisedSchema(op)["properties"].(map[string]any)
			for _, key := range pkg.argKeysRead(fns) {
				if _, ok := props[key]; !ok {
					t.Errorf("%s reads %q but its schema does not advertise it, so the action dispatcher rejects it", name, key)
				}
			}
			checked++
			return true
		})
	}
	if checked == 0 {
		t.Fatal("found no tools to check")
	}
}

// TestArgScannerFollowsHelpers guards the scanner itself: a key read only
// inside a helper, or through a constant, must still be found.
func TestArgScannerFollowsHelpers(t *testing.T) {
	pkg := parsePackage(t)
	for _, name := range []string{"recordKnowledge", "pageArgs"} {
		if len(pkg.funcs[name]) == 0 {
			t.Fatalf("helper %s not found; update this test", name)
		}
	}
	know := pkg.argKeysRead([]ast.Expr{ast.NewIdent("recordKnowledge")})
	if !slices.Contains(know, "idem_key") {
		t.Errorf("recordKnowledge: idem_key not found in %v", know)
	}
	paging := pkg.argKeysRead([]ast.Expr{ast.NewIdent("pageArgs")})
	if !slices.Contains(paging, argLimit) || !slices.Contains(paging, argOffset) {
		t.Errorf("pageArgs: limit and offset not found in %v", paging)
	}
}

type parsedPackage struct {
	files  []*ast.File
	funcs  map[string][]*ast.FuncDecl
	consts map[string]string
}

func parsePackage(t *testing.T) parsedPackage {
	t.Helper()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	pkg := parsedPackage{funcs: map[string][]*ast.FuncDecl{}, consts: map[string]string{}}
	fset := token.NewFileSet()
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, p, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg.files = append(pkg.files, file)
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				pkg.funcs[d.Name.Name] = append(pkg.funcs[d.Name.Name], d)
			case *ast.GenDecl:
				if d.Tok != token.CONST {
					continue
				}
				for _, spec := range d.Specs {
					vs := spec.(*ast.ValueSpec)
					for i, id := range vs.Names {
						if i >= len(vs.Values) {
							continue
						}
						if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
							if v, err := strconv.Unquote(lit.Value); err == nil {
								pkg.consts[id.Name] = v
							}
						}
					}
				}
			}
		}
	}
	return pkg
}

// toolNameAndFuncs returns an mcpTool literal's Name and the expressions given
// for its Call and BeforeState fields.
func toolNameAndFuncs(lit *ast.CompositeLit) (string, []ast.Expr) {
	var name string
	var fns []ast.Expr
	for _, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		switch key.Name {
		case "Name":
			if s, ok := kv.Value.(*ast.BasicLit); ok {
				name, _ = strconv.Unquote(s.Value)
			}
		case "Call", "BeforeState":
			fns = append(fns, kv.Value)
		}
	}
	return name, fns
}

// argKeysRead lists the literal argument keys read by the given function
// expressions: function literals, named functions, or calls that build one.
func (p parsedPackage) argKeysRead(fns []ast.Expr) []string {
	s := argScan{pkg: p, seen: map[string]bool{}}
	for _, fn := range fns {
		s.expr(fn)
	}
	slices.Sort(s.keys)
	return slices.Compact(s.keys)
}

type argScan struct {
	pkg  parsedPackage
	seen map[string]bool
	keys []string
}

func (s *argScan) expr(e ast.Expr) {
	switch x := e.(type) {
	case *ast.FuncLit:
		if name := mapParam(x.Type); name != "" {
			s.body(x.Body, name)
		}
	case *ast.Ident:
		s.named(x.Name)
	case *ast.SelectorExpr:
		s.named(x.Sel.Name)
	case *ast.CallExpr:
		// A call that builds the function, like beforeItems(updateItemIDs).
		s.expr(x.Fun)
		for _, a := range x.Args {
			s.expr(a)
		}
	}
}

func (s *argScan) named(name string) {
	if s.seen[name] {
		return
	}
	s.seen[name] = true
	for _, d := range s.pkg.funcs[name] {
		if d.Body == nil {
			continue
		}
		if param := mapParam(d.Type); param != "" {
			s.body(d.Body, param)
			continue
		}
		// A factory that returns a function literal reading the args.
		ast.Inspect(d.Body, func(n ast.Node) bool {
			if fl, ok := n.(*ast.FuncLit); ok {
				s.expr(fl)
				return false
			}
			return true
		})
	}
}

func (s *argScan) body(body *ast.BlockStmt, argsName string) {
	isArgs := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		return ok && id.Name == argsName
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			if name := mapParam(x.Type); name != "" && name != argsName {
				s.body(x.Body, name)
				return false
			}
		case *ast.IndexExpr:
			if isArgs(x.X) {
				s.key(x.Index)
			}
		case *ast.CallExpr:
			for i, a := range x.Args {
				if !isArgs(a) {
					continue
				}
				if i+1 < len(x.Args) {
					s.key(x.Args[i+1])
				}
				s.call(x.Fun, i)
			}
		}
		return true
	})
}

// call follows a helper that receives the args at position pos.
func (s *argScan) call(fun ast.Expr, pos int) {
	var name string
	switch f := fun.(type) {
	case *ast.Ident:
		name = f.Name
	case *ast.SelectorExpr:
		name = f.Sel.Name
	case *ast.IndexExpr: // generic instantiation, like argBatch[T]
		if id, ok := f.X.(*ast.Ident); ok {
			name = id.Name
		}
	}
	if name == "" {
		return
	}
	for _, d := range s.pkg.funcs[name] {
		params := paramNames(d.Type)
		if d.Body == nil || pos >= len(params) || params[pos] == "" {
			continue
		}
		k := name + "#" + params[pos]
		if s.seen[k] {
			continue
		}
		s.seen[k] = true
		s.body(d.Body, params[pos])
	}
}

func (s *argScan) key(e ast.Expr) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			if k, err := strconv.Unquote(x.Value); err == nil {
				s.keys = append(s.keys, k)
			}
		}
	case *ast.Ident:
		if v, ok := s.pkg.consts[x.Name]; ok {
			s.keys = append(s.keys, v)
		}
	}
}

// mapParam returns the name of a function's map[string]any parameter.
func mapParam(ft *ast.FuncType) string {
	for _, f := range ft.Params.List {
		m, ok := f.Type.(*ast.MapType)
		if !ok {
			continue
		}
		k, kOK := m.Key.(*ast.Ident)
		v, vOK := m.Value.(*ast.Ident)
		if kOK && vOK && k.Name == "string" && v.Name == "any" && len(f.Names) == 1 {
			return f.Names[0].Name
		}
	}
	return ""
}

func paramNames(ft *ast.FuncType) []string {
	var out []string
	for _, f := range ft.Params.List {
		if len(f.Names) == 0 {
			out = append(out, "")
			continue
		}
		for _, n := range f.Names {
			out = append(out, n.Name)
		}
	}
	return out
}
