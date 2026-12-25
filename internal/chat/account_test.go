package chat

import (
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccountLifecycle(t *testing.T) {
	s := setup(t)
	call := func(path string, payload object, status int) map[string]any {
		t.Helper()
		data, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("POST", "/api/collections/users/"+path, strings.NewReader(string(data)))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.h.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s returned %d", path, w.Code)
		}
		var out map[string]any
		if status != 204 {
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	email := "account@example.invalid"
	password := rand.Text()
	call("records", object{"name": "Demo", "email": "Account@Example.INVALID", "password": password, "passwordConfirm": password}, 200)
	call("records", object{"name": "Duplicate", "email": email, "password": password, "passwordConfirm": password}, 400)
	login := call("auth-with-password", object{"identity": email, "password": password}, 200)
	u, err := s.a.FindAuthRecordByEmail("users", email)
	if err != nil {
		t.Fatal(err)
	}
	if u.Verified() {
		t.Fatal("unexpected activation")
	}
	s.call(u, "POST", "/workspaces", `{"name":"Test","slug":"demo"}`, 403)
	verification, err := u.NewVerificationToken()
	if err != nil {
		t.Fatal(err)
	}
	call("confirm-verification", object{"token": verification}, 204)
	u, err = s.a.FindAuthRecordByEmail("users", email)
	if err != nil || !u.Verified() {
		t.Fatal("activation failed")
	}
	reset, err := u.NewPasswordResetToken()
	if err != nil {
		t.Fatal(err)
	}
	pass := rand.Text()
	change := object{"token": reset, "password": pass, "passwordConfirm": pass}
	call("confirm-password-reset", change, 204)
	call("confirm-password-reset", change, 400)
	req := httptest.NewRequest("GET", "/api/v1/workspaces", nil)
	req.Header.Set("Authorization", "Bearer "+login["token"].(string))
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatal("old session survived reset")
	}
	u, err = s.a.FindAuthRecordByEmail("users", email)
	if err != nil {
		t.Fatal(err)
	}
	changeEmail, err := u.NewEmailChangeToken("Changed@Example.INVALID")
	if err != nil {
		t.Fatal(err)
	}
	call("confirm-email-change", object{"token": changeEmail, "password": pass}, 204)
	call("auth-with-password", object{"identity": "changed@example.invalid", "password": pass}, 200)
}
