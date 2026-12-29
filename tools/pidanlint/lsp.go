package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"go/token"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf16"

	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

type object = map[string]any
type request struct {
	ID     json.RawMessage
	Method string
	Params struct {
		TextDocument struct {
			URI     string
			Text    string
			Version int
		}
		ContentChanges []struct{ Text string }
		Context        struct{ Diagnostics []struct{ Code any } }
	}
}

func readMessage(r *bufio.Reader, msg any) error {
	size := 0
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return err
		}
		if line == "\r\n" {
			break
		}
		k, v, _ := strings.Cut(line, ":")
		if strings.EqualFold(k, "Content-Length") {
			size, err = strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				return err
			}
		}
	}
	if size <= 0 || size > 32<<20 {
		return fmt.Errorf("invalid LSP message size %d", size)
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(r, body); err != nil {
		return err
	}
	return json.Unmarshal(body, msg)
}

func writeMessage(w io.Writer, msg object) error {
	msg["jsonrpc"] = "2.0"
	b, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(b), b)
	return err
}

type document struct {
	path, text string
	version    int
	actions    []object
}

func chatFile(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" || u.Host != "" || !strings.HasSuffix(u.Path, ".go") {
		return ""
	}
	path := filepath.FromSlash(u.Path)
	dir := filepath.Dir(path)
	if filepath.Base(dir) != "chat" || filepath.Base(filepath.Dir(dir)) != "internal" {
		return ""
	}
	mod, err := os.ReadFile(filepath.Join(dir, "..", "..", "go.mod"))
	if err != nil || modfile.ModulePath(mod) != "pdnode.com/x/pidanchat" {
		return ""
	}
	return path
}

// Gram sends full buffers. Keep edits in memory, then check the package on
// open/save. Never apply an edit computed for an older document version.
func serve(in io.Reader, out io.Writer) error {
	reader := bufio.NewReader(in)
	docs := map[string]*document{}
	for {
		var req request
		err := readMessage(reader, &req)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		doc := req.Params.TextDocument
		uri := doc.URI
		reply := object{"id": req.ID, "result": nil}
		switch req.Method {
		case "initialize":
			reply["result"] = object{"capabilities": object{"textDocumentSync": object{"openClose": true, "change": 1, "save": true}, "codeActionProvider": true}}
		case "shutdown":
		case "exit":
			return nil
		case "textDocument/didOpen", "textDocument/didSave":
			if req.Method == "textDocument/didOpen" {
				path := chatFile(uri)
				if path == "" {
					continue
				}
				docs[uri] = &document{path: path, text: doc.Text, version: doc.Version}
			}
			if docs[uri] == nil {
				continue
			}
			if err := diagnose(docs, out); err != nil {
				return err
			}
		case "textDocument/didChange":
			if d := docs[uri]; d != nil && len(req.Params.ContentChanges) > 0 {
				d.text = req.Params.ContentChanges[len(req.Params.ContentChanges)-1].Text
				d.version = doc.Version
				d.actions = nil
			}
		case "textDocument/didClose":
			if docs[uri] != nil {
				delete(docs, uri)
				if err := publish(out, uri, nil, []object{}); err != nil {
					return err
				}
			}
		case "textDocument/codeAction":
			reply["result"] = []object{}
			for _, diag := range req.Params.Context.Diagnostics {
				if diag.Code == "PC005" && docs[uri] != nil {
					reply["result"] = docs[uri].actions
				}
			}
		default:
			if req.ID == nil {
				continue
			}
			delete(reply, "result")
			reply["error"] = object{"code": -32601, "message": "Method not found"}
		}
		if req.ID != nil {
			if err := writeMessage(out, reply); err != nil {
				return err
			}
		}
	}
}

func publish(w io.Writer, uri string, version any, diags []object) error {
	params := object{"uri": uri, "diagnostics": diags}
	if version != nil {
		params["version"] = version
	}
	return writeMessage(w, object{"method": "textDocument/publishDiagnostics", "params": params})
}

func span(f *token.File, text string, start, end token.Pos) object {
	pos := func(p token.Pos) object {
		line := f.Line(p)
		prefix := text[f.Offset(f.LineStart(line)):f.Offset(p)]
		return object{"line": line - 1, "character": len(utf16.Encode([]rune(prefix)))}
	}
	return object{"start": pos(start), "end": pos(end)}
}

func diagnose(docs map[string]*document, out io.Writer) error {
	overlay := map[string][]byte{}
	var dir string
	for _, d := range docs {
		d.actions = nil
		overlay[d.path] = []byte(d.text)
		dir = filepath.Dir(d.path)
	}
	cfg := &packages.Config{Dir: dir, Mode: packages.LoadSyntax, Overlay: overlay, BuildFlags: []string{"-mod=readonly"}}
	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return writeMessage(out, object{"method": "window/logMessage", "params": object{"type": 2, "message": err.Error()}})
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{analyzer}, pkgs, nil)
	if err != nil {
		return err
	}
	for uri, d := range docs {
		diags := []object{}
		for _, action := range graph.Roots {
			for _, diag := range action.Diagnostics {
				file := action.Package.Fset.File(diag.Pos)
				if file == nil || file.Name() != d.path || file.Size() != len(d.text) {
					continue
				}
				code, msg, _ := strings.Cut(diag.Message, ": ")
				diags = append(diags, object{"range": span(file, d.text, diag.Pos, diag.End), "code": code, "message": msg, "source": "pidanlint", "severity": 2})
				for _, fix := range diag.SuggestedFixes {
					var edits []object
					for _, edit := range fix.TextEdits {
						edits = append(edits, object{"range": span(file, d.text, edit.Pos, edit.End), "newText": string(edit.NewText)})
					}
					change := object{"textDocument": object{"uri": uri, "version": d.version}, "edits": edits}
					d.actions = append(d.actions, object{"title": fix.Message, "kind": "quickfix", "edit": object{"documentChanges": []object{change}}})
				}
			}
		}
		if err := publish(out, uri, d.version, diags); err != nil {
			return err
		}
	}
	return nil
}
