package chat

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

var grants = []string{"messages.send"}

type actor struct{}

func (actor) can(key string) bool                                  { return true }
func scope(key string)                                             {}
func fail(status int, message string)                              {}
func createRecord(a any, collection string, fields map[string]any) {}
func now() string                                                  { return types.NowDateTime().String() }

func example(a actor, err error, r *core.Record, key string) {
	const invalid = 499 + 1
	fail(invalid, "error") // want "PC001"
	fail(400, err.Error()) // want "PC002"
	fail(422, "invalid")
	scope("messages.send")
	scope("@owner")
	scope("")
	scope(key)
	scope("messages.sned")        // want "PC003"
	a.can("unknown")              // want "PC003"
	r.Set("sender.nickname", key) // want "PC004"
	r.Set("sender", key)
	createRecord(nil, "messages", map[string]any{"sender_id": key, "contnet": key}) // want "PC004"
}
