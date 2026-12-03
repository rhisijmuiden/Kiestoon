package store

import (
	"context"
	"database/sql"
	"strings"
	"testing"
)

// The scheduled wallboard reports become reports of the reports module with matching sections.
func TestReportsMigration(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.TempDir()+"/m.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	idx := -1
	for i, m := range migrations {
		if strings.Contains(m, "ADD COLUMN range_kind") {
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
	for _, r := range [][3]string{
		{"a", "weekly", `["queues","agents","hours","trend"]`},
		{"b", "daily", `["queues","trend"]`},
		{"c", "monthly", `["trend"]`},
		{"d", "monthly", `[]`},
		{"e", "daily", `["hours"]`},
	} {
		if _, err := db.ExecContext(ctx, `INSERT INTO wallboard_reports(name, period, time, sections) VALUES (?,?,'08:00',?)`, r[0], r[1], r[2]); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, migrations[idx]); err != nil {
		t.Fatal(err)
	}
	want := map[string][3]string{
		"a": {`["summary","queues","employees","heatmap"]`, "lastWeek", "1"},
		"b": {`["summary","queues"]`, "today", "1"},
		"c": {`["summary"]`, "lastMonth", "1"},
		"d": {`["summary","queues"]`, "lastMonth", "0"},
		"e": {`["summary","heatmap"]`, "today", "0"},
	}
	rows, err := db.QueryContext(ctx, `SELECT name, sections, range_kind, compare, attach_csv, attach_pdf FROM wallboard_reports`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var name, secs, kind, cmp string
		var csv, pdf int
		if err := rows.Scan(&name, &secs, &kind, &cmp, &csv, &pdf); err != nil {
			t.Fatal(err)
		}
		if got := [3]string{secs, kind, cmp}; got != want[name] || csv != 1 || pdf != 1 {
			t.Errorf("%s: %v csv=%d pdf=%d, want %v", name, got, csv, pdf, want[name])
		}
	}
}
