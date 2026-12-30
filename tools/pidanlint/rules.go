package main

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const chatPath = "pdnode.com/x/pidanchat/internal/chat"
const pbPath = "ganigeorgiev.com/pocketbase/pocketbase"

var analyzer = &analysis.Analyzer{
	Name:             "pidanlint",
	RunDespiteErrors: true,
	Doc:              "check PidanChat error handling, permissions, PocketBase fields and timestamps",
	Run:              run,
}

// Schema for literal createRecord calls. Keep in sync with migrations/002_chat.go
// and subsequent field migrations. Dynamic collections and keys are skipped.
var fields = map[string]string{
	"workspaces":             "name slug owner_id created_at",
	"workspace_members":      "workspace_id user_id status joined_at",
	"workspace_roles":        "workspace_id key name permissions is_system",
	"workspace_member_roles": "workspace_id membership_id role_id",
	"workspace_invitations":  "workspace_id created_by email token_hash expires_at created_at accepted_at revoked_at",
	"channels":               "workspace_id name description is_private created_by_id created_at",
	"channel_members":        "channel_id user_id joined_at role",
	"topics":                 "channel_id title created_by_id is_archived created_at",
	"messages":               "channel_id topic_id sender_id content created_at edited_at deleted_at",
}

func stringValue(p *analysis.Pass, e ast.Expr) (string, bool) {
	v := p.TypesInfo.Types[e].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}

func permissionKeys(p *analysis.Pass) map[string]bool {
	keys := map[string]bool{"": true, "@owner": true}
	target := p.Pkg.Scope().Lookup("grants")
	if target == nil {
		return nil
	}
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, s := range group.Specs {
				spec, ok := s.(*ast.ValueSpec)
				if !ok || len(spec.Names) != 1 || p.TypesInfo.Defs[spec.Names[0]] != target || len(spec.Values) != 1 {
					continue
				}
				list, ok := spec.Values[0].(*ast.CompositeLit)
				if !ok {
					return nil
				}
				for _, item := range list.Elts {
					key, ok := stringValue(p, item)
					if !ok {
						return nil
					}
					keys[key] = true
				}
				return keys
			}
		}
	}
	return nil
}

func run(p *analysis.Pass) (any, error) {
	if p.Pkg.Path() != chatPath {
		return nil, nil
	}
	keys := permissionKeys(p)
	for _, f := range p.Files {
		var stamps []*ast.CallExpr
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn := typeutil.StaticCallee(p.TypesInfo, call)
			if fn == nil || fn.Pkg() == nil {
				return true
			}
			switch fn.Pkg().Path() {
			case chatPath:
				switch fn.Name() {
				case "fail":
					if len(call.Args) == 2 {
						checkFail(p, call)
					}
				case "scope", "can":
					if keys != nil && len(call.Args) > 0 {
						if k, ok := stringValue(p, call.Args[0]); ok && !keys[k] {
							p.ReportRangef(call.Args[0], "PC003: unknown permission %q; check grants", k)
						}
					}
				case "createRecord":
					if len(call.Args) == 3 {
						checkFields(p, call)
					}
				}
			case pbPath + "/core":
				if fn.FullName() == "(*"+pbPath+"/core.Record).Set" && len(call.Args) == 2 {
					if k, ok := stringValue(p, call.Args[0]); ok && strings.Contains(k, ".") {
						p.ReportRangef(call.Args[0], "PC004: Record.Set treats %q as a literal key; set a nested object instead", k)
					}
				}
			case pbPath + "/tools/types":
				if isTimestamp(p, call, fn) {
					stamps = append(stamps, call)
				}
			}
			return true
		})
		reportTimestamps(p, f, stamps)
	}
	return nil, nil
}

func checkFail(p *analysis.Pass, call *ast.CallExpr) {
	if v := p.TypesInfo.Types[call.Args[0]].Value; v != nil && v.Kind() == constant.Int {
		if status, ok := constant.Int64Val(v); ok && (status < 400 || status >= 500) {
			p.ReportRangef(call.Args[0], "PC001: fail expects HTTP 400-499, got %d", status)
		}
	}
	ast.Inspect(call.Args[1], func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok || len(c.Args) != 0 {
			return true
		}
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Error" {
			return true
		}
		if t := p.TypesInfo.TypeOf(sel.X); t != nil && types.Implements(t, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
			p.ReportRangef(c, "PC002: avoid exposing err.Error() in a client-facing message")
		}
		return true
	})
}

func checkFields(p *analysis.Pass, c *ast.CallExpr) {
	name, _ := stringValue(p, c.Args[1])
	schema, known := fields[name]
	obj, ok := c.Args[2].(*ast.CompositeLit)
	if !known || !ok {
		return
	}
	allowed := strings.Fields(schema)
	for _, element := range obj.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := stringValue(p, pair.Key); ok && key != "id" && !slices.Contains(allowed, key) {
			p.ReportRangef(pair.Key, "PC004: unknown field %q on %s", key, name)
		}
	}
}
