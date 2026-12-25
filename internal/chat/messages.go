package chat

import (
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/subscriptions"
	"slices"
	"strconv"
	"strings"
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
	c := channel{ID: id(), Name: name, Workspace: m.ID, Created: now()}
	err := exec(a, `INSERT INTO channels(id,name,workspace_id,created_by_id,created_at) VALUES({:id},{:name},{:w},{:u},{:t})`, params{"id": c.ID, "name": name, "w": m.ID, "u": e.Auth.Id, "t": c.Created})
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return result{}, fail(409, "Channel already exists")
	}
	return result{code: 201, data: c}, err
}

func publicChannel(a app, ws, c string) error {
	var n int
	return found(row(a, "SELECT 1 FROM channels WHERE id={:c} AND workspace_id={:w} AND is_private=0", params{"c": c, "w": ws}, &n))
}

type message struct {
	ID      string `json:"id" db:"id"`
	Seq     int64  `json:"sequence" db:"seq"`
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
	q := `SELECT x.id,x.seq,x.channel_id,x.content,x.created_at,x.sender_id,u.name FROM messages x JOIN users u ON u.id=x.sender_id
 JOIN channels c ON c.id=x.channel_id WHERE c.workspace_id={:w} AND c.id={:c} AND c.is_private=0 AND x.topic_id IS NULL`
	if raw := e.Request.URL.Query().Get("before"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 1 {
			return result{}, fail(422, "Invalid cursor")
		}
		q += " AND x.seq < {:before}"
		p["before"] = n
	}
	err := a.DB().NewQuery(q + " ORDER BY x.seq DESC LIMIT 50").Bind(p).All(&out)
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
	var b struct{ Content string }
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	text := strings.TrimSpace(b.Content)
	if !valid(text, 1, 4000) {
		return result{}, fail(422, "Messages must contain 1 to 4000 characters")
	}
	msg := message{ID: id(), Channel: c, Text: text, Created: now(), User: e.Auth.Id, Name: e.Auth.GetString("name")}
	err := row(a, `INSERT INTO messages(id,channel_id,sender_id,content,created_at) VALUES({:id},{:c},{:u},{:text},{:t}) RETURNING seq`, params{"id": msg.ID, "c": c, "u": msg.User, "text": text, "t": msg.Created}, &msg.Seq)
	msg.present()
	return result{code: 201, data: msg, notify: c}, err
}

// SSE carries only an invalidation. HTTP rechecks membership and visibility on every fetch.
func notify(a app, c string) {
	topic := "chat/" + c
	for _, client := range a.SubscriptionsBroker().Clients() {
		if !client.HasSubscription(topic) {
			continue
		}
		auth, _ := client.Get(apis.RealtimeClientAuthKey).(*core.Record)
		if auth == nil || auth.Collection().Name != "users" || !auth.Verified() {
			continue
		}
		if !subscriber(a, c, auth.Id) {
			continue
		}
		go client.Send(subscriptions.Message{Name: topic, Data: []byte("{}")})
	}
}
