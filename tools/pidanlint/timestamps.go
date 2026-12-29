package main

import (
	"go/ast"
	"go/types"
	"strconv"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

func isTimestamp(p *analysis.Pass, c *ast.CallExpr, fn *types.Func) bool {
	if fn.Name() != "String" || len(c.Args) != 0 {
		return false
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	inner, ok := sel.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	factory := typeutil.StaticCallee(p.TypesInfo, inner)
	if factory == nil || factory.FullName() != pbPath+"/tools/types.NowDateTime" {
		return false
	}
	now, ok := p.Pkg.Scope().Lookup("now").(*types.Func)
	if !ok {
		return false
	}
	scope := p.Pkg.Scope().Innermost(c.Pos())
	if scope == nil {
		return false
	}
	_, visible := scope.LookupParent("now", c.Pos())
	if visible != now {
		return false
	}
	for _, file := range p.Files {
		if file.Pos() > c.Pos() || file.End() < c.End() {
			continue
		}
		for _, decl := range file.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok && p.TypesInfo.Defs[f.Name] == now && f.Pos() <= c.Pos() && c.End() <= f.End() {
				return false
			}
		}
		for _, comment := range file.Comments {
			if comment.Pos() > c.Pos() && comment.End() < c.End() {
				return false
			}
		}
	}
	return true
}

// Replace all matching calls in a file together, so an import is removed
// exactly once and only when none of its uses remain.
func reportTimestamps(p *analysis.Pass, f *ast.File, calls []*ast.CallExpr) {
	if len(calls) == 0 {
		return
	}
	edits := []analysis.TextEdit{}
	for _, c := range calls {
		edits = append(edits, analysis.TextEdit{Pos: c.Pos(), End: c.End(), NewText: []byte("now()")})
	}
	for _, spec := range f.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if path != pbPath+"/tools/types" {
			continue
		}
		imported := p.TypesInfo.PkgNameOf(spec)
		if imported == nil {
			continue
		}
		used := false
		for id, obj := range p.TypesInfo.Uses {
			if id.Pos() < f.Pos() || id.Pos() > f.End() {
				continue
			}
			if obj != imported && !(imported.Name() == "." && obj.Pkg() == imported.Imported()) {
				continue
			}
			replaced := false
			for _, c := range calls {
				if c.Pos() <= id.Pos() && id.End() <= c.End() {
					replaced = true
					break
				}
			}
			if !replaced {
				used = true
				break
			}
		}
		if !used && imported.Name() != "_" {
			var n ast.Node = spec
			for _, decl := range f.Decls {
				if group, ok := decl.(*ast.GenDecl); ok && len(group.Specs) == 1 && group.Specs[0] == spec {
					n = group
				}
			}
			edits = append(edits, analysis.TextEdit{Pos: n.Pos(), End: n.End()})
		}
	}
	for i, c := range calls {
		d := analysis.Diagnostic{Pos: c.Pos(), End: c.End(), Message: "PC005: use now() for PidanChat timestamps"}
		if i == 0 {
			d.SuggestedFixes = []analysis.SuggestedFix{{Message: "Use now() throughout this file", TextEdits: edits}}
		}
		p.Report(d)
	}
}
