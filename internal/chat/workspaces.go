package chat

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

const ownerOnly = "@owner"

var grants = []string{"workspace.update", "members.invite", "members.remove", "channels.manage", "messages.send", "messages.manage"}
var slugPattern = regexp.MustCompile("^[a-z][a-z0-9]*(-[a-z0-9]+)*$")

type actor struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Slug        string   `json:"slug"`
	Owner       string   `json:"ownerId"`
	Created     string   `json:"createdAt"`
	Member      string   `json:"membershipId"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
}

func (m actor) can(key string) bool {
	return key == "" || m.Role == "owner" || key != ownerOnly && slices.Contains(m.Permissions, key)
}

// A role name never establishes ownership. Aggregate all active grants in one query.
const membershipQuery = `SELECT w.id,w.name,w.slug,w.owner_id,w.created_at,m.id AS membership,
 CASE WHEN w.owner_id=m.user_id THEN 'owner' WHEN max(r.is_system AND r.key='admin') THEN 'admin' ELSE 'member' END AS label,
 json_group_array(distinct j.value) FILTER (WHERE j.value IS NOT NULL) AS grants
 FROM workspaces w JOIN workspace_members m ON m.workspace_id=w.id
 LEFT JOIN workspace_member_roles p ON p.membership_id=m.id AND p.workspace_id=w.id
 LEFT JOIN workspace_roles r ON r.id=p.role_id AND r.workspace_id=w.id
 LEFT JOIN json_each(r.permissions) j ON true
 WHERE m.user_id={:u} AND m.status=1`

type membership struct {
	ID      string `db:"id"`
	Name    string `db:"name"`
	Slug    string `db:"slug"`
	Owner   string `db:"owner_id"`
	Created string `db:"created_at"`
	Member  string `db:"membership"`
	Role    string `db:"label"`
	Raw     string `db:"grants"`
}

func (r membership) actor() (actor, error) {
	m := actor{ID: r.ID, Name: r.Name, Slug: r.Slug, Owner: r.Owner, Created: r.Created, Member: r.Member, Role: r.Role}
	if m.Role == "owner" {
		m.Permissions = grants
		return m, nil
	}
	err := json.Unmarshal([]byte(r.Raw), &m.Permissions)
	return m, err
}

func resolve(a app, ws, user string) (actor, error) {
	var r membership
	err := a.DB().NewQuery(membershipQuery + " AND w.id={:w} GROUP BY m.id").Bind(params{"w": ws, "u": user}).One(&r)
	if err != nil {
		return actor{}, found(err)
	}
	return r.actor()
}

type result struct {
	code   int
	data   any
	notify string
}
type action func(app, *event, actor) (result, error)

// Authorize against the same SQLite snapshot used for the mutation.
// Send responses and notifications only after the transaction commits.
func scope(key string, fn action) func(*event) error {
	return func(e *event) error {
		if e.Request.Method != "GET" && !e.Auth.Verified() {
			return fail(403, "Verify your email first")
		}
		var res result
		err := e.App.RunInTransaction(func(tx app) error {
			m, err := resolve(tx, e.Request.PathValue("ws"), e.Auth.Id)
			if err != nil {
				return err
			}
			if !m.can(key) {
				if key == ownerOnly || key == "workspace.update" {
					return missing()
				}
				return fail(403, "Access denied")
			}
			res, err = fn(tx, e, m)
			return err
		})
		if err != nil {
			return err
		}
		if res.notify != "" {
			notify(e.App, res.notify)
		}
		if res.code == 204 {
			return e.NoContent(204)
		}
		return ok(e, res.code, res.data)
	}
}

func list(e *event) error {
	var rows []membership
	err := e.App.DB().NewQuery(membershipQuery + " GROUP BY m.id ORDER BY m.joined_at DESC").Bind(params{"u": e.Auth.Id}).All(&rows)
	if err != nil {
		return err
	}
	out := []actor{}
	for _, r := range rows {
		m, err := r.actor()
		if err != nil {
			return err
		}
		out = append(out, m)
	}
	return ok(e, 200, out)
}

func seedRoles(a app, ws string) error {
	return exec(a, `INSERT INTO workspace_roles(id,workspace_id,key,name,permissions,is_system) VALUES
 ({:a},{:w},'admin','Admin','["workspace.update","members.invite","messages.send"]',1),
 ({:m},{:w},'member','Member','["messages.send"]',1)`, params{"w": ws, "a": id(), "m": id()})
}

func create(e *event) error {
	var b struct{ Name, Slug string }
	if err := body(e, &b); err != nil {
		return err
	}
	b.Name = strings.TrimSpace(b.Name)
	if !valid(b.Name, 3, 50) || !valid(b.Slug, 3, 48) || !slugPattern.MatchString(b.Slug) {
		return fail(422, "Invalid name or slug")
	}
	ws := id()
	p := params{"w": ws, "u": e.Auth.Id, "n": b.Name, "s": b.Slug, "t": now(), "m": id(), "c": id()}
	err := e.App.RunInTransaction(func(tx app) error {
		if err := exec(tx, "INSERT INTO workspaces VALUES({:w},{:n},{:s},{:u},{:t})", p); err != nil {
			if strings.Contains(err.Error(), "workspaces.slug") {
				return fail(409, "Slug is already taken")
			}
			return err
		}
		if err := exec(tx, "INSERT INTO workspace_members VALUES({:m},{:w},{:u},1,{:t})", p); err != nil {
			return err
		}
		if err := seedRoles(tx, ws); err != nil {
			return err
		}
		return exec(tx, `INSERT INTO channels(id,workspace_id,name,created_by_id,created_at) VALUES({:c},{:w},'general',{:u},{:t})`, p)
	})
	if err != nil {
		return err
	}
	m, err := resolve(e.App, ws, e.Auth.Id)
	if err != nil {
		return err
	}
	return ok(e, 201, m)
}

func show(_ app, _ *event, m actor) (result, error) { return result{code: 200, data: m}, nil }

func rename(a app, e *event, m actor) (result, error) {
	var b struct{ Name string }
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	m.Name = strings.TrimSpace(b.Name)
	if !valid(m.Name, 3, 50) {
		return result{}, fail(422, "Name must have 3 to 50 characters")
	}
	return result{code: 200, data: m}, exec(a, "UPDATE workspaces SET name={:n} WHERE id={:w}", params{"n": m.Name, "w": m.ID})
}

func destroy(a app, _ *event, m actor) (result, error) {
	return result{code: 204}, exec(a, "DELETE FROM workspaces WHERE id={:w} AND owner_id={:u}", params{"w": m.ID, "u": m.Owner})
}
