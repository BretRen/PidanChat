package migrations

import (
	_ "embed"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

//go:embed schema.sql
var schema string

func init() {
	m.Register(func(app core.App) error {
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		users.DeleteRule = nil
		users.ListRule = nil
		users.Fields.GetByName("name").(*core.TextField).Max = 64
		users.Fields.GetByName("name").(*core.TextField).Required = true
		users.Fields.GetByName("password").(*core.PasswordField).Min = 8
		users.Fields.GetByName("password").(*core.PasswordField).Max = 32
		users.VerificationTemplate.Body = `<p>Verify your PidanChat email <a href="{APP_URL}/verify-email?token={TOKEN}">Verify email</a></p>`
		users.ResetPasswordTemplate.Body = `<p><a href="{APP_URL}/reset-password?token={TOKEN}">Reset your PidanChat password</a></p>`
		if err = app.Save(users); err != nil {
			return err
		}
		settings := app.Settings()
		settings.Meta.AppName = "PidanChat"
		settings.RateLimits.Enabled = true
		if err = app.Save(settings); err != nil {
			return err
		}
		_, err = app.DB().NewQuery(schema).Execute()
		return err
	}, nil)
}
