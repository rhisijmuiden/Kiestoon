package api

import (
	"testing"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
)

func TestPurgeHistory(t *testing.T) {
	_, s := newTestServer(t)
	ctx := t.Context()
	old := time.Now().UTC().AddDate(0, 0, -400).Format(time.RFC3339)
	recent := time.Now().UTC().AddDate(0, 0, -10).Format(time.RFC3339)
	for _, at := range []string{old, recent} {
		if _, err := s.DB.ExecContext(ctx, `INSERT INTO audit_log(at, action) VALUES (?, 'x')`, at); err != nil {
			t.Fatal(err)
		}
		if _, err := s.DB.ExecContext(ctx, `INSERT INTO cdr(uniqueid, linkedid, start_at, answer_at, end_at, duration, billsec, src, dst,
			clid, src_channel, dst_channel, dcontext, last_app, disposition, direction, trunk) VALUES (?, ?, ?, '', '', 0, 0, '1', '2', '', '', '', '', '', 'ANSWERED', 'internal', '')`,
			at, at, at); err != nil {
			t.Fatal(err)
		}
	}
	count := func(table string) (n int) {
		q := `SELECT COUNT(*) FROM cdr`
		if table == "audit_log" {
			q = `SELECT COUNT(*) FROM audit_log WHERE action = 'x'`
		}
		if err := s.DB.QueryRowContext(ctx, q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	s.purgeHistory(ctx, pbx.FeatureSettings{})
	if count("audit_log") != 2 || count("cdr") != 2 {
		t.Fatalf("0 days must keep everything: audit %d cdr %d", count("audit_log"), count("cdr"))
	}
	s.purgeHistory(ctx, pbx.FeatureSettings{CDRDays: 365, AuditDays: 365})
	if count("audit_log") != 1 || count("cdr") != 1 {
		t.Fatalf("after purge: audit %d cdr %d", count("audit_log"), count("cdr"))
	}
	f := pbx.DefaultFeatureSettings()
	f.AuditDays = 30
	if f.Validate() == nil {
		t.Fatal("audit log retention under 90 days accepted")
	}
}
