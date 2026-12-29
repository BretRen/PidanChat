package chat

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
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

func listChannels(a app, e *event, m actor) (result, error) {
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
	`).Bind(params{"w": m.Workspace.ID, "u": e.Auth.Id}).All(&out)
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
	r, err := createRecord(a, "channels", object{"name": name, "workspace_id": m.Workspace.ID, "created_by_id": e.Auth.Id})
	if err != nil {
		if uniqueConflict(err) {
			return result{}, fail(409, "Channel already exists")
		}
		return result{}, err
	}
	if err := addChannelMember(a, r.Id, e.Auth.Id); err != nil {
		return result{}, err
	}

	return result{code: 201, data: channel{ID: r.Id, Name: name, Workspace: m.Workspace.ID, Created: r.GetString("created_at"), Joined: true}}, nil
}

func publicChannel(a app, workspaceID, channelID string) (*core.Record, error) {
	record, err := a.FindFirstRecordByFilter(
		"channels",
		"id={:c} && workspace_id={:w} && is_private=false",
		params{"c": channelID, "w": workspaceID},
	)
	return record, found(err)
}

func updateChannel(a app, e *event, m actor) (result, error) {
	var b struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}

	c := e.Request.PathValue("channel")

	record, err := publicChannel(a, m.Workspace.ID, c)
	if err != nil {
		return result{}, err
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

	record, err := publicChannel(a, m.Workspace.ID, c)
	if err != nil {
		return result{}, err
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
	if _, err := publicChannel(a, m.Workspace.ID, c); err != nil {
		return result{}, err
	}

	if err := addChannelMember(a, c, e.Auth.Id); err != nil && !uniqueConflict(err) {
		return result{}, err
	}

	return result{code: 204}, nil
}

func leaveChannel(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if _, err := publicChannel(a, m.Workspace.ID, c); err != nil {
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

func listChannelMembers(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if _, err := publicChannel(a, m.Workspace.ID, c); err != nil {
		return result{}, err
	}

	offset := 0

	if raw := e.Request.URL.Query().Get("offset"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 {
			return result{}, fail(422, "Offset must be a non-negative integer.")
		}

		offset = value
	}

	type channelMember struct {
		ID       string `json:"id" db:"id"`
		UserID   string `json:"userId" db:"user_id"`
		Nickname string `json:"nickname" db:"name"`
		Initials string `json:"initials" db:"-"`
		JoinedAt string `json:"joinedAt" db:"joined_at"`
	}

	members := []channelMember{}

	err := a.DB().NewQuery(`
    SELECT cm.id, cm.user_id, u.name, cm.joined_at
    FROM channel_members cm
    JOIN users u ON u.id = cm.user_id
    WHERE cm.channel_id = {:c}
    ORDER BY cm.joined_at DESC, cm.id DESC
    LIMIT 50 OFFSET {:offset}
`).Bind(params{
		"c":      c,
		"offset": offset,
	}).All(&members)

	if err != nil {
		return result{}, err
	}

	for i := range members {
		members[i].Initials = initials(members[i].Nickname)
	}

	return result{code: 200, data: members}, nil
}

func addChannelMembership(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if _, err := publicChannel(a, m.Workspace.ID, c); err != nil {
		return result{}, err
	}

	var b struct {
		UserID string `json:"userId"`
	}

	if err := body(e, &b); err != nil {
		return result{}, err
	}

	if b.UserID == "" {
		return result{}, fail(422, "User ID is required.")
	}

	if _, err := resolve(a, m.Workspace.ID, b.UserID); err != nil {
		return result{}, err
	}

	if err := addChannelMember(a, c, b.UserID); err != nil {
		if uniqueConflict(err) {
			return result{}, fail(409, "User is already a channel member.")
		}

		return result{}, err
	}

	return result{code: 204}, nil //wait, use 204 or 201? anyway
}

func deleteChannelMembership(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if _, err := publicChannel(a, m.Workspace.ID, c); err != nil {
		return result{}, err
	}

	record, err := a.FindFirstRecordByFilter(
		"channel_members",
		"channel_id={:c} && id={:m}",
		params{
			"c": c,
			"m": e.Request.PathValue("member"),
		},
	)

	if err != nil {
		return result{}, found(err)
	}

	uid := record.GetString("user_id")

	target, err := resolve(a, m.Workspace.ID, uid)
	if err != nil {
		return result{}, err
	}

	if uid == m.Workspace.OwnerID ||
		uid == e.Auth.Id ||
		(!m.isOwner() && target.Membership.Role == "admin") {
		return result{}, fail(403, "Protected member")
	}

	return result{code: 204}, a.Delete(record)
}
