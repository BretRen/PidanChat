package migrations

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(a core.App) error {
		users, err := a.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		ids := map[string]string{"users": users.Id}
		text := func(name string) core.Field { return &core.TextField{Name: name, Required: true, Max: 4000} }
		rel := func(name, target string) core.Field {
			return &core.RelationField{Name: name, CollectionId: ids[target], Required: true, MaxSelect: 1, CascadeDelete: target != "users"}
		}
		ws := func() core.Field { return rel("workspace_id", "workspaces") }
		channel := func() core.Field { return rel("channel_id", "channels") }
		creator := func() core.Field { return rel("created_by_id", "users") }
		created := func() core.Field { return &core.AutodateField{Name: "created_at", OnCreate: true} }
		date := func(name string) core.Field { return &core.DateField{Name: name} }
		add := func(name string, fields ...core.Field) error {
			c := core.NewBaseCollection(name)
			c.Fields.Add(fields...)
			switch name {
			case "workspaces":
				c.AddIndex("workspace_slug", true, "slug", "")
			case "workspace_members":
				c.AddIndex("workspace_user", true, "workspace_id,user_id", "")
				c.AddIndex("memberships_by_user", false, "user_id,status", "")
			case "workspace_roles":
				c.AddIndex("workspace_role_key", true, "workspace_id,key", "")
			case "workspace_member_roles":
				c.AddIndex("assignment", true, "membership_id,role_id", "")
				c.AddIndex("assignments_by_role", false, "role_id", "")
			case "workspace_invitations":
				c.AddIndex("invitation_digest", true, "token_hash", "")
				c.AddIndex("invitations_by_creator", false, "created_by,created_at", "")
			case "channels":
				c.AddIndex("channel_name", true, "workspace_id,name", "")
			case "channel_members":
				c.AddIndex("channel_user", true, "channel_id,user_id", "")
			case "topics":
				c.AddIndex("channel_topics", false, "channel_id", "")
			case "messages":
				c.AddIndex("message_history", false, "channel_id,topic_id,created_at,id", "")
			}
			if err := a.Save(c); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			ids[name] = c.Id
			return nil
		}
		if err := add("workspaces", text("name"), text("slug"), rel("owner_id", "users"), created()); err != nil {
			return err
		}
		if err := add("workspace_members", ws(), rel("user_id", "users"), &core.NumberField{Name: "status", OnlyInt: true, Required: true}, &core.DateField{Name: "joined_at", Required: true}); err != nil {
			return err
		}
		if err := add("workspace_roles", ws(), text("key"), text("name"), &core.JSONField{Name: "permissions"}, &core.BoolField{Name: "is_system"}); err != nil {
			return err
		}
		if err := add("workspace_member_roles", ws(), rel("membership_id", "workspace_members"), rel("role_id", "workspace_roles")); err != nil {
			return err
		}
		if err := add("workspace_invitations", ws(), rel("created_by", "workspace_members"), &core.EmailField{Name: "email", Required: true}, &core.TextField{Name: "token_hash", Hidden: true, Required: true}, &core.DateField{Name: "expires_at", Required: true}, created(), date("accepted_at"), date("revoked_at")); err != nil {
			return err
		}
		if err := add("channels", ws(), text("name"), &core.TextField{Name: "description"}, &core.BoolField{Name: "is_private"}, creator(), created()); err != nil {
			return err
		}
		if err := add("channel_members", channel(), rel("user_id", "users"), &core.DateField{Name: "joined_at", Required: true}); err != nil {
			return err
		}
		if err := add("topics", channel(), text("title"), creator(), &core.BoolField{Name: "is_archived"}, created()); err != nil {
			return err
		}
		if err := add("messages", channel(), &core.RelationField{Name: "topic_id", CollectionId: ids["topics"], MaxSelect: 1, CascadeDelete: true}, rel("sender_id", "users"), text("content"), created()); err != nil {
			return err
		}

		// A single alias binds all three predicates to the same membership.
		const active = "@request.auth.id != '' && @request.auth.verified = true && @collection.workspace_members:actor.user_id ?= @request.auth.id && @collection.workspace_members:actor.status ?= 1 && @collection.workspace_members:actor.workspace_id ?= "
		for name, scope := range map[string]string{
			"workspaces":             "id",
			"workspace_members":      "workspace_id && status = 1",
			"workspace_roles":        "workspace_id",
			"workspace_member_roles": "workspace_id && membership_id.status = 1",
			"channels":               "workspace_id && is_private = false",
			"messages":               "channel_id.workspace_id && channel_id.is_private = false && topic_id = ''",
		} {
			c, err := a.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			rule := active + scope
			c.ListRule = &rule
			c.ViewRule = &rule
			if err := a.Save(c); err != nil {
				return fmt.Errorf("%s rules: %w", name, err)
			}
		}
		return nil
	}, nil)
}
