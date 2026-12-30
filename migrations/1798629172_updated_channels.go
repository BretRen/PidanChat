package migrations

import (
	"encoding/json/v2"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("pbc_3009067695")
		if err != nil {
			return err
		}

		// update collection data
		if err := json.Unmarshal([]byte(`{
			"listRule": "@request.auth.id != '' &&\n@request.auth.verified = true &&\n\n@collection.workspace_members:actor.user_id ?= @request.auth.id &&\n@collection.workspace_members:actor.status ?= 1 &&\n@collection.workspace_members:actor.workspace_id ?= workspace_id &&\n\n(\n    is_private = false ||\n    channel_members_via_channel_id.user_id ?= @request.auth.id\n)",
			"viewRule": "@request.auth.id != '' &&\n@request.auth.verified = true &&\n\n@collection.workspace_members:actor.user_id ?= @request.auth.id &&\n@collection.workspace_members:actor.status ?= 1 &&\n@collection.workspace_members:actor.workspace_id ?= workspace_id &&\n\n(\n    is_private = false ||\n    channel_members_via_channel_id.user_id ?= @request.auth.id\n)"
		}`), &collection); err != nil {
			return err
		}

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("pbc_3009067695")
		if err != nil {
			return err
		}

		// update collection data
		if err := json.Unmarshal([]byte(`{
			"listRule": "@request.auth.id != '' && @request.auth.verified = true && @collection.workspace_members:actor.user_id ?= @request.auth.id && @collection.workspace_members:actor.status ?= 1 && @collection.workspace_members:actor.workspace_id ?= workspace_id && is_private = false",
			"viewRule": "@request.auth.id != '' && @request.auth.verified = true && @collection.workspace_members:actor.user_id ?= @request.auth.id && @collection.workspace_members:actor.status ?= 1 && @collection.workspace_members:actor.workspace_id ?= workspace_id && is_private = false"
		}`), &collection); err != nil {
			return err
		}

		return app.Save(collection)
	})
}
