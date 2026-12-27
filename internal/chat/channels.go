package chat

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

const defaultChannelName = "general"

type channel struct {
	ID          string  `json:"id" db:"id"`
	Name        string  `json:"name" db:"name"`
	Workspace   string  `json:"workspaceId" db:"workspace_id"`
	Description *string `json:"description" db:"description"`
	Created     string  `json:"createdAt" db:"created_at"`
	Private     bool    `json:"isPrivate" db:"is_private"`
	Joined      bool    `json:"joined" db:"joined"`
}

func channels(a app, e *event, m actor) (result, error) {
	out := []channel{}
	err := a.DB().NewQuery(`
		SELECT c.id, c.name, c.workspace_id, c.description, c.created_at, c.is_private,
		       EXISTS (
		           SELECT 1 FROM channel_members cm
		           WHERE cm.channel_id = c.id AND cm.user_id = {:u}
		       ) AS joined
		FROM channels c
		WHERE c.workspace_id = {:w} AND c.is_private = 0
		ORDER BY c.created_at, c.id
	`).Bind(params{"w": m.ID, "u": e.Auth.Id}).All(&out)
	return result{code: 200, data: out}, err
}

func addChannelMember(a app, channelID, userID string) error {
	_, err := createRecord(a, "channel_members", object{
		"channel_id": channelID,
		"user_id":    userID,
		"joined_at":  now(),
	})
	return err
}

func newChannel(a app, e *event, m actor) (result, error) {
	var b struct{ Name string }
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	name := strings.TrimSpace(b.Name)
	if !valid(name, 1, 80) {
		return result{}, fail(422, "Invalid channel name")
	}
	r, err := createRecord(a, "channels", object{"name": name, "workspace_id": m.ID, "created_by_id": e.Auth.Id})
	if err != nil {
		if uniqueConflict(err) {
			return result{}, fail(409, "Channel already exists")
		}
		return result{}, err
	}
	if err := addChannelMember(a, r.Id, e.Auth.Id); err != nil {
		return result{}, err
	}

	return result{code: 201, data: channel{ID: r.Id, Name: name, Workspace: m.ID, Created: r.GetString("created_at"), Joined: true}}, nil
}

func publicChannel(a app, ws, c string) error {
	var n int
	return found(row(a, "SELECT 1 FROM channels WHERE id={:c} AND workspace_id={:w} AND is_private=0", params{"c": c, "w": ws}, &n))
}

func updateChannel(a app, e *event, m actor) (result, error) {
	var b struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}

	c := e.Request.PathValue("channel")

	record, err := a.FindFirstRecordByFilter(
		"channels",
		"id={:c} && workspace_id={:w} && is_private=false",
		params{
			"c": c,
			"w": m.ID,
		},
	)
	if err != nil {
		return result{}, found(err)
	}

	if err := body(e, &b); err != nil {
		return result{}, err
	}

	if b.Name == nil && b.Description == nil {
		return result{}, fail(422, "No fields to update")
	}

	if b.Name != nil {
		name := strings.TrimSpace(*b.Name)

		if !valid(name, 1, 80) {
			return result{}, fail(422, "Invalid channel name")
		}

		if record.GetString("name") == defaultChannelName {
			return result{}, fail(422, "You cannot change the name of the default channel.")
		}

		record.Set("name", name)
	}

	if b.Description != nil {
		description := strings.TrimSpace(*b.Description)

		if !valid(description, 0, 2000) {
			return result{}, fail(422, "Invalid description")
		}

		record.Set("description", description)
	}

	if err := a.Save(record); err != nil {
		if uniqueConflict(err) {
			return result{}, fail(409, "Channel already exists")
		}

		return result{}, fmt.Errorf("update channel %s: %w", c, err)
	}

	return result{code: 204}, nil
}

func deleteChannel(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")

	record, err := a.FindFirstRecordByFilter(
		"channels",
		"id={:c} && workspace_id={:w} && is_private=false",
		params{
			"c": c,
			"w": m.ID,
		},
	)

	if err != nil {
		return result{}, found(err)
	}

	if record.GetString("name") == defaultChannelName {
		return result{}, fail(422, "You cannot delete the default channel.")
	}

	if err = a.Delete(record); err != nil {
		return result{}, err
	}

	return result{code: 204}, nil
}

func joinChannel(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if err := publicChannel(a, m.ID, c); err != nil {
		return result{}, err
	}

	if err := addChannelMember(a, c, e.Auth.Id); err != nil && !uniqueConflict(err) {
		return result{}, err
	}

	return result{code: 204}, nil
}

func leaveChannel(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if err := publicChannel(a, m.ID, c); err != nil {
		return result{}, err
	}

	r, err := a.FindFirstRecordByFilter("channel_members", "channel_id={:c} && user_id={:u}", params{"c": c, "u": e.Auth.Id})

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return result{code: 204}, nil
		}
		return result{}, err
	}
	return result{code: 204}, a.Delete(r)
}
