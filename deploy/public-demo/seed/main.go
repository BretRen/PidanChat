// Command seed builds a clean, offline snapshot for the shared demo.
package main

import (
	"encoding/json"
	"log"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"pdnode.com/x/pidanchat/internal/chat"
	_ "pdnode.com/x/pidanchat/migrations"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: seed TEMPLATE_DIRECTORY")
	}
	origin := os.Getenv("DEMO_URL")
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		log.Fatal("Set DEMO_URL to the public URL")
	}
	dir := os.Args[1]
	target := filepath.Join(dir, "snapshot")
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		log.Fatal("Template already exists. Use a new template volume to rebuild.")
	}
	tmp, err := os.MkdirTemp(dir, "seed-")
	must(err)
	defer os.RemoveAll(tmp)
	seed(tmp, origin)
	must(os.Rename(tmp, target))
	log.Print("Demo template ready")
}

func seed(dir, origin string) {
	a := core.NewBaseApp(core.BaseAppConfig{DataDir: dir})
	must(a.Bootstrap())
	defer func() { must(a.ClearBootstrap()) }()
	must(a.RunAllMigrations())
	chat.Hooks(a)
	settings := a.Settings()
	settings.Meta.AppName = "PidanChat Demo"
	settings.Meta.AppURL = origin
	settings.RateLimits.Enabled = true
	settings.SMTP.Enabled = false
	must(a.Save(settings))
	account := func(collection, name string) *core.Record {
		c, err := a.FindCollectionByNameOrId(collection)
		must(err)
		r := core.NewRecord(c)
		r.SetEmail(strings.ToLower(name) + "@example.com")
		r.SetVerified(true)
		if collection == "users" {
			r.Set("name", name)
			r.SetPassword("PidanDemo2026!")
		} else {
			r.SetRandomPassword()
		}
		must(a.Save(r))
		return r
	}
	account("_superusers", "Internal")
	owner, member := account("users", "Owner"), account("users", "Member")
	router, err := apis.NewRouter(a)
	must(err)
	chat.Register(router)
	handler, err := router.BuildMux()
	must(err)
	post := func(user *core.Record, path, body string) map[string]any {
		token, err := user.NewAuthToken()
		must(err)
		req := httptest.NewRequest("POST", "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code == 204 {
			return nil
		}
		if w.Code != 201 {
			panic(w.Body.String())
		}
		var result struct{ Data map[string]any }
		must(json.Unmarshal(w.Body.Bytes(), &result))
		return result.Data
	}
	ws := post(owner, "/workspaces", `{"name":"PidanChat Demo","slug":"demo"}`)["id"].(string)
	base := "/workspaces/" + ws
	invite := post(owner, base+"/invitations", `{"email":"member@example.com"}`)
	post(member, "/invitations/"+invite["token"].(string)+"/accept", "")
	general, err := a.FindFirstRecordByData("channels", "workspace_id", ws)
	must(err)
	messages := base + "/channels/" + general.Id + "/messages"
	post(owner, messages, `{"content":"Welcome! This shared demo resets every hour. Please don’t enter personal information."}`)
	post(member, messages, `{"content":"Try editing a message or browsing channels."}`)
	post(owner, base+"/channels", `{"name":"random"}`)
}
