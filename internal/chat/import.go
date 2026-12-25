package chat

import (
	"database/sql"
	"fmt"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/spf13/cobra"
	"net/url"
	"path/filepath"
	"strings"
)

func ImportCommand(a app) *cobra.Command {
	return &cobra.Command{Use: "import-adonis SNAPSHOT", Short: "Import a read-only SQLite snapshot into an empty PidanChat installation", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if err := a.RunAllMigrations(); err != nil {
			return err
		}
		if err := importSnapshot(a, args[0]); err != nil {
			return err
		}
		cmd.Println("Imported. Users must reset their passwords. Issue fresh invitations.")
		return nil
	}}
}

// Source files must be consistent offline snapshots. No legacy password or secret is read.
func importSnapshot(a app, path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(abs), RawQuery: "mode=ro"}
	src, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return err
	}
	defer src.Close()
	source, err := src.Begin()
	if err != nil {
		return err
	}
	defer source.Rollback()
	var current bool
	if err = source.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='workspace_member_roles')").Scan(&current); err != nil {
		return err
	}
	return a.RunInTransaction(func(tx app) error {
		var n int
		if err := row(tx, "SELECT (SELECT count(*) FROM users)+(SELECT count(*) FROM workspaces)", nil, &n); err != nil {
			return err
		}
		if n != 0 {
			return fmt.Errorf("target is not empty")
		}
		users, err := tx.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		ids := map[string]string{}
		rows, err := source.Query("SELECT id,email,nickname,coalesce(unverified_email,'') FROM users")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var old, email, name, pending string
			if err := rows.Scan(&old, &email, &name, &pending); err != nil {
				return err
			}
			u := core.NewRecord(users)
			u.SetEmail(strings.ToLower(email))
			u.Set("name", name)
			u.SetVerified(!strings.EqualFold(pending, email))
			u.SetRandomPassword()
			if err := tx.Save(u); err != nil {
				return fmt.Errorf("import account %s: %w", old, err)
			}
			ids[old] = u.Id
		}
		if err := rows.Err(); err != nil {
			return err
		}
		// Table and column names are constants. Only bound values originate from the snapshot.
		copyRows := func(table, columns, order string) error {
			fields := strings.Split(columns, ",")
			binds := make([]string, len(fields))
			for i, k := range fields {
				binds[i] = "{:" + k + "}"
			}
			insert := "INSERT INTO " + table + "(" + columns + ") VALUES(" + strings.Join(binds, ",") + ")"
			records, err := source.Query("SELECT " + columns + " FROM " + table + order)
			if err != nil {
				return err
			}
			defer records.Close()
			for records.Next() {
				values := make([]any, len(fields))
				args := make([]any, len(fields))
				for i := range values {
					args[i] = &values[i]
				}
				if err = records.Scan(args...); err != nil {
					return err
				}
				p := params{}
				for i, k := range fields {
					v := values[i]
					switch k {
					case "user_id", "owner_id", "sender_id", "created_by_id":
						mapped, ok := ids[fmt.Sprint(v)]
						if !ok {
							return fmt.Errorf("missing user for %s.%s", table, k)
						}
						v = mapped
					}
					p[k] = v
				}
				if err = exec(tx, insert, p); err != nil {
					return fmt.Errorf("import %s: %w", table, err)
				}
			}
			return records.Err()
		}
		if err = copyRows("workspaces", "id,name,slug,owner_id,created_at", ""); err != nil {
			return err
		}
		cols := "id,workspace_id,user_id,joined_at"
		if current {
			cols += ",status"
		}
		if err = copyRows("workspace_members", cols, ""); err != nil {
			return err
		}
		if current {
			if err = copyRows("workspace_roles", "id,workspace_id,key,name,permissions,is_system", ""); err != nil {
				return err
			}
			if err = copyRows("workspace_member_roles", "workspace_id,membership_id,role_id", ""); err != nil {
				return err
			}
		} else {
			var spaces []string
			if err = tx.DB().NewQuery("SELECT id FROM workspaces").Column(&spaces); err != nil {
				return err
			}
			for _, ws := range spaces {
				if err = seedRoles(tx, ws); err != nil {
					return err
				}
			}
			legacy, err := source.Query("SELECT m.id,m.workspace_id,m.role,m.user_id=w.owner_id FROM workspace_members m JOIN workspaces w ON w.id=m.workspace_id")
			if err != nil {
				return err
			}
			defer legacy.Close()
			for legacy.Next() {
				var mid, ws, key string
				var owner bool
				if err = legacy.Scan(&mid, &ws, &key, &owner); err != nil {
					return err
				}
				if owner && key == "owner" {
					continue
				}
				if owner || key != "admin" && key != "member" {
					return fmt.Errorf("inconsistent legacy membership %s", mid)
				}
				if err = exec(tx, "INSERT INTO workspace_member_roles SELECT workspace_id,{:m},id FROM workspace_roles WHERE workspace_id={:w} AND key={:k}", params{"m": mid, "w": ws, "k": key}); err != nil {
					return err
				}
			}
			if err = legacy.Err(); err != nil {
				return err
			}
		}
		if err = row(tx, `SELECT count(*) FROM workspaces w WHERE NOT EXISTS(SELECT 1 FROM workspace_members m WHERE m.workspace_id=w.id AND m.user_id=w.owner_id AND status=1)
 OR (SELECT count(*) FROM workspace_roles r WHERE r.workspace_id=w.id AND r.is_system=1 AND key IN ('admin','member'))<>2`, nil, &n); err != nil {
			return err
		}
		if n != 0 {
			return fmt.Errorf("missing active owner or default roles in %d workspaces", n)
		}
		if err = copyRows("channels", "id,workspace_id,name,description,is_private,created_by_id,created_at", ""); err != nil {
			return err
		}
		if err = copyRows("channel_members", "id,channel_id,user_id,joined_at", ""); err != nil {
			return err
		}
		if err = copyRows("topics", "id,channel_id,title,created_by_id,is_archived,created_at", ""); err != nil {
			return err
		}
		return copyRows("messages", "id,channel_id,topic_id,sender_id,content,created_at", " ORDER BY created_at,id")
	})
}
