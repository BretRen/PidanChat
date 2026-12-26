package chat

import (
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func Hooks(a app) {
	a.OnRecordValidate("users").BindFunc(func(e *core.RecordEvent) error {
		e.Record.SetEmail(strings.ToLower(strings.TrimSpace(e.Record.Email())))
		return e.Next()
	})

	a.OnRecordEnrich("workspace_invitations").BindFunc(func(e *core.RecordEnrichEvent) error {
		err := e.Next()
		e.Record.Hide("token_hash")
		return err
	})
}
