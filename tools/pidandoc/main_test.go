package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChatAPI(t *testing.T) {
	doc, err := generate("../../internal/chat")
	if err != nil {
		t.Fatal(err)
	}
	paths := doc["paths"].(obj)
	members := paths["/api/v1/workspaces/{ws}/channels/{channel}/members"].(obj)
	post := members["post"].(obj)
	if !strings.Contains(post["description"].(string), "channels.members.manage") || post["responses"].(obj)["204"] == nil {
		t.Fatal(post)
	}
	schema := post["requestBody"].(obj)["content"].(obj)["application/json"].(obj)["schema"].(obj)
	if schema["properties"].(obj)["userId"] == nil {
		t.Fatal(schema)
	}
	params := members["get"].(obj)["parameters"].([]obj)
	if len(params) != 3 || params[2]["name"] != "offset" {
		t.Fatal(params)
	}
	ids := map[string]bool{}
	for path, methods := range paths {
		for _, op := range methods.(obj) {
			id := op.(obj)["operationId"].(string)
			if ids[id] {
				t.Fatalf("%s duplicates operation %s", path, id)
			}
			ids[id] = true
		}
	}
}

func TestUnsupportedRoute(t *testing.T) {
	dir := t.TempDir()
	src := "package chat\nfunc Register(r *router){r.GET(dynamicPath, handler)}"
	if err := os.WriteFile(filepath.Join(dir, "api.go"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := generate(dir); err == nil {
		t.Fatal("dynamic route was silently skipped")
	}
}
