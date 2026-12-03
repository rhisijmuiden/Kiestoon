package api

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/rhisijmuiden/kiestoon/server/internal/auth"
	"github.com/rhisijmuiden/kiestoon/server/internal/backup"
	"github.com/rhisijmuiden/kiestoon/server/internal/mail"
	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/provision"
	"github.com/rhisijmuiden/kiestoon/server/internal/secrets"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
	"github.com/rhisijmuiden/kiestoon/server/internal/ztp"
)

// SecretsKeyPath is the key that seals stored passwords, keys and tokens. It lives in
// <data>/secrets, which backups include and a standby replicates.
func SecretsKeyPath(dataDir string) string { return filepath.Join(dataDir, "secrets", "secrets.key") }

// SealStoredSecrets seals the passwords, keys and tokens an older version stored as plain text:
// trunk passwords, TOTP secrets, phone admin passwords, backup locations, mail, provisioning and
// zero-touch settings. Values that are already sealed are left alone, so it is cheap at every start.
func (s *Server) SealStoredSecrets(ctx context.Context) error {
	n := 0
	col := func(table, column string, name func(id int64) string) error {
		rows, err := s.DB.QueryContext(ctx, fmt.Sprintf(`SELECT id, %s FROM %s WHERE %s <> '' AND %s NOT LIKE 'kts1:%%'`, column, table, column, column))
		if err != nil {
			return err
		}
		type row struct {
			id int64
			v  string
		}
		var todo []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.v); err != nil {
				rows.Close()
				return err
			}
			todo = append(todo, r)
		}
		rows.Close()
		for _, r := range todo {
			sealed := secrets.Seal(name(r.id), r.v)
			if !secrets.IsSealed(sealed) {
				return fmt.Errorf("seal %s.%s", table, column)
			}
			if _, err := s.DB.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET %s = ? WHERE id = ? AND %s = ?`, table, column, column), sealed, r.id, r.v); err != nil {
				return err
			}
			n++
		}
		return nil
	}
	fixed := func(name string) func(int64) string { return func(int64) string { return name } }
	for _, c := range []struct {
		table, column string
		name          func(int64) string
	}{
		{"trunks", "secret", fixed(pbx.TrunkSecretName)},
		{"users", "totp_secret", auth.TOTPSecretName},
		{"phones", "admin_password", pbx.PhoneAdminPasswordName},
		{"backup_targets", "password", fixed("backup_targets.password")},
		{"backup_targets", "private_key", fixed("backup_targets.private_key")},
		{"backup_targets", "repo_password", fixed("backup_targets.repo_password")},
	} {
		if err := col(c.table, c.column, c.name); err != nil {
			return err
		}
	}

	// OneDrive sign-ins of backup locations (JSON column).
	rows, err := s.DB.QueryContext(ctx, `SELECT id FROM backup_targets WHERE kind = 'onedrive'`)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		var raw string
		if err := s.DB.QueryRowContext(ctx, `SELECT onedrive FROM backup_targets WHERE id = ?`, id).Scan(&raw); err != nil {
			continue
		}
		var o backup.OneDrive
		if json.Unmarshal([]byte(raw), &o) != nil || !plain(o.ClientSecret, o.RefreshToken) {
			continue
		}
		t := backup.Target{OneDrive: &o}
		if _, err := s.DB.ExecContext(ctx, `UPDATE backup_targets SET onedrive = ? WHERE id = ?`, oneDriveJSON(t), id); err == nil {
			n++
		}
	}

	// Settings stored as JSON.
	var m mail.Settings
	if store.GetJSON(ctx, s.DB, mail.SettingsKey, &m) == nil && plain(m.Password, m.ClientSecret, m.RefreshToken) {
		if m, err := mail.Load(ctx, s.DB); err == nil && mail.Save(ctx, s.DB, m) == nil {
			n++
		}
	}
	var p provision.Settings
	if store.GetJSON(ctx, s.DB, provision.SettingsKey, &p) == nil && plain(p.Password, p.AdminPassword) {
		if p, err := provision.Load(ctx, s.DB); err == nil && provision.Save(ctx, s.DB, p) == nil {
			n++
		}
	}
	var z ztp.Settings
	if store.GetJSON(ctx, s.DB, ztp.SettingsKey, &z) == nil && plain(z.Yealink.Secret) {
		z.Yealink.Secret = secrets.Seal("ztp.yealink.secret", z.Yealink.Secret)
		if store.SetJSON(ctx, s.DB, ztp.SettingsKey, z) == nil {
			n++
		}
	}
	if n > 0 {
		s.Log.Info("sealed stored secrets", "count", n)
	}
	return nil
}

// plain tells whether any of the values is set and not sealed yet.
func plain(vs ...string) bool {
	for _, v := range vs {
		if v != "" && !secrets.IsSealed(v) {
			return true
		}
	}
	return false
}

