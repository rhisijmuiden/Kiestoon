package store

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

// Stored outbound calls that never reached the trunk become failed; all others stay as they are.
func TestFailedOutboundMigration(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.TempDir()+"/m.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	idx := -1
	for i, m := range migrations {
		if strings.HasPrefix(m, "UPDATE cdr SET disposition = 'FAILED'") {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("migration not found")
	}
	for _, m := range migrations[:idx] {
		if _, err := db.ExecContext(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	rows := []struct{ id, direction, app, dst, disp, want string }{
		{"offline", "outbound", "Dial", "", "ANSWERED", "FAILED"},
		{"genuine", "outbound", "Dial", "PJSIP/trunk-1-00000002", "ANSWERED", "ANSWERED"},
		{"voicemail", "inbound", "VoiceMail", "", "ANSWERED", "ANSWERED"},
		{"inbound", "inbound", "Dial", "", "ANSWERED", "ANSWERED"},
		{"busy", "outbound", "Dial", "", "BUSY", "BUSY"},
	}
	for _, r := range rows {
		if _, err := db.ExecContext(ctx, `INSERT INTO cdr(uniqueid, start_at, answer_at, billsec, direction, last_app, dst_channel, disposition)
			VALUES (?, '2026-12-01T09:00:00Z', '2026-12-01T09:00:00Z', 5, ?, ?, ?, ?)`, r.id, r.direction, r.app, r.dst, r.disp); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, migrations[idx]); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		var disp, answer string
		var bill int
		if err := db.QueryRowContext(ctx, `SELECT disposition, answer_at, billsec FROM cdr WHERE uniqueid = ?`, r.id).Scan(&disp, &answer, &bill); err != nil {
			t.Fatal(err)
		}
		if disp != r.want || (r.id == "offline") != (bill == 0 && answer == "") {
			t.Errorf("%s: %s, billsec %d, answer %q", r.id, disp, bill, answer)
		}
	}
}
