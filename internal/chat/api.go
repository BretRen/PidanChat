package chat

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
)

type event = core.RequestEvent
type app = core.App
type params = dbx.Params
type object = map[string]any

func id() string { var b [18]byte; rand.Read(b[:]); return base64.RawURLEncoding.EncodeToString(b[:]) }

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func fail(status int, msg string) error { return router.NewApiError(status, msg, nil) }

func missing() error { return fail(404, "Workspace or resource not found") }

func ok(e *event, code int, data any) error { return e.JSON(code, object{"data": data}) }

func exec(a app, q string, p params) error {
	_, err := a.DB().NewQuery(q).Bind(p).Execute()
	return err
}

func row(a app, q string, p params, out ...any) error { return a.DB().NewQuery(q).Bind(p).Row(out...) }

func found(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return missing()
	}
	return err
}

func valid(s string, low, high int) bool {
	n := utf8.RuneCountInString(s)
	return n >= low && n <= high
}

func initials(s string) string {
	words := strings.Fields(s)
	var out []rune
	for _, word := range words {
		out = append(out, []rune(word)[0])
		if len(out) == 2 {
			break
		}
	}
	return strings.ToUpper(string(out))
}

func body(e *event, dst any) error {
	if err := json.NewDecoder(http.MaxBytesReader(e.Response, e.Request.Body, 65536)).Decode(dst); err != nil {
		return fail(422, "Invalid JSON body")
	}
	return nil
}

func Register(r *router.Router[*event]) {
	g := r.Group("/api/v1").Bind(apis.RequireAuth("users"))
	g.GET("/account/profile", profile)
	g.POST("/account/logout", logout)
	g.GET("/workspaces", list)
	g.POST("/workspaces", create).BindFunc(verified)
	g.POST("/invitations/{token}/accept", accept).BindFunc(verified).Unbind(apis.DefaultActivityLoggerMiddlewareId)
	w := g.Group("/workspaces/{ws}")
	w.GET("", scope("", show))
	w.PATCH("", scope("workspace.update", rename))
	w.DELETE("", scope(ownerOnly, destroy))
	w.GET("/roles", scope("", roles))
	w.POST("/roles", scope(ownerOnly, saveRole))
	w.PATCH("/roles/{role}", scope(ownerOnly, saveRole))
	w.DELETE("/roles/{role}", scope(ownerOnly, deleteRole))
	w.GET("/members", scope("", members))
	w.DELETE("/members/{member}", scope("members.remove", remove))
	w.PUT("/members/{member}/roles/{role}", scope(ownerOnly, assign))
	w.DELETE("/members/{member}/roles/{role}", scope(ownerOnly, assign))
	w.POST("/invitations", scope("members.invite", invite))
	w.GET("/invitations", scope("members.invite", pending))
	w.DELETE("/invitations/{invitation}", scope("members.invite", revoke))
	w.GET("/channels", scope("", channels))
	w.POST("/channels", scope("channels.manage", newChannel))
	w.GET("/channels/{channel}/messages", scope("", history)).BindFunc(verified)
	w.POST("/channels/{channel}/messages", scope("messages.send", post))
}

func verified(e *event) error {
	if e.Auth == nil || !e.Auth.Verified() {
		return fail(403, "Verify your email first")
	}
	return e.Next()
}

func profile(e *event) error {
	u := e.Auth
	var pending any
	if !u.Verified() {
		pending = u.Email()
	}
	return ok(e, 200, object{"id": u.Id, "nickname": u.GetString("name"), "initials": initials(u.GetString("name")), "email": u.Email(), "unverifiedEmail": pending, "createdAt": u.GetString("created"), "updatedAt": u.GetString("updated")})
}

func logout(e *event) error {
	// PocketBase auth tokens share a per-account signing key.
	e.Auth.RefreshTokenKey()
	if err := e.App.Save(e.Auth); err != nil {
		return err
	}
	return e.NoContent(204)
}
