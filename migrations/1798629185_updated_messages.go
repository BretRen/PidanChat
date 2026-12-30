package migrations

import (
	"encoding/json/v2"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("pbc_2605467279")
		if err != nil {
			return err
		}

		// update collection data
		if err := json.Unmarshal([]byte(`{
			"listRule": "@request.auth.id != '' &&\n@request.auth.verified = true &&\n\n@collection.workspace_members:actor.user_id ?= @request.auth.id &&\n@collection.workspace_members:actor.status ?= 1 &&\n@collection.workspace_members:actor.workspace_id ?= channel_id.workspace_id &&\n\n(\n    channel_id.is_private = false ||\n    channel_id.channel_members_via_channel_id.user_id ?= @request.auth.id\n) &&\n\ntopic_id = ''",
			"viewRule": "@request.auth.id != '' &&\n@request.auth.verified = true &&\n\n@collection.workspace_members:actor.user_id ?= @request.auth.id &&\n@collection.workspace_members:actor.status ?= 1 &&\n@collection.workspace_members:actor.workspace_id ?= channel_id.workspace_id &&\n\n(\n    channel_id.is_private = false ||\n    channel_id.channel_members_via_channel_id.user_id ?= @request.auth.id\n) &&\n\ntopic_id = ''"
		}`), &collection); err != nil {
			return err
		}

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("pbc_2605467279")
		if err != nil {
			return err
		}

		// update collection data
		if err := json.Unmarshal([]byte(`{
			"listRule": "@request.auth.id != '' && @request.auth.verified = true && @collection.workspace_members:actor.user_id ?= @request.auth.id && @collection.workspace_members:actor.status ?= 1 && @collection.workspace_members:actor.workspace_id ?= channel_id.workspace_id && channel_id.is_private = false && topic_id = ''",
			"viewRule": "@request.auth.id != '' && @request.auth.verified = true && @collection.workspace_members:actor.user_id ?= @request.auth.id && @collection.workspace_members:actor.status ?= 1 && @collection.workspace_members:actor.workspace_id ?= channel_id.workspace_id && channel_id.is_private = false && topic_id = ''"
		}`), &collection); err != nil {
			return err
		}

		return app.Save(collection)
	})
}
