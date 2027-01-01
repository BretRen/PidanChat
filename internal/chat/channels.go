package chat

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const defaultChannelName = "general"
const (
	channelRoleMember  = "member"
	channelRoleManager = "manager"
)

type channel struct {
	ID            string  `json:"id" db:"id"`
	Name          string  `json:"name" db:"name"`
	Workspace     string  `json:"workspaceId" db:"workspace_id"`
	Description   *string `json:"description" db:"description"`
	Created       string  `json:"createdAt" db:"created_at"`
	Private       bool    `json:"isPrivate" db:"is_private"`
	Joined        bool    `json:"joined" db:"joined"`
	MyRole        *string `json:"myRole" db:"my_role"`
	UnreadCount   int64   `json:"unreadCount" db:"unread_count"`
	FirstUnreadID *string `json:"firstUnreadId" db:"first_unread_id"`
	LastReadID    string  `json:"lastReadId" db:"last_read_id"`
	JoinedAt      string  `json:"joinedAt" db:"joined_at"`
}

func isChannelManager(a app, channelID, userID string) (bool, error) {
	count, err := a.CountRecords(
		"channel_members",
		dbx.HashExp{
			"channel_id": channelID,
			"user_id":    userID,
			"role":       channelRoleManager,
		},
	)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func canManageChannel(
	a app,
	m actor,
	channel *core.Record,
	userID string,
	publicPermission string,
) (bool, error) {
	permission := publicPermission
	if channel.GetBool("is_private") {
		permission = "channels.private.manage"
	}

	if m.can(permission) {
		return true, nil
	}

	return isChannelManager(a, channel.Id, userID)
}

func listChannels(a app, e *event, m actor) (result, error) {
	out := []channel{}
	canManagePrivate := m.can("channels.private.manage")
	// Count and divider must use the same visibility and cursor rules.
	const unread = ` FROM messages x
		WHERE x.channel_id = c.id AND x.topic_id = ''
		  AND x.deleted_at = '' AND x.sender_id != cm.user_id
		  AND x.created_at >= cm.joined_at
		  AND (x.created_at, x.id) > (
		      COALESCE(NULLIF(cm.last_read_message_at, ''), cm.joined_at),
		      COALESCE(cm.last_read_id, '')
		  )`

	q := a.DB().
		Select(
			"c.id",
			"c.name",
			"c.workspace_id",
			`(CASE
				WHEN c.is_private = 1 AND cm.id IS NULL
				THEN NULL
				ELSE c.description
			END) AS description`,
			"c.created_at",
			"c.is_private",
			"(cm.id IS NOT NULL) AS joined",
			"cm.role AS my_role",
			`COALESCE(cm.last_read_id, '') AS last_read_id`,
			`COALESCE(cm.joined_at, '') AS joined_at`,
			`CASE WHEN cm.id IS NULL THEN 0 ELSE (SELECT COUNT(*)`+unread+`) END AS unread_count`,
			`CASE WHEN cm.id IS NOT NULL THEN (SELECT x.id`+unread+`
				ORDER BY x.created_at, x.id LIMIT 1) END AS first_unread_id`,
		).
		From("channels c").
		LeftJoin("channel_members cm", dbx.NewExp(
			"cm.channel_id = c.id AND cm.user_id = {:u}",
			params{"u": e.Auth.Id},
		)).
		Where(dbx.HashExp{
			"c.workspace_id": m.Workspace.ID,
		})

	if !canManagePrivate {
		q.AndWhere(dbx.Or(
			dbx.HashExp{"c.is_private": false},
			dbx.NewExp("cm.id IS NOT NULL"),
		))
	}

	err := q.
		OrderBy("c.created_at", "c.id").
		All(&out)

	return result{code: 200, data: out}, err
}

func addChannelMember(a app, channelID, userID, role string) error {
	_, err := createRecord(a, "channel_members", object{
		"channel_id": channelID,
		"user_id":    userID,
		"joined_at":  now(),
		"role":       role,
	})
	return err
}

func newChannel(a app, e *event, m actor) (result, error) {
	var b struct {
		Name      string
		IsPrivate bool
	}
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	name := strings.TrimSpace(b.Name)
	if !valid(name, 1, 80) {
		return result{}, fail(422, "Invalid channel name")
	}

	// kind of confuse but yea
	if (!b.IsPrivate && !m.can("channels.manage")) || (b.IsPrivate && !m.can("channels.private.create")) {
		return result{}, fail(403, "You don't have permission to create this channel")
	}

	r, err := createRecord(a, "channels", object{"name": name, "workspace_id": m.Workspace.ID, "created_by_id": e.Auth.Id, "is_private": b.IsPrivate})
	if err != nil {
		if uniqueConflict(err) {
			return result{}, fail(409, "Channel already exists")
		}
		return result{}, err
	}
	if err := addChannelMember(a, r.Id, e.Auth.Id, channelRoleManager); err != nil {
		return result{}, err
	}

	role := channelRoleManager
	return result{code: 201, data: channel{
		ID:        r.Id,
		Name:      name,
		Workspace: m.Workspace.ID,
		Created:   r.GetString("created_at"),
		Joined:    true,
		Private:   b.IsPrivate,
		MyRole:    &role,
	}}, nil
}

// findChannel returns a channel within the specified workspace.
func findChannel(a app, workspaceID, channelID string) (*core.Record, error) {
	record, err := a.FindFirstRecordByFilter(
		"channels",
		"id={:c} && workspace_id={:w}",
		params{"c": channelID, "w": workspaceID},
	)
	return record, found(err)
}

// Actually, I even don't know type can combine like below

// accessibleChannel returns a channel if the user can access it. It does not verify whether the user is a member of the workspace.
func accessibleChannel(a app, workspaceID, channelID, userID string) (*core.Record, error) {
	channel, err := findChannel(a, workspaceID, channelID)
	if err != nil {
		return nil, err
	}

	if !channel.GetBool("is_private") {
		return channel, nil
	}

	if _, err := a.FindFirstRecordByFilter(
		"channel_members",
		"channel_id={:c} && user_id={:u}",
		params{"c": channelID, "u": userID},
	); err != nil {
		return nil, found(err)
	}

	return channel, nil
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

	record, err := accessibleChannel(a, m.Workspace.ID, c, e.Auth.Id)
	if err != nil {
		return result{}, err
	}

	allowed, err := canManageChannel(a, m, record, e.Auth.Id, "channels.manage")
	if err != nil {
		return result{}, err
	}
	if !allowed {
		return result{}, fail(403, "You don't have permission to update this channel")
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

	record, err := findChannel(a, m.Workspace.ID, c)
	if err != nil {
		return result{}, err
	}

	isPrivate := record.GetBool("is_private")
	if isPrivate {
		if !m.can("channels.private.manage") {
			return result{}, missing()
		}
	} else if !m.can("channels.manage") {
		return result{}, fail(403, "You don't have permission to delete this channel")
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

	if err := addChannelMember(a, c, e.Auth.Id, channelRoleMember); err != nil && !uniqueConflict(err) {
		return result{}, err
	}

	return result{code: 204}, nil
}

func leaveChannel(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if _, err := accessibleChannel(a, m.Workspace.ID, c, e.Auth.Id); err != nil {
		return result{}, err
	}

	r, err := a.FindFirstRecordByFilter("channel_members", "channel_id={:c} && user_id={:u}", params{"c": c, "u": e.Auth.Id})

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return result{code: 204}, nil
		}
		return result{}, err
	}

	// check if trying leave last CM
	if r.GetString("role") == channelRoleManager {
		count, err := countChannelManagers(a, c)
		if err != nil {
			return result{}, err
		}

		if count <= 1 {
			return result{}, fail(409, "Assign another channel manager before leaving.") // this "managership" weird word is even exist!
		}
	}

	return result{code: 204}, a.Delete(r)
}

func listChannelMembers(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if _, err := accessibleChannel(a, m.Workspace.ID, c, e.Auth.Id); err != nil {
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
		Role     string `json:"role" db:"role"`
	}

	members := []channelMember{}

	err := a.DB().NewQuery(`
	  SELECT cm.id, cm.user_id, u.name, cm.joined_at, cm.role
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
	record, err := accessibleChannel(a, m.Workspace.ID, c, e.Auth.Id)
	if err != nil {
		return result{}, err
	}

	allowed, err := canManageChannel(a, m, record, e.Auth.Id, "channels.members.manage")
	if err != nil {
		return result{}, err
	}
	if !allowed {
		return result{}, fail(403, "You don't have permission to add membership in this channel")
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

	if err := addChannelMember(a, c, b.UserID, channelRoleMember); err != nil {
		if uniqueConflict(err) {
			return result{}, fail(409, "User is already a channel member.")
		}

		return result{}, err
	}

	return result{code: 204}, nil //wait, use 204 or 201? anyway
}

func deleteChannelMembership(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	channel, err := accessibleChannel(a, m.Workspace.ID, c, e.Auth.Id)
	if err != nil {
		return result{}, err
	}

	allowed, err := canManageChannel(a, m, channel, e.Auth.Id, "channels.members.manage")
	if err != nil {
		return result{}, err
	}
	if !allowed {
		return result{}, fail(403, "You don't have permission to delete membership in this channel")
	}

	channelMember, err := a.FindFirstRecordByFilter(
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

	uid := channelMember.GetString("user_id")

	targetMember, err := resolve(a, m.Workspace.ID, uid)
	if err != nil {
		return result{}, err
	}

	if uid == m.Workspace.OwnerID ||
		uid == e.Auth.Id ||
		(!m.isOwner() && targetMember.Membership.Role == "admin") {
		return result{}, fail(403, "Protected member")
	}

	// check if trying remove last CM
	if channelMember.GetString("role") == channelRoleManager {
		count, err := countChannelManagers(a, c)
		if err != nil {
			return result{}, err
		}

		if count <= 1 {
			return result{}, fail(409, "Each channel must have at least one manager")
		}
	}

	return result{code: 204}, a.Delete(channelMember)
}

func updateChannelMemberRole(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	member := e.Request.PathValue("member")

	var b struct {
		Role string `json:"role"`
	}
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	if b.Role != channelRoleMember && b.Role != channelRoleManager {
		return result{}, fail(422, "The role must be member or manager")
	}

	channel, err := accessibleChannel(a, m.Workspace.ID, c, e.Auth.Id)
	if err != nil {
		return result{}, err
	}

	allowed, err := canManageChannel(a, m, channel, e.Auth.Id, "channels.manage")
	if err != nil {
		return result{}, err
	}
	if !allowed {
		return result{}, fail(403, "You don't have permission to update role in this channel")
	}

	targetMember, err := a.FindFirstRecordByFilter(
		"channel_members",
		"channel_id={:c} && id={:m}",
		params{
			"c": c,
			"m": member,
		},
	)
	if err != nil {
		return result{}, found(err)
	}

	// check if trying remove last CM
	if targetMember.GetString("role") == channelRoleManager &&
		b.Role == channelRoleMember {

		count, err := countChannelManagers(a, channel.Id)
		if err != nil {
			return result{}, err
		}

		if count <= 1 {
			return result{}, fail(409, "Each channel must have at least one manager")
		}
	}

	targetMember.Set("role", b.Role)

	return result{code: 204}, a.Save(targetMember)
}

func countChannelManagers(a app, channelID string) (int64, error) {
	return a.CountRecords("channel_members", dbx.HashExp{
		"channel_id": channelID,
		"role":       channelRoleManager,
	})
}

func markRead(a app, e *event, m actor) (result, error) {
	return setReadPosition(a, e, m, false)
}

func markUnread(a app, e *event, m actor) (result, error) {
	return setReadPosition(a, e, m, true)
}

func setReadPosition(a app, e *event, m actor, unread bool) (result, error) {
	c := e.Request.PathValue("channel")

	var b struct {
		MessageID string  `json:"message_id"`
		Expected  *string `json:"expected_read_id"`
	}
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	if b.MessageID == "" {
		return result{}, fail(422, "Message ID is required.")
	}

	if _, err := findChannel(a, m.Workspace.ID, c); err != nil {
		return result{}, err
	}

	channelMember, err := a.FindFirstRecordByFilter(
		"channel_members",
		"channel_id={:c} && user_id={:u}",
		params{"c": c, "u": e.Auth.Id},
	)
	if err != nil {
		return result{}, found(err)
	}

	message, err := findMessage(a, c, b.MessageID)
	if err != nil {
		return result{}, err
	}

	if unread {
		if message.GetString("sender_id") == e.Auth.Id || message.GetDateTime("created_at").Before(channelMember.GetDateTime("joined_at")) {
			return result{}, fail(422, "This message cannot be marked unread.")
		}
		// The selected message is inclusive. An empty cursor covers the first message.
		var previous struct {
			ID      string `db:"id"`
			Created string `db:"created_at"`
		}
		err = a.DB().NewQuery(`SELECT id, created_at FROM messages
			WHERE channel_id={:c} AND topic_id='' AND (created_at,id)<({:ts},{:id})
			ORDER BY created_at DESC,id DESC LIMIT 1`).Bind(params{
			"c": c, "ts": message.GetString("created_at"), "id": message.Id,
		}).One(&previous)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return result{}, err
		}
		_, err = a.DB().NewQuery(`UPDATE channel_members SET last_read_id={:id}, last_read_message_at={:ts}
			WHERE id={:member}`).Bind(params{"member": channelMember.Id, "id": previous.ID, "ts": previous.Created}).Execute()
		return result{code: 204}, err
	}
	// Do not let a delayed automatic read overwrite a newer manual change.
	if b.Expected != nil && *b.Expected != channelMember.GetString("last_read_id") {
		return result{}, fail(409, "Read position changed.")
	}
	// Only advance the cursor. Legacy memberships may lack a required role.
	_, err = a.DB().NewQuery(`
		UPDATE channel_members SET last_read_id = {:message}, last_read_message_at = {:created}
		WHERE id = {:member} AND (last_read_message_at, last_read_id) < ({:created}, {:message})
	`).Bind(params{
		"member": channelMember.Id, "message": message.Id, "created": message.GetString("created_at"),
	}).Execute()
	return result{code: 204}, err
}

func markAllRead(a app, e *event, m actor) (result, error) {
	_, err := a.DB().NewQuery(`UPDATE channel_members AS cm
		SET (last_read_message_at, last_read_id) = (
			SELECT x.created_at, x.id FROM messages x
			WHERE x.channel_id=cm.channel_id AND x.topic_id='' AND x.deleted_at=''
			ORDER BY x.created_at DESC, x.id DESC LIMIT 1
		)
		WHERE cm.user_id={:u} AND cm.channel_id IN (SELECT id FROM channels WHERE workspace_id={:ws})
		AND EXISTS (SELECT 1 FROM messages x WHERE x.channel_id=cm.channel_id AND x.topic_id=''
			AND x.deleted_at='' AND (x.created_at,x.id)>(cm.last_read_message_at,cm.last_read_id))
	`).Bind(params{"u": e.Auth.Id, "ws": m.Workspace.ID}).Execute()
	return result{code: 204}, err
}
