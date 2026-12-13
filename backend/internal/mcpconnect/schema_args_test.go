package mcpconnect

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestEveryArgumentAToolReadsIsAdvertised(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	checked := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			name, body := toolNameAndCall(lit)
			if name == "" || body == nil {
				return true
			}
			op, found := findTool(name)
			if !found {
				return true
			}
			props, _ := advertisedSchema(op)["properties"].(map[string]any)
			for _, key := range argKeysRead(body) {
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

func toolNameAndCall(lit *ast.CompositeLit) (string, *ast.BlockStmt) {
	var name string
	var body *ast.BlockStmt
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
		case "Call":
			if fn, ok := kv.Value.(*ast.FuncLit); ok {
				body = fn.Body
			}
		}
	}
	return name, body
}

func argKeysRead(body *ast.BlockStmt) []string {
	var keys []string
	add := func(e ast.Expr) {
		if s, ok := e.(*ast.BasicLit); ok && s.Kind == token.STRING {
			if k, err := strconv.Unquote(s.Value); err == nil {
				keys = append(keys, k)
			}
		}
	}
	isArgs := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		return ok && id.Name == "args"
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IndexExpr:
			if isArgs(x.X) {
				add(x.Index)
			}
		case *ast.CallExpr:
			for i := 0; i+1 < len(x.Args); i++ {
				if isArgs(x.Args[i]) {
					add(x.Args[i+1])
				}
			}
		}
		return true
	})
	return keys
}
