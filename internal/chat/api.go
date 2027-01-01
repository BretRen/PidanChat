package chat

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"ganigeorgiev.com/pocketbase/dbx"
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

func ok(e *event, code int, data any) error { return e.JSON(code, object{"data": data}) }

func exec(a app, q string, p params) error {
	_, err := a.DB().NewQuery(q).Bind(p).Execute()
	return err
}

func row(a app, q string, p params, out ...any) error { return a.DB().NewQuery(q).Bind(p).Row(out...) }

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
	g := r.Group("/api/v1").
		BindFunc(handleErrors).
		Bind(apis.RequireAuth("users"))

	// Account
	account := g.Group("/account")
	account.POST("/logout", logout)

	// Invitations (global)
	g.POST("/invitations/{token}/accept", accept).
		BindFunc(verified).
		Unbind(apis.DefaultActivityLoggerMiddlewareId)

	// Workspaces
	workspaces := g.Group("/workspaces")
	workspaces.GET("", list)
	workspaces.POST("", create).BindFunc(verified)

	// Workspace
	w := workspaces.Group("/{ws}")
	w.GET("", scope("", show))
	w.PATCH("", scope("workspace.update", rename))
	w.DELETE("", scope(ownerOnly, destroy))

	// Workspace roles
	roles := w.Group("/roles")
	roles.GET("", scope("", listRoles))
	roles.POST("", scope(ownerOnly, saveRole))
	roles.PATCH("/{role}", scope(ownerOnly, saveRole))
	roles.DELETE("/{role}", scope(ownerOnly, deleteRole))

	// Workspace members
	members := w.Group("/members")
	members.GET("", scope("", listMembers))
	members.DELETE("/me", scope("", leaveWorkspace))

	member := members.Group("/{member}")
	member.DELETE("", scope("members.remove", remove))

	// Workspace member roles
	memberRoles := member.Group("/roles")
	memberRoles.PUT("/{role}", scope(ownerOnly, assign))
	memberRoles.DELETE("/{role}", scope(ownerOnly, assign))

	// Workspace invitations
	invitations := w.Group("/invitations")
	invitations.POST("", scope("members.invite", invite))
	invitations.GET("", scope("members.invite", pending))
	invitations.DELETE("/{invitation}", scope("members.invite", revoke))

	// Workspace channels
	channels := w.Group("/channels")
	channels.GET("", scope("", listChannels))
	channels.POST("", scope("", newChannel))
	channels.POST("/read-all", scope("", markAllRead))

	// Channel
	channel := channels.Group("/{channel}")
	channel.PATCH("", scope("", updateChannel))
	channel.DELETE("", scope("", deleteChannel))
	channel.POST("/read", scope("", markRead))
	channel.POST("/unread", scope("", markUnread))

	// Channel membership
	channel.PUT("/membership", scope("", joinChannel))
	channel.DELETE("/membership", scope("", leaveChannel))

	// Channel members
	channel.GET("/members", scope("", listChannelMembers))
	channel.POST("/members", scope("", addChannelMembership))
	channel.DELETE("/members/{member}", scope("", deleteChannelMembership))
	channel.PATCH("/members/{member}", scope("", updateChannelMemberRole))

	// Channel messages
	messages := channel.Group("/messages")
	messages.GET("", scope("", history)).BindFunc(verified)
	messages.POST("", scope("messages.send", post))
	messages.PATCH("/{message}", scope("messages.send", editMessage))
	messages.DELETE("/{message}", scope("", deleteMessage))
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
