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
	if _, err := accessibleChannel(a, m.Workspace.ID, c, e.Auth.Id); err != nil {
		return result{}, err
	}

	out := []message{}
	q := a.DB().
		Select(
			"x.id",
			"x.channel_id",
			"x.content",
			"x.created_at",
			"x.edited_at",
			"x.deleted_at",
			"x.sender_id",
			"u.name",
		).
		From("messages x").
		InnerJoin("users u", dbx.NewExp("u.id = x.sender_id")).
		Where(dbx.HashExp{
			"x.channel_id": c,
			"x.topic_id":   "",
		})

	if raw := e.Request.URL.Query().Get("before"); raw != "" {
		cursor, err := a.FindFirstRecordByFilter(
			"messages",
			"id={:id} && channel_id={:c} && topic_id=''",
			params{"id": raw, "c": c},
		)
		if err != nil {
			return result{}, found(err)
		}

		q.AndWhere(dbx.NewExp(
			"(x.created_at, x.id) < ({:created}, {:before})",
			params{
				"created": cursor.GetString("created_at"),
				"before":  raw,
			},
		))
	}

	err := q.OrderBy("x.created_at DESC", "x.id DESC").
		Limit(50).
		All(&out)
	if err != nil {
		return result{}, err
	}

	slices.Reverse(out)
	for i := range out {
		out[i].present()
	}

	return result{code: 200, data: out}, nil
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

func findMessage(a app, channelID, messageID string) (*core.Record, error) {
	record, err := a.FindFirstRecordByFilter(
		"messages",
		"id={:m} && channel_id={:c} && deleted_at='' && topic_id=''",
		params{"c": channelID, "m": messageID},
	)
	return record, found(err)
}

func post(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	channel, err := accessibleChannel(a, m.Workspace.ID, c, e.Auth.Id)
	if err != nil {
		return result{}, err
	}

	if !channel.GetBool("is_private") {
		if err := requireChannelMember(a, c, e.Auth.Id); err != nil {
			return result{}, err
		}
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
	record, err := accessibleChannel(a, m.Workspace.ID, c, e.Auth.Id)
	if err != nil {
		return result{}, err
	}

	r, err := findMessage(a, c, e.Request.PathValue("message"))
	if err != nil {
		return result{}, err
	}

	if !record.GetBool("is_private") {
		if err := requireChannelMember(a, c, e.Auth.Id); err != nil {
			return result{}, err
		}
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
	if _, err := accessibleChannel(a, m.Workspace.ID, c, e.Auth.Id); err != nil {
		return result{}, err
	}

	r, err := findMessage(a, c, e.Request.PathValue("message"))
	if err != nil {
		return result{}, err
	}

	if r.GetString("sender_id") != e.Auth.Id && !m.can("messages.manage") {
		return result{}, fail(403, "You cannot delete other people's messages.")
	}

	r.Set("deleted_at", now())

	return result{code: 204}, a.Save(r)
}
