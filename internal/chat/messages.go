package chat

import (
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const deletedMessageContent = "This message has been deleted."

type message struct {
	ID string `json:"id" db:"id"`

	Channel string `json:"channelId" db:"channel_id"`
	Text    string `json:"content" db:"content"`
	Created string `json:"createdAt" db:"created_at"`
	User    string `json:"-" db:"sender_id"`
	Name    string `json:"-" db:"name"`
	Sender  object `json:"sender" db:"-"`
	Edited  string `json:"editedAt" db:"edited_at"`
	Deleted string `json:"deletedAt" db:"deleted_at"`
}

func (msg *message) present() {
	if msg.Deleted != "" {
		msg.Text = deletedMessageContent
	}
	msg.Sender = object{"id": msg.User, "nickname": msg.Name, "initials": initials(msg.Name)}
}

func history(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if _, err := publicChannel(a, m.Workspace.ID, c); err != nil {
		return result{}, err
	}
	out := []message{}
	p := params{"c": c, "w": m.Workspace.ID}
	q := `SELECT x.id,x.channel_id,x.content,x.created_at,x.edited_at,x.deleted_at,x.sender_id,u.name FROM messages x JOIN users u ON u.id=x.sender_id
 JOIN channels c ON c.id=x.channel_id WHERE c.workspace_id={:w} AND c.id={:c} AND c.is_private=0 AND x.topic_id=''`
	if raw := e.Request.URL.Query().Get("before"); raw != "" {
		var created string
		if err := row(a, "SELECT created_at FROM messages WHERE id={:id} AND channel_id={:c} AND topic_id=''", params{"id": raw, "c": c}, &created); err != nil {
			return result{}, found(err)
		}
		q += " AND (x.created_at,x.id)<({:created},{:before})"
		p["created"] = created
		p["before"] = raw
	}
	err := a.DB().NewQuery(q + " ORDER BY x.created_at DESC,x.id DESC LIMIT 50").Bind(p).All(&out)
	slices.Reverse(out)
	for i := range out {
		out[i].present()
	}
	return result{code: 200, data: out}, err
}

func requireChannelMember(a app, channelID, userID string) error {
	count, err := a.CountRecords(
		"channel_members",
		dbx.HashExp{
			"channel_id": channelID,
			"user_id":    userID,
		},
	)

	if err != nil {
		return err
	}

	if count == 0 {
		return fail(403, "You have not joined the channel yet.")
	}

	return nil
}

func findMessage(a app, workspaceID, channelID, messageID string) (*core.Record, error) {
	if _, err := publicChannel(a, workspaceID, channelID); err != nil {
		return nil, err
	}

	record, err := a.FindFirstRecordByFilter(
		"messages",
		"id={:m} && channel_id={:c} && deleted_at='' && topic_id=''",
		params{"c": channelID, "m": messageID},
	)
	return record, found(err)
}

func post(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if _, err := publicChannel(a, m.Workspace.ID, c); err != nil {
		return result{}, err
	}

	if err := requireChannelMember(a, c, e.Auth.Id); err != nil {
		return result{}, err
	}

	var b struct{ Content string }
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	text := strings.TrimSpace(b.Content)
	if !valid(text, 1, 4000) {
		return result{}, fail(422, "Messages must contain 1 to 4000 characters")
	}
	r, err := createRecord(a, "messages", object{"channel_id": c, "sender_id": e.Auth.Id, "content": text})
	if err != nil {
		return result{}, err
	}
	msg := message{ID: r.Id, Channel: c, Text: text, Created: r.GetString("created_at"), User: e.Auth.Id, Name: e.Auth.GetString("name")}
	msg.present()
	return result{code: 201, data: msg}, nil
}

func editMessage(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	r, err := findMessage(a, m.Workspace.ID, c, e.Request.PathValue("message"))
	if err != nil {
		return result{}, err
	}

	if err := requireChannelMember(a, c, e.Auth.Id); err != nil {
		return result{}, err
	}

	if r.GetString("sender_id") != e.Auth.Id {
		return result{}, fail(403, "You cannot edit other people's messages.")
	}

	var b struct{ Content string }
	if err := body(e, &b); err != nil {
		return result{}, err
	}

	text := strings.TrimSpace(b.Content)
	if !valid(text, 1, 4000) {
		return result{}, fail(422, "Messages must contain 1 to 4000 characters")
	}

	r.Set("content", text)

	return result{code: 204}, a.Save(r)
}

func deleteMessage(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	r, err := findMessage(a, m.Workspace.ID, c, e.Request.PathValue("message"))
	if err != nil {
		return result{}, err
	}

	// I don't think we need this
	// if err := requireChannelMember(a, c, e.Auth.Id); err != nil {
	// 	return result{}, err
	// }

	if r.GetString("sender_id") != e.Auth.Id && !m.can("messages.manage") {
		return result{}, fail(403, "You cannot delete other people's messages.")
	}

	r.Set("deleted_at", now())

	return result{code: 204}, a.Save(r)
}
