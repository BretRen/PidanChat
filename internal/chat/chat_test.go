package chat

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	_ "pdnode.com/x/pidanchat/migrations"
)

type suite struct {
	t *testing.T
	a core.App
	h http.Handler
}

func setup(t *testing.T) suite {
	t.Helper()
	a := core.NewBaseApp(core.BaseAppConfig{DataDir: t.TempDir()})
	if err := a.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.ClearBootstrap() })
	if err := a.RunAllMigrations(); err != nil {
		t.Fatal(err)
	}
	Hooks(a)
	r, err := apis.NewRouter(a)
	if err != nil {
		t.Fatal(err)
	}
	Register(r)
	h, err := r.BuildMux()
	if err != nil {
		t.Fatal(err)
	}
	return suite{t, a, h}
}

func (s suite) user(name string) *core.Record {
	s.t.Helper()
	c, err := s.a.FindCollectionByNameOrId("users")
	if err != nil {
		s.t.Fatal(err)
	}
	u := core.NewRecord(c)
	u.Set("name", name)
	u.SetEmail(name + "@example.invalid")
	u.SetVerified(true)
	u.SetRandomPassword()
	if err = s.a.Save(u); err != nil {
		s.t.Fatal(err)
	}
	return u
}

func (s suite) call(u *core.Record, method, path, payload string, status int) any {
	s.t.Helper()
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if u != nil {
		token, err := u.NewAuthToken()
		if err != nil {
			s.t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, req)
	if w.Code != status {
		s.t.Fatalf("%s status %d, expected %d", method, w.Code, status)
	}
	if status >= 300 || status == 204 {
		return nil
	}
	var out struct{ Data any }
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		s.t.Fatal(err)
	}
	return out.Data
}

func (s suite) workspace(owner *core.Record, slug string) string {
	s.t.Helper()
	ws := s.call(owner, "POST", "/workspaces", fmt.Sprintf(`{"name":"Space","slug":%q}`, slug), 201).(object)
	return "/workspaces/" + ws["id"].(string)
}

func (s suite) invite(u *core.Record, ws string, target *core.Record) string {
	s.t.Helper()
	invite := s.call(u, "POST", ws+"/invitations", fmt.Sprintf(`{"email":%q}`, target.Email()), 201).(object)
	return "/invitations/" + invite["token"].(string) + "/accept"
}

func TestInvitationAndDelivery(t *testing.T) {
	s := setup(t)
	owner := s.user("owner")
	guest := s.user("guest")
	other := s.user("other")
	ws := s.workspace(owner, "home")
	s.call(nil, "GET", ws, "", 401)
	s.call(other, "GET", ws, "", 404)
	link := s.invite(owner, ws, guest)
	s.call(other, "POST", link, "", 400)
	s.call(guest, "POST", link, "", 204)
	s.call(guest, "POST", link, "", 400)
	s.call(guest, "DELETE", ws, "", 404)
	s.call(guest, "POST", ws+"/invitations", `{}`, 403)
	channels := s.call(guest, "GET", ws+"/channels", "", 200).([]any)
	path := ws + "/channels/" + channels[0].(object)["id"].(string) + "/messages"
	s.call(guest, "POST", path, `{"content":"hello"}`, 201)
	messages := s.call(owner, "GET", path, "", 200).([]any)
	if len(messages) != 1 || messages[0].(object)["content"] != "hello" {
		t.Fatal("history")
	}
	s.call(other, "GET", path, "", 404)
	self := s.call(guest, "GET", ws, "", 200).(object)
	s.call(owner, "DELETE", ws+"/members/"+self["membershipId"].(string), "", 204)
	s.call(guest, "GET", path, "", 404)
	s.call(guest, "POST", s.invite(owner, ws, guest), "", 204)
	s.call(guest, "GET", path, "", 200)
}

func TestRolesAndIsolation(t *testing.T) {
	s := setup(t)
	owner := s.user("owner")
	guest := s.user("guest")
	other := s.user("other")
	ws := s.workspace(owner, "alpha")
	second := s.workspace(owner, "beta")
	for _, w := range []string{ws, second} {
		s.call(guest, "POST", s.invite(owner, w, guest), "", 204)
	}
	self := s.call(guest, "GET", ws, "", 200).(object)
	member := ws + "/members/" + self["membershipId"].(string) + "/roles/"
	const payload = `{"name":"Host","permissions":["members.invite","workspace.update"]}`
	role := s.call(owner, "POST", ws+"/roles", payload, 201).(object)["id"].(string)
	foreign := s.call(owner, "POST", second+"/roles", payload, 201).(object)["id"].(string)
	s.call(guest, "PUT", member+role, "", 404)
	s.call(owner, "PUT", member+foreign, "", 404)
	s.call(owner, "PUT", member+role, "", 204)
	s.call(owner, "PUT", member+role, "", 204)
	s.call(owner, "GET", ws+"/members", "", 200)
	s.call(owner, "GET", ws+"/roles", "", 200)
	s.call(guest, "PATCH", ws, `{"name":"Renamed"}`, 200)
	s.call(guest, "PATCH", second, `{"name":"Wrong"}`, 404)
	link := s.invite(guest, ws, other)
	s.call(owner, "DELETE", member+role, "", 204)
	s.call(other, "POST", link, "", 400)
	s.call(guest, "PATCH", ws, `{"name":"Revoked"}`, 404)
	s.call(owner, "DELETE", ws, "", 204)
	s.call(owner, "GET", ws, "", 404)
}

func TestCollectionAccess(t *testing.T) {
	s := setup(t)
	owner, guest := s.user("owner"), s.user("guest")
	ws := s.workspace(owner, "alpha")
	other := s.workspace(guest, "beta")
	channel := s.call(owner, "GET", ws+"/channels", "", 200).([]any)[0].(object)["id"].(string)
	msg := s.call(owner, "POST", ws+"/channels/"+channel+"/messages", `{"content":"hello"}`, 201).(object)
	if msg["createdAt"] == "" {
		t.Fatal("missing timestamp")
	}
	call := func(user *core.Record, method, path string, status int) object {
		t.Helper()
		req := httptest.NewRequest(method, "/api/collections/"+path, strings.NewReader("{}"))
		token, err := user.NewAuthToken()
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.h.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s got %d want %d %s", method, path, w.Code, status, w.Body.String())
		}
		var data object
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	call(owner, "GET", "workspaces/records/"+strings.TrimPrefix(ws, "/workspaces/"), 200)
	call(owner, "GET", "channels/records/"+channel, 200)
	path := "messages/records/" + msg["id"].(string)
	call(owner, "GET", path, 200)
	call(guest, "GET", path, 404)
	call(guest, "GET", "workspaces/records/"+strings.TrimPrefix(other, "/workspaces/"), 200)
	call(owner, "GET", "workspace_invitations/records", 403)
	call(guest, "POST", "workspace_member_roles/records", 403)
	call(owner, "POST", "messages/records", 403)
	s.call(guest, "POST", s.invite(owner, ws, guest), "", 204)
	call(guest, "GET", path, 200)
	self := s.call(guest, "GET", ws, "", 200).(object)
	s.call(owner, "DELETE", ws+"/members/"+self["membershipId"].(string), "", 204)
	call(guest, "GET", path, 404)
	for _, name := range []string{"messages", "workspace_member_roles"} {
		if call(guest, "GET", name+"/records", 200)["totalItems"] != float64(0) {
			t.Fatal("leak", name)
		}
	}
}

func TestDashboardCollections(t *testing.T) {
	s := setup(t)
	owner := s.user("owner")
	ws := s.workspace(owner, "demo")
	s.invite(owner, ws, s.user("guest"))
	c, err := s.a.FindCollectionByNameOrId("_superusers")
	if err != nil {
		t.Fatal(err)
	}
	admin := core.NewRecord(c)
	admin.SetEmail("admin@example.invalid")
	admin.SetRandomPassword()
	if err := s.a.Save(admin); err != nil {
		t.Fatal(err)
	}
	token, err := admin.NewAuthToken()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"workspaces", "workspace_members", "workspace_roles", "workspace_member_roles", "workspace_invitations", "channels", "channel_members", "topics", "messages"} {
		req := httptest.NewRequest("GET", "/api/collections/"+name+"/records", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.h.ServeHTTP(w, req)
		if w.Code != 200 || strings.Contains(w.Body.String(), "token_hash") {
			t.Fatalf("unexpected dashboard response for %s, status %d", name, w.Code)
		}
	}
}

func TestNativeHistoryCursor(t *testing.T) {
	s := setup(t)
	owner := s.user("owner")
	ws := s.workspace(owner, "home")
	ch := s.call(owner, "GET", ws+"/channels", "", 200).([]any)[0].(object)["id"].(string)
	path := ws + "/channels/" + ch + "/messages"
	for _, body := range []string{`{"content":"first"}`, `{"content":"second"}`} {
		s.call(owner, "POST", path, body, 201)
	}
	all := s.call(owner, "GET", path, "", 200).([]any)
	if len(all) != 2 {
		t.Fatal("missing messages")
	}
	page := s.call(owner, "GET", path+"?before="+all[1].(object)["id"].(string), "", 200).([]any)
	if len(page) != 1 || page[0].(object)["id"] != all[0].(object)["id"] {
		t.Fatal("wrong cursor boundary")
	}
	s.call(owner, "GET", path+"?before=1", "", 404)
}
func TestNativeUniqueNames(t *testing.T) {
	s := setup(t)
	owner := s.user("owner")
	ws := s.workspace(owner, "home")
	s.call(owner, "POST", "/workspaces", `{"name":"Other","slug":"home"}`, 409)
	s.call(owner, "POST", ws+"/channels", `{"name":"general"}`, 409)
}
