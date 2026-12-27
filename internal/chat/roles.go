package chat

import (
	"encoding/json"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type role struct {
	ID          string          `db:"id" json:"id"`
	Key         string          `db:"key" json:"key"`
	Name        string          `db:"name" json:"name"`
	System      bool            `db:"is_system" json:"isSystem"`
	Permissions json.RawMessage `json:"permissions"`
	Raw         string          `db:"raw" json:"-"`
}

func listRoles(a app, _ *event, m actor) (result, error) {
	out := []role{}
	err := a.DB().NewQuery("SELECT id,key,name,is_system,permissions AS raw FROM workspace_roles WHERE workspace_id={:w} ORDER BY is_system DESC,name").Bind(params{"w": m.Workspace.ID}).All(&out)
	for i := range out {
		out[i].Permissions = json.RawMessage(out[i].Raw)
	}
	return result{code: 200, data: out}, err
}

func saveRole(a app, e *event, m actor) (result, error) {
	var b struct {
		Name        *string
		Permissions *[]string
	}
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	r := role{ID: e.Request.PathValue("role"), Raw: "[]"}
	code := 200
	if r.ID == "" {
		code = 201
		r.ID = core.GenerateDefaultRandomId()
		r.Key = "custom-" + r.ID
	} else {
		err := row(a, "SELECT key,name,permissions FROM workspace_roles WHERE workspace_id={:w} AND id={:r} AND is_system=0", params{"w": m.Workspace.ID, "r": r.ID}, &r.Key, &r.Name, &r.Raw)
		if err != nil {
			return result{}, found(err)
		}
	}
	if b.Name != nil {
		r.Name = strings.TrimSpace(*b.Name)
	}
	if !valid(r.Name, 1, 64) {
		return result{}, fail(422, "Invalid role name")
	}
	if b.Permissions != nil {
		for i, k := range *b.Permissions {
			if !slices.Contains(grants, k) || slices.Contains((*b.Permissions)[:i], k) {
				return result{}, fail(422, "Invalid permission")
			}
		}
		data, err := json.Marshal(*b.Permissions)
		if err != nil {
			return result{}, err
		}
		r.Raw = string(data)
	}
	r.Permissions = json.RawMessage(r.Raw)
	q := "UPDATE workspace_roles SET name={:n},permissions={:p} WHERE id={:r} AND workspace_id={:w} AND is_system=0"
	if code == 201 {
		_, err := createRecord(a, "workspace_roles", object{"id": r.ID, "workspace_id": m.Workspace.ID, "key": r.Key, "name": r.Name, "permissions": r.Permissions})
		return result{code: code, data: r}, err
	}
	return result{code: code, data: r}, exec(a, q, params{"r": r.ID, "w": m.Workspace.ID, "k": r.Key, "n": r.Name, "p": r.Raw})
}

func deleteRole(a app, e *event, m actor) (result, error) {
	r, err := a.FindFirstRecordByFilter("workspace_roles", "workspace_id={:w} && id={:r} && is_system=false", params{"w": m.Workspace.ID, "r": e.Request.PathValue("role")})
	if err != nil {
		return result{}, found(err)
	}
	return result{code: 204}, a.Delete(r)
}

type member struct {
	ID    string          `db:"id" json:"id"`
	User  string          `db:"user_id" json:"userId"`
	Name  string          `db:"name" json:"nickname"`
	Raw   string          `db:"raw" json:"-"`
	Roles json.RawMessage `json:"roles"`
}

func listMembers(a app, e *event, m actor) (result, error) {
	out := []member{}
	err := a.DB().NewQuery(`SELECT m.id,m.user_id,u.name,json_group_array(p.role_id) FILTER(WHERE p.role_id IS NOT NULL) raw
 FROM workspace_members m JOIN users u ON m.user_id=u.id LEFT JOIN workspace_member_roles p ON p.workspace_id=m.workspace_id AND p.membership_id=m.id
 WHERE m.workspace_id={:w} AND m.status=1 AND m.id>{:after} GROUP BY m.id ORDER BY m.id LIMIT 100`).Bind(params{"w": m.Workspace.ID, "after": e.Request.URL.Query().Get("after")}).All(&out)
	for i := range out {
		out[i].Roles = json.RawMessage(out[i].Raw)
	}
	return result{code: 200, data: out}, err
}

func assign(a app, e *event, m actor) (result, error) {
	p := params{"w": m.Workspace.ID, "m": e.Request.PathValue("member"), "r": e.Request.PathValue("role"), "owner": m.Workspace.OwnerID}
	var one int
	err := row(a, `SELECT 1 FROM workspace_members m JOIN workspace_roles r ON r.workspace_id=m.workspace_id
 WHERE m.workspace_id={:w} AND m.id={:m} AND m.user_id!={:owner} AND m.status=1 AND r.id={:r}`, p, &one)
	if err != nil {
		return result{}, found(err)
	}
	p["id"] = core.GenerateDefaultRandomId()
	q := "INSERT INTO workspace_member_roles(id,workspace_id,membership_id,role_id) VALUES({:id},{:w},{:m},{:r}) ON CONFLICT(membership_id,role_id) DO NOTHING"
	if e.Request.Method == "DELETE" {
		q = "DELETE FROM workspace_member_roles WHERE workspace_id={:w} AND membership_id={:m} AND role_id={:r}"
	}
	return result{code: 204}, exec(a, q, p)
}

func remove(a app, e *event, m actor) (result, error) {
	membershipID := e.Request.PathValue("member")

	p := params{
		"w": m.Workspace.ID,
		"m": membershipID,
	}

	var uid, email string

	err := row(a, `
        SELECT u.id, u.email
        FROM workspace_members m
        JOIN users u ON u.id=m.user_id
        WHERE m.workspace_id={:w}
        AND m.id={:m}
        AND m.status=1
    `, p, &uid, &email)

	if err != nil {
		return result{}, found(err)
	}

	target, err := resolve(a, m.Workspace.ID, uid)
	if err != nil {
		return result{}, err
	}

	if uid == m.Workspace.OwnerID ||
		uid == e.Auth.Id ||
		(!m.isOwner() && target.Membership.Role == "admin") {
		return result{}, fail(403, "Protected member")
	}

	if err := deactivateMember(a, m.Workspace.ID, membershipID, uid, email, 4); err != nil {
		return result{}, err
	}

	return result{code: 204}, nil
}

func deactivateMember(
	a app,
	workspaceID, membershipID, userID, email string,
	status int,
) error {
	p := params{
		"w":      workspaceID,
		"m":      membershipID,
		"u":      userID,
		"email":  email,
		"t":      now(),
		"status": status,
	}

	for _, q := range []string{
		`UPDATE workspace_members
         SET status={:status}
         WHERE workspace_id={:w} AND id={:m}`,

		`DELETE FROM workspace_member_roles
         WHERE workspace_id={:w} AND membership_id={:m}`,

		`DELETE FROM channel_members
         WHERE user_id={:u}
         AND channel_id IN (
             SELECT id FROM channels WHERE workspace_id={:w}
         )`,

		`UPDATE workspace_invitations
         SET revoked_at={:t}
         WHERE workspace_id={:w}
         AND (created_by={:m} OR email={:email} COLLATE NOCASE)
         AND accepted_at=''`,
	} {
		if err := exec(a, q, p); err != nil {
			return err
		}
	}

	return nil
}
