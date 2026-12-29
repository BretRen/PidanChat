package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestRules(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), analyzer, chatPath)
}

func TestGram(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "internal/chat")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "go.mod"), "module pdnode.com/x/pidanchat\n\ngo 1.27.3\n")
	path := filepath.Join(dir, "chat.go")
	write(path, "package chat\n")
	uri := (&url.URL{Scheme: "file", Path: path}).String()
	var in, out bytes.Buffer
	send := func(method string, params object, id int) {
		req := object{"method": method, "params": params}
		if id != 0 {
			req["id"] = id
		}
		if err := writeMessage(&in, req); err != nil {
			t.Fatal(err)
		}
	}
	send("initialize", nil, 1)
	bad := "package chat\nfunc fail(code int,msg string){}\nfunc example(){/*🌎*/fail(500,\"oops\")}\n"
	doc := object{"uri": uri, "text": bad, "version": 1}
	send("textDocument/didOpen", object{"textDocument": doc}, 0)
	doc = object{"uri": uri, "version": 2}
	send("textDocument/didChange", object{"textDocument": doc, "contentChanges": []object{{"text": strings.Replace(bad, "500", "404", 1)}}}, 0)
	send("textDocument/didSave", object{"textDocument": doc}, 0)
	send("textDocument/didClose", object{"textDocument": doc}, 0)
	send("shutdown", nil, 2)
	send("exit", nil, 0)
	if err := serve(&in, &out); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(&out)
	for i := 0; i < 5; i++ {
		var result struct {
			ID     json.RawMessage
			Method string
			Params struct {
				Diagnostics []struct {
					Code  string
					Range struct{ Start struct{ Character int } }
				}
			}
		}
		if err := readMessage(reader, &result); err != nil {
			t.Fatal(err)
		}
		if i == 0 || i == 4 {
			if result.ID == nil {
				t.Fatal("missing reply")
			}
			continue
		}
		if result.Method != "textDocument/publishDiagnostics" {
			t.Fatal(result.Method)
		}
		ds := result.Params.Diagnostics
		if i == 1 {
			if len(ds) != 1 || ds[0].Code != "PC001" || ds[0].Range.Start.Character != 26 {
				t.Fatalf("unexpected diagnostic %v", ds)
			}
		} else if len(ds) != 0 {
			t.Fatal(ds)
		}
	}
}
