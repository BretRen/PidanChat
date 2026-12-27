package chat

import (
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/dbx"
)

type message struct {
	ID string `json:"id" db:"id"`

	Channel string `json:"channelId" db:"channel_id"`
	Text    string `json:"content" db:"content"`
	Created string `json:"createdAt" db:"created_at"`
	User    string `json:"-" db:"sender_id"`
	Name    string `json:"-" db:"name"`
	Sender  object `json:"sender" db:"-"`
}

func (msg *message) present() {
	msg.Sender = object{"id": msg.User, "nickname": msg.Name, "initials": initials(msg.Name)}
}

func history(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if err := publicChannel(a, m.ID, c); err != nil {
		return result{}, err
	}
	out := []message{}
	p := params{"c": c, "w": m.ID}
	q := `SELECT x.id,x.channel_id,x.content,x.created_at,x.sender_id,u.name FROM messages x JOIN users u ON u.id=x.sender_id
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

func post(a app, e *event, m actor) (result, error) {
	c := e.Request.PathValue("channel")
	if err := publicChannel(a, m.ID, c); err != nil {
		return result{}, err
	}

	count, err := a.CountRecords(
		"channel_members",
		dbx.HashExp{
			"channel_id": c,
			"user_id":    e.Auth.Id,
		},
	)

	if err != nil {
		return result{}, err
	}

	if count == 0 {
		return result{}, fail(403, "You have not joined the channel yet.")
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
