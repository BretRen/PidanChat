package main

import (
	"fmt"
	"go/ast"
	"net/http"
	"reflect"
	"strconv"
	"strings"
)

// Give ambiguous handler names a human-readable label. New handlers still work
// without an entry here.
func summary(verb, name string) string {
	labels := map[string]string{
		"logout": "Sign out on all devices", "accept": "Accept invitation", "list": "List workspaces",
		"create": "Create workspace", "show": "Get workspace", "rename": "Rename workspace", "destroy": "Delete workspace",
		"listRoles": "List roles", "deleteRole": "Delete role", "listMembers": "List workspace members",
		"leaveWorkspace": "Leave workspace", "remove": "Remove workspace member", "invite": "Create invitation",
		"pending": "List pending invitations", "revoke": "Revoke invitation", "listChannels": "List channels",
		"newChannel": "Create channel", "updateChannel": "Update channel", "deleteChannel": "Delete channel",
		"joinChannel": "Join channel", "leaveChannel": "Leave channel", "listChannelMembers": "List channel members",
		"addChannelMembership": "Add channel member", "deleteChannelMembership": "Remove channel member",
		"history": "Get message history", "post": "Send message", "editMessage": "Edit message", "deleteMessage": "Delete message",
	}
	switch name {
	case "saveRole":
		if verb == "POST" {
			return "Create role"
		}
		return "Update role"
	case "assign":
		if verb == "PUT" {
			return "Assign role"
		}
		return "Unassign role"
	}
	if label := labels[name]; label != "" {
		return label
	}
	return name
}

func operation(fn *ast.FuncDecl, verb, path, access string) (obj, error) {
	name := fn.Name.Name
	tag := "Account"
	var params []obj
	for _, part := range strings.Split(path, "/") {
		if strings.HasPrefix(part, "{") {
			params = append(params, obj{"in": "path", "name": strings.Trim(part, "{}"), "required": true, "schema": obj{"type": "string"}})
		} else if part != "" && part != "api" && part != "v1" && part != "me" && part != "accept" {
			tag = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	if tag == "Members" && strings.Contains(path, "/channels/") {
		tag = "Channel members"
	}
	description := "Access: " + access + "."
	if text := strings.TrimSpace(fn.Doc.Text()); text != "" {
		description += "\n\n" + text
	}
	op := obj{"tags": []string{tag}, "operationId": strings.ToLower(verb) + "-" + name,
		"summary": summary(verb, name), "description": description}
	responses := obj{"401": obj{"description": "Authentication required"}}
	status := func(e ast.Expr) {
		if n, ok := e.(*ast.BasicLit); ok {
			code, _ := strconv.Atoi(n.Value)
			responses[n.Value] = obj{"description": http.StatusText(code)}
		}
	}
	payloads := map[string]*ast.StructType{}
	var payload *ast.StructType
	var readsBody bool
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ValueSpec:
			if len(x.Names) == 1 {
				payloads[x.Names[0].Name], _ = x.Type.(*ast.StructType)
			}
		case *ast.KeyValueExpr:
			if ident(x.Key) == "code" {
				status(x.Value)
			}
		case *ast.CallExpr:
			switch ident(x.Fun) {
			case "ok":
				status(x.Args[1])
			case "fail":
				status(x.Args[0])
			case "body":
				readsBody = true
				if ref, ok := x.Args[1].(*ast.UnaryExpr); ok {
					payload = payloads[ident(ref.X)]
				}
			}
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok || len(x.Args) == 0 {
				return true
			}
			if sel.Sel.Name == "NoContent" {
				status(x.Args[0])
			}
			if sel.Sel.Name == "Get" {
				query, ok := sel.X.(*ast.CallExpr)
				if !ok {
					return true
				}
				method, ok := query.Fun.(*ast.SelectorExpr)
				if !ok || method.Sel.Name != "Query" {
					return true
				}
				if key, ok := literal(x.Args[0]); ok {
					schema := obj{"type": "string"}
					if key == "offset" {
						schema = obj{"type": "integer", "minimum": 0}
					}
					params = append(params, obj{"name": key, "in": "query", "schema": schema})
				}
			}
		}
		return true
	})
	// saveRole selects the status dynamically based on the presence of a role ID.
	if name == "saveRole" {
		if verb == "POST" {
			responses["201"] = obj{"description": "Created"}
		} else {
			responses["200"] = obj{"description": "OK"}
		}
	}
	if responses["200"] == nil && responses["201"] == nil && responses["204"] == nil {
		return nil, fmt.Errorf("cannot infer success response for %s", name)
	}
	if len(params) > 0 {
		op["parameters"] = params
	}
	if readsBody {
		if payload == nil {
			return nil, fmt.Errorf("expected a local request struct")
		}
		schema, err := requestSchema(payload, name == "saveRole" && verb == "POST")
		if err != nil {
			return nil, err
		}
		op["requestBody"] = obj{"required": true, "content": obj{"application/json": obj{"schema": schema}}}
		responses["422"] = obj{"description": "Invalid request body"}
	}
	op["responses"] = responses
	return op, nil
}

func requestSchema(st *ast.StructType, requireName bool) (obj, error) {
	props := obj{}
	var required []string
	for _, field := range st.Fields.List {
		typ := field.Type
		ptr, optional := typ.(*ast.StarExpr)
		if optional {
			typ = ptr.X
		}
		schema := obj{"type": "string"}
		if arr, ok := typ.(*ast.ArrayType); ok && ident(arr.Elt) == "string" {
			schema = obj{"type": "array", "items": schema}
		} else if ident(typ) != "string" {
			return nil, fmt.Errorf("unsupported request type %T", typ)
		}
		for _, n := range field.Names {
			key := strings.ToLower(n.Name[:1]) + n.Name[1:]
			if field.Tag != nil {
				raw, _ := literal(field.Tag)
				tag, _, _ := strings.Cut(reflect.StructTag(raw).Get("json"), ",")
				if tag == "-" {
					continue
				}
				if tag != "" {
					key = tag
				}
			}
			props[key] = schema
			if !optional || requireName && key == "name" {
				required = append(required, key)
			}
		}
	}
	schema := obj{"type": "object", "properties": props}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema, nil
}
