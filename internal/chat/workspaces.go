package chat

import (
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

const ownerOnly = "@owner"

var grants = []string{"workspace.update", "members.invite", "members.remove", "channels.manage", "messages.send", "messages.manage", "channels.members.manage", "channels.private.create", "channels.private.manage"}
var slugPattern = regexp.MustCompile("^[a-z][a-z0-9]*(-[a-z0-9]+)*$")

type workspace struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	OwnerID   string `json:"ownerId"`
	CreatedAt string `json:"createdAt"`
}

type membership struct {
	ID          string   `json:"membershipId"`
	UserID      string   `json:"-"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
}

type actor struct {
	Workspace  workspace
	Membership membership
}

// Keep the workspace API flat while the two IDs remain distinct in Go.
type workspaceResponse struct {
	workspace
	membership
}

func (m actor) response() workspaceResponse {
	return workspaceResponse{workspace: m.Workspace, membership: m.Membership}
}

func (m actor) isOwner() bool {
	return m.Membership.UserID != "" && m.Membership.UserID == m.Workspace.OwnerID
}

func (m actor) can(key string) bool {
	if key == "" || m.isOwner() {
		return true
	}
	return key != ownerOnly && slices.Contains(m.Membership.Permissions, key)
}

// Aggregate active role grants in one query. Only the workspace owner ID establishes ownership.
const membershipQuery = `SELECT w.id,w.name,w.slug,w.owner_id,w.created_at,
 m.id AS membership_id,m.user_id,
 CASE WHEN max(r.is_system AND r.key='admin') THEN 'admin' ELSE 'member' END AS label,
 json_group_array(distinct j.value) FILTER (WHERE j.value IS NOT NULL) AS grants
 FROM workspaces w JOIN workspace_members m ON m.workspace_id=w.id
 LEFT JOIN workspace_member_roles p ON p.membership_id=m.id AND p.workspace_id=w.id
 LEFT JOIN workspace_roles r ON r.id=p.role_id AND r.workspace_id=w.id
 LEFT JOIN json_each(r.permissions) j ON true
 WHERE m.user_id={:u} AND m.status=1`

type membershipRow struct {
	WorkspaceID  string `db:"id"`
	Name         string `db:"name"`
	Slug         string `db:"slug"`
	OwnerID      string `db:"owner_id"`
	CreatedAt    string `db:"created_at"`
	MembershipID string `db:"membership_id"`
	UserID       string `db:"user_id"`
	Role         string `db:"label"`
	Raw          string `db:"grants"`
}

func (r membershipRow) actor() (actor, error) {
	m := actor{
		Workspace: workspace{
			ID: r.WorkspaceID, Name: r.Name, Slug: r.Slug,
			OwnerID: r.OwnerID, CreatedAt: r.CreatedAt,
		},
		Membership: membership{ID: r.MembershipID, UserID: r.UserID, Role: r.Role},
	}
	if m.isOwner() {
		m.Membership.Role = "owner"
		m.Membership.Permissions = grants
		return m, nil
	}
	err := json.Unmarshal([]byte(r.Raw), &m.Membership.Permissions)
	return m, err
}

func resolve(a app, ws, user string) (actor, error) {
	var r membershipRow
	err := a.DB().NewQuery(membershipQuery + " AND w.id={:w} GROUP BY m.id").Bind(params{"w": ws, "u": user}).One(&r)
	if err != nil {
		return actor{}, found(err)
	}
	return r.actor()
}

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
	var rows []membershipRow
	err := e.App.DB().NewQuery(membershipQuery + " GROUP BY m.id ORDER BY m.joined_at DESC").Bind(params{"u": e.Auth.Id}).All(&rows)
	if err != nil {
		return err
	}
	out := make([]workspaceResponse, 0, len(rows))
	for _, r := range rows {
		m, err := r.actor()
		if err != nil {
			return err
		}
		out = append(out, m.response())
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
		for name, permissions := range map[string][]string{"Admin": {"workspace.update", "members.invite", "messages.send", "channels.members.manage"}, "Member": {"messages.send"}} {
			if _, err := createRecord(tx, "workspace_roles", object{"workspace_id": ws, "key": strings.ToLower(name), "name": name, "permissions": permissions, "is_system": true}); err != nil {
				return err
			}
		}

		c, err := createRecord(tx, "channels", object{"workspace_id": ws, "name": defaultChannelName, "created_by_id": e.Auth.Id})
		if err != nil {
			return err
		}

		return addChannelMember(tx, c.Id, e.Auth.Id, channelRoleManager)
	})
	if err != nil {
		return err
	}
	m, err := resolve(e.App, ws, e.Auth.Id)
	if err != nil {
		return err
	}
	return ok(e, 201, m.response())
}

// Show workspace by using actor
func show(_ app, _ *event, m actor) (result, error) {
	return result{code: 200, data: m.response()}, nil
}

// Rename workspace by using actor
func rename(a app, e *event, m actor) (result, error) {
	var b struct{ Name string }
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	m.Workspace.Name = strings.TrimSpace(b.Name)
	if !valid(m.Workspace.Name, 3, 50) {
		return result{}, fail(422, "Name must have 3 to 50 characters")
	}
	record, err := a.FindRecordById("workspaces", m.Workspace.ID)
	if err != nil {
		return result{}, found(err)
	}
	record.Set("name", m.Workspace.Name)
	return result{code: 200, data: m.response()}, a.Save(record)
}

// Delete workspace by using actor
func destroy(a app, _ *event, m actor) (result, error) {
	r, err := a.FindFirstRecordByFilter("workspaces", "id={:w} && owner_id={:u}", params{"w": m.Workspace.ID, "u": m.Workspace.OwnerID})
	if err != nil {
		return result{}, found(err)
	}
	return result{code: 204}, a.Delete(r)
}

func leaveWorkspace(a app, e *event, m actor) (result, error) {
	if m.isOwner() {
		return result{}, fail(
			403,
			"You must transfer ownership before leaving the workspace.",
		)
	}

	if err := deactivateMember(
		a,
		m.Workspace.ID,
		m.Membership.ID,
		m.Membership.UserID,
		e.Auth.Email(),
		3,
	); err != nil {
		return result{}, err
	}

	return result{code: 204}, nil
}
