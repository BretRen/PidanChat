package chat

import (
	"encoding/json"
	"net/http"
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
	//return key == "" || m.Role == "owner" || key != ownerOnly && slices.Contains(m.Permissions, key)
	// Well it so short! I think the below is better
	if key == "" {
		return true
	}

	if m.Role == "owner" {
		return true
	}

	if key == ownerOnly {
		return false
	}

	return slices.Contains(m.Permissions, key)
}

// Well, to be honestly I don't even know how it work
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
	// Transfer to `actor`
	m := actor{ID: r.ID, Name: r.Name, Slug: r.Slug, Owner: r.Owner, Created: r.Created, Member: r.Member, Role: r.Role}

	// Owner
	if m.Role == "owner" {
		m.Permissions = grants
		return m, nil
	}
	err := json.Unmarshal([]byte(r.Raw), &m.Permissions)
	return m, err
}

// What is the identity of user in workspace <ws> and what permissions does it have?
func resolve(a app, ws, user string) (actor, error) {
	var r membership
	err := a.DB().NewQuery(membershipQuery + " AND w.id={:w} GROUP BY m.id").Bind(params{"w": ws, "u": user}).One(&r)
	if err != nil {
		return actor{}, found(err)
	}
	return r.actor()
}

// code = 67
// ----
type result struct {
	code int
	data any
}
type action func(app, *event, actor) (result, error)

// TODO: Handling Consistency for GET Requests

// Authorize against the same SQLite snapshot used for the mutation.
// Send responses and notifications only after the transaction commits.
func scope(key string, fn action) func(*event) error {
	return func(e *event) error {
		readOnly := e.Request.Method == http.MethodGet

		if !readOnly && !e.Auth.Verified() {
			return fail(403, "Verify your email first")
		}

		var res result

		run := func(a app) error {
			m, err := resolve(a, e.Request.PathValue("ws"), e.Auth.Id)
			if err != nil {
				return err
			}

			if !m.can(key) {
				if key == ownerOnly || key == "workspace.update" {
					return missing()
				}
				return fail(403, "Access denied")
			}

			res, err = fn(a, e, m)
			return err
		}

		var err error

		// Only non-get will open a transaction
		if readOnly {
			err = run(e.App)
		} else {
			err = e.App.RunInTransaction(run)
		}

		if err != nil {
			return err
		}

		if res.code == 204 {
			return e.NoContent(204)
		}

		return ok(e, res.code, res.data)
	}
}

// List all workspace 'I' have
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

// Well, create workspace
func create(e *event) error {
	var b struct{ Name, Slug string }
	if err := body(e, &b); err != nil {
		return err
	}
	b.Name = strings.TrimSpace(b.Name)
	if !valid(b.Name, 3, 48) || !valid(b.Slug, 3, 48) || !slugPattern.MatchString(b.Slug) {
		return fail(422, "Invalid name or slug")
	}
	var ws string

	// When I look at these codes: o((⊙﹏⊙))o. w(ﾟДﾟ)w
	err := e.App.RunInTransaction(func(tx app) error {
		workspace, err := createRecord(tx, "workspaces", object{"name": b.Name, "slug": b.Slug, "owner_id": e.Auth.Id})
		if err != nil {
			if uniqueConflict(err) {
				return fail(409, "Slug is already taken")
			}
			return err
		}
		ws = workspace.Id
		if _, err := createRecord(tx, "workspace_members", object{"workspace_id": ws, "user_id": e.Auth.Id, "status": 1, "joined_at": now()}); err != nil {
			return err
		}
		for name, permissions := range map[string][]string{"Admin": {"workspace.update", "members.invite", "messages.send"}, "Member": {"messages.send"}} {
			if _, err := createRecord(tx, "workspace_roles", object{"workspace_id": ws, "key": strings.ToLower(name), "name": name, "permissions": permissions, "is_system": true}); err != nil {
				return err
			}
		}

		c, err := createRecord(tx, "channels", object{"workspace_id": ws, "name": defaultChannelName, "created_by_id": e.Auth.Id})
		if err != nil {
			return err
		}

		return addChannelMember(tx, c.Id, e.Auth.Id)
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

// Show workspace by using actor
func show(_ app, _ *event, m actor) (result, error) { return result{code: 200, data: m}, nil }

// Rename workspace by using actor
func rename(a app, e *event, m actor) (result, error) {
	var b struct{ Name string }
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	m.Name = strings.TrimSpace(b.Name)
	if !valid(m.Name, 3, 50) {
		return result{}, fail(422, "Name must have 3 to 50 characters")
	}
	record, err := a.FindRecordById("workspaces", m.ID)
	if err != nil {
		return result{}, found(err)
	}
	record.Set("name", m.Name)
	return result{code: 200, data: m}, a.Save(record)
}

// Delete workspace by using actor
func destroy(a app, _ *event, m actor) (result, error) {
	r, err := a.FindFirstRecordByFilter("workspaces", "id={:w} && owner_id={:u}", params{"w": m.ID, "u": m.Owner})
	if err != nil {
		return result{}, found(err)
	}
	return result{code: 204}, a.Delete(r)
}
