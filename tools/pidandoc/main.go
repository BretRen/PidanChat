// Command pidandoc extracts PidanChat's versioned routes without starting PocketBase.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type obj = map[string]any

func main() {
	out := flag.String("out", "docs/public/openapi.json", "output file")
	flag.Parse()
	doc, err := generate("internal/chat")
	if err != nil {
		log.Fatal(err)
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Dir(*out), 0755); err != nil {
		log.Fatal(err)
	}
	if err = os.WriteFile(*out, append(data, '\n'), 0644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Generated %s (%d paths)\n", *out, len(doc["paths"].(obj)))
}

func generate(dir string) (obj, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	set := token.NewFileSet()
	funcs := map[string]*ast.FuncDecl{}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, path, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
				funcs[fn.Name.Name] = fn
			}
		}
	}
	register := funcs["Register"]
	if register == nil {
		return nil, fmt.Errorf("missing Register in %s", dir)
	}
	paths := obj{}
	groups := map[string]string{register.Type.Params.List[0].Names[0].Name: ""}
	for _, stmt := range register.Body.List {
		var call *ast.CallExpr
		var group string
		switch s := stmt.(type) {
		case *ast.AssignStmt:
			group = ident(s.Lhs[0])
			call, _ = s.Rhs[0].(*ast.CallExpr)
		case *ast.ExprStmt:
			call, _ = s.X.(*ast.CallExpr)
		}
		problem := func() error { return fmt.Errorf("%s: unsupported route declaration", set.Position(stmt.Pos())) }
		verified := false
		// Unwrap chained middleware before resolving the group or verb.
		for call != nil {
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return nil, problem()
			}
			if sel.Sel.Name != "Bind" && sel.Sel.Name != "BindFunc" && sel.Sel.Name != "Unbind" {
				break
			}
			for _, arg := range call.Args {
				verified = verified || ident(arg) == "verified"
			}
			call, _ = sel.X.(*ast.CallExpr)
		}
		if call == nil || len(call.Args) == 0 {
			return nil, problem()
		}
		sel := call.Fun.(*ast.SelectorExpr)
		verb := sel.Sel.Name
		prefix, ok := groups[ident(sel.X)]
		path, lit := literal(call.Args[0])
		if !ok || !lit {
			return nil, problem()
		}
		path = prefix + path
		if verb == "Group" && group != "" {
			groups[group] = path
			continue
		}
		switch verb {
		case "GET", "POST", "DELETE", "PATCH", "PUT":
		default:
			return nil, problem()
		}
		if len(call.Args) != 2 {
			return nil, problem()
		}
		handler := ident(call.Args[1])
		access := "Signed-in user"
		if scope, ok := call.Args[1].(*ast.CallExpr); ok {
			if ident(scope.Fun) != "scope" || len(scope.Args) != 2 {
				return nil, problem()
			}
			handler = ident(scope.Args[1])
			key, ok := literal(scope.Args[0])
			switch {
			case ident(scope.Args[0]) == "ownerOnly":
				access = "Workspace owner"
			case !ok:
				return nil, problem()
			case key == "":
				access = "Active workspace member"
			default:
				access = "Active workspace member with " + key
			}
			verified = verified || verb != "GET"
		}
		if verified {
			access += ", verified email required"
		}
		if funcs[handler] == nil {
			return nil, problem()
		}
		if paths[path] == nil {
			paths[path] = obj{}
		}
		methods := paths[path].(obj)
		method := strings.ToLower(verb)
		if methods[method] != nil {
			return nil, fmt.Errorf("duplicate %s %s", verb, path)
		}
		op, err := operation(funcs[handler], verb, path, access)
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", verb, path, err)
		}
		methods[method] = op
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no routes found")
	}
	return obj{
		"openapi":    "3.0.3",
		"info":       obj{"title": "PidanChat API", "version": "v1", "description": "Use a PocketBase user token as a Bearer token. Successful JSON responses wrap the result in data. HTTP 204 has no body."},
		"paths":      paths,
		"components": obj{"securitySchemes": obj{"BearerAuth": obj{"type": "http", "scheme": "bearer"}}},
		"security":   []obj{{"BearerAuth": []string{}}},
	}, nil
}

func ident(e ast.Expr) string {
	if i, ok := e.(*ast.Ident); ok {
		return i.Name
	}
	return ""
}
func literal(e ast.Expr) (string, bool) {
	if l, ok := e.(*ast.BasicLit); ok && l.Kind == token.STRING {
		v, err := strconv.Unquote(l.Value)
		return v, err == nil
	}
	return "", false
}
