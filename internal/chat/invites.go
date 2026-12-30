package chat

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func invite(a app, e *event, m actor) (result, error) {
	var b struct{ Email string }
	if err := body(e, &b); err != nil {
		return result{}, err
	}
	email := strings.ToLower(strings.TrimSpace(b.Email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 || strings.EqualFold(email, e.Auth.Email()) {
		return result{}, fail(422, "Invalid invitation email")
	}
	var count int
	t := time.Now().UTC()
	if err = row(a, "SELECT count(*) FROM workspace_invitations WHERE created_by={:m} AND created_at>{:since}", params{"m": m.Membership.ID, "since": t.Add(-time.Minute).Format(types.DefaultDateLayout)}, &count); err != nil {
		return result{}, err
	}
	if count >= 10 {
		return result{}, fail(429, "Too many invitations")
	}
	var secret [24]byte
	_, err = rand.Read(secret[:])
	if err != nil {
		return result{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(secret[:])
	expires := t.Add(7 * 24 * time.Hour).Format(types.DefaultDateLayout)
	r, err := createRecord(a, "workspace_invitations", object{"workspace_id": m.Workspace.ID, "created_by": m.Membership.ID, "email": email, "token_hash": digest(token), "expires_at": expires})
	if err != nil {
		return result{}, err
	}
	key := r.Id
	e.Response.Header().Set("Cache-Control", "no-store")
	return result{code: 201, data: object{"id": key, "email": email, "role": "member", "expiresAt": expires, "token": token}}, err
}

func pending(a app, _ *event, m actor) (result, error) {
	records, err := a.FindRecordsByFilter(
		"workspace_invitations",
		"workspace_id={:w} && accepted_at='' && revoked_at='' && expires_at>{:t}",
		"-created_at", 100, 0,
		params{"w": m.Workspace.ID, "t": now()},
	)
	if err != nil {
		return result{}, err
	}

	out := make([]object, len(records))
	for i, record := range records {
		out[i] = object{
			"id":        record.Id,
			"email":     record.GetString("email"),
			"expiresAt": record.GetString("expires_at"),
		}
	}
	return result{code: 200, data: out}, nil
}

func revoke(a app, e *event, m actor) (result, error) {
	record, err := a.FindFirstRecordByFilter(
		"workspace_invitations",
		"workspace_id={:w} && id={:i} && accepted_at=''",
		params{"w": m.Workspace.ID, "i": e.Request.PathValue("invitation")},
	)
	if err != nil {
		return result{}, found(err)
	}
	record.Set("revoked_at", now())
	return result{code: 204}, a.Save(record)
}

func accept(e *event) error {
	// ok, alright I freaking confuse, my brain dead, R.I.P myself
	var ws string
	invalid := fail(400, "Invalid or expired invitation")
	err := e.App.RunInTransaction(func(tx app) error {
		var inviter string
		p := params{"t": now(), "hash": digest(e.Request.PathValue("token")), "email": strings.ToLower(e.Auth.Email()), "u": e.Auth.Id}
		err := row(tx, `UPDATE workspace_invitations SET accepted_at={:t} WHERE token_hash={:hash} AND email={:email}
   AND accepted_at='' AND revoked_at='' AND expires_at>{:t} RETURNING workspace_id,created_by`, p, &ws, &inviter)
		if errors.Is(err, sql.ErrNoRows) {
			return invalid
		}
		if err != nil {
			return err
		}
		p["w"] = ws
		p["inviter"] = inviter
		var uid string
		err = row(tx, "SELECT user_id FROM workspace_members WHERE workspace_id={:w} AND id={:inviter} AND status=1", p, &uid)
		if errors.Is(err, sql.ErrNoRows) {
			return invalid
		}
		if err != nil {
			return err
		}
		sender, err := resolve(tx, ws, uid)
		if err != nil {
			var apiErr *router.ApiError
			if errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound {
				return invalid
			}
			return err
		}
		if !sender.can("members.invite") {
			return invalid
		}
		var memberID string
		var status int
		err = row(tx, "SELECT id,status FROM workspace_members WHERE workspace_id={:w} AND user_id={:u}", p, &memberID, &status)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			member, createErr := createRecord(tx, "workspace_members", object{"workspace_id": ws, "user_id": e.Auth.Id, "status": 1, "joined_at": p["t"]})
			if createErr != nil {
				return createErr
			}
			memberID = member.Id
		case err != nil:
			return err
		case status == 1:
			return nil
		case status == 3 || status == 4:
			p["m"] = memberID
			if err = exec(tx, "DELETE FROM workspace_member_roles WHERE workspace_id={:w} AND membership_id={:m}", p); err != nil {
				return err
			}
			if err := exec(tx, "UPDATE workspace_members SET status=1,joined_at={:t} WHERE workspace_id={:w} AND id={:m}", p); err != nil {
				return err
			}
		default:
			return invalid
		}

		channel, err := tx.FindFirstRecordByFilter(
			"channels",
			"name={:c} && workspace_id={:w} && is_private=false",
			params{
				"c": defaultChannelName,
				"w": ws,
			},
		)
		if err != nil {
			return fmt.Errorf("find default channel: %w", err)
		}

		if err := addChannelMember(tx, channel.Id, e.Auth.Id, channelRoleMember); err != nil {
			return err
		}

		var role string
		if err := row(tx, "SELECT id FROM workspace_roles WHERE workspace_id={:w} AND is_system=1 AND key='member'", p, &role); err != nil {
			return err
		}
		_, err = createRecord(tx, "workspace_member_roles", object{"workspace_id": ws, "membership_id": memberID, "role_id": role})
		return err
	})
	if err != nil {
		return err
	}
	e.Response.Header().Set("X-Workspace-Id", ws)
	return e.NoContent(204)
}
