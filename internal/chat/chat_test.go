package chat

import (
	"encoding/json"
	"fmt"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"net/http"
	"net/http/httptest"
	_ "pdnode.com/x/pidanchat/migrations"
	"strings"
	"testing"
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
