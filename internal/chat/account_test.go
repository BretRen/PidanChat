package chat

import (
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
	password := id()
	call("records", object{"name": "Demo", "email": email, "password": password, "passwordConfirm": password}, 200)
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
	pass := id()
	change := object{"token": reset, "password": pass, "passwordConfirm": pass}
	call("confirm-password-reset", change, 204)
	call("confirm-password-reset", change, 400)
	req := httptest.NewRequest("GET", "/api/v1/account/profile", nil)
	req.Header.Set("Authorization", "Bearer "+login["token"].(string))
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatal("old session survived reset")
	}
}
