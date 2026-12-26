package chat

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"ganigeorgiev.com/pocketbase/dbx"
	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// I love these help function because they so helpful

type event = core.RequestEvent
type app = core.App
type params = dbx.Params

// JS: [object object]

type object = map[string]any

func now() string { return types.NowDateTime().String() }

func uniqueConflict(err error) bool {
	var fields validation.Errors
	if !errors.As(err, &fields) {
		return false
	}
	for _, field := range fields {
		var issue validation.Error
		if errors.As(field, &issue) && issue.Code() == "validation_not_unique" {
			return true
		}
	}
	return false
}

func createRecord(a app, collection string, fields object) (*core.Record, error) {
	c, err := a.FindCollectionByNameOrId(collection)
	if err != nil {
		return nil, err
	}
	r := core.NewRecord(c)
	for key, value := range fields {
		r.Set(key, value)
	}
	if err := a.Save(r); err != nil {
		return nil, err
	}
	return r, nil
}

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

func logout(e *event) error {
	// PocketBase auth tokens share a per-account signing key.
	e.Auth.RefreshTokenKey()
	if err := e.App.Save(e.Auth); err != nil {
		return err
	}
	return e.NoContent(204)
}
