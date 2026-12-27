package chat

import (
	"fmt"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
)

type channel struct {
	ID          string  `json:"id" db:"id"`
	Name        string  `json:"name" db:"name"`
	Workspace   string  `json:"workspaceId" db:"workspace_id"`
	Description *string `json:"description" db:"description"`
	Created     string  `json:"createdAt" db:"created_at"`
	Private     bool    `json:"isPrivate" db:"is_private"`
}

func channels(a app, _ *event, m actor) (result, error) {
	out := []channel{}
	err := a.DB().NewQuery("SELECT id,name,workspace_id,description,created_at,is_private FROM channels WHERE workspace_id={:w} AND is_private=0 ORDER BY created_at,id").Bind(params{"w": m.ID}).All(&out)
	return result{code: 200, data: out}, err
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
	return result{code: 201, data: channel{ID: r.Id, Name: name, Workspace: m.ID, Created: r.GetString("created_at")}}, nil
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

	description := record.GetString("description")

	return result{
		code: 200,
		data: channel{
			ID:          record.Id,
			Name:        record.GetString("name"),
			Workspace:   m.ID,
			Description: &description,
			Created:     record.GetString("created_at"),
			Private:     record.GetBool("is_private"),
		},
	}, nil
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

	count, err := a.CountRecords(
		"channels",
		dbx.HashExp{
			"workspace_id": m.ID,
			"is_private":   false,
		},
	)

	if err != nil {
		return result{}, err
	}

	if count <= 1 {
		return result{}, fail(400, "You cannot delete the last public channel.")
	}

	if err = a.Delete(record); err != nil {
		return result{}, err
	}

	return result{code: 204}, nil
}
