package chat

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"strings"
)

// PocketBase handles collection rules. Custom topics also require a scoped membership.
func Hooks(a app) {
	a.OnRealtimeSubscribeRequest().BindFunc(func(e *core.RealtimeSubscribeRequestEvent) error {
		for _, topic := range e.Subscriptions {
			channel, custom := strings.CutPrefix(topic, "chat/")
			if !custom {
				continue
			}
			if e.Auth == nil || e.Auth.Collection().Name != "users" || !e.Auth.Verified() {
				return fail(403, "Access denied")
			}
			if !subscriber(e.App, channel, e.Auth.Id) {
				return missing()
			}
		}
		return e.Next()
	})
}

func subscriber(a app, c, user string) bool {
	var one int
	return row(a, `SELECT 1 FROM channels c JOIN workspace_members m ON c.workspace_id=m.workspace_id
 WHERE c.id={:c} AND c.is_private=0 AND m.user_id={:u} AND m.status=1`, params{"c": c, "u": user}, &one) == nil
}
