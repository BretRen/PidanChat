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

	a.OnRecordEnrich("messages").BindFunc(func(e *core.RecordEnrichEvent) error {
		if err := e.Next(); err != nil {
			return err
		}
		if e.Record.GetString("deleted_at") != "" {
			e.Record.Set("content", deletedMessageContent)
		}

		senderId := e.Record.GetString("sender_id")
		// TODO: Optimize performance
		sender, err := e.App.FindRecordById("users", senderId)
		if err != nil {
			return err
		}
		name := sender.GetString("name")
		e.Record.WithCustomData(true)
		e.Record.Set("sender", object{
			"id":       sender.Id,
			"nickname": name,
			"initials": initials(name),
		})
		return nil
	})

	a.OnRecordEnrich("workspace_invitations").BindFunc(func(e *core.RecordEnrichEvent) error {
		err := e.Next()
		e.Record.Hide("token_hash")
		return err
	})
}
