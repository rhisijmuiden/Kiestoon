package report

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/quality"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

type cdrRow struct {
	linked, start, answer, end string
	bill                       int
	src, dst, srcCh, dstCh     string
	app, disp, dir             string
}

func insert(t *testing.T, db *sql.DB, rows ...cdrRow) {
	t.Helper()
	for i, r := range rows {
		_, err := db.Exec(`INSERT INTO cdr(uniqueid, linkedid, start_at, answer_at, end_at, billsec, src, dst, src_channel, dst_channel,
			last_app, disposition, direction) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`, fmt.Sprintf("%s.%d", r.linked, i), r.linked, r.start, r.answer,
			r.end, r.bill, r.src, r.dst, r.srcCh, r.dstCh, r.app, r.disp, r.dir)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func at(base time.Time, sec int) string {
	return base.Add(time.Duration(sec) * time.Second).UTC().Format(time.RFC3339)
}

// seed adds a month of calls: inbound to two numbers (answered, missed, voicemail), outbound
// and internal calls.
func seed(t *testing.T, db *sql.DB, from time.Time, days int) {
	n := 0
	for d := 0; d < days; d++ {
		day := from.AddDate(0, 0, d)
		wd := (int(day.Weekday()) + 6) % 7
		count := 14 + (d*7)%9
		if wd >= 5 {
			count = 2
		}
		for i := 0; i < count; i++ {
			n++
			hour := 8 + (i*5+d)%10
			if i%3 == 0 {
				hour = 9 + i%2
			}
			st := time.Date(day.Year(), day.Month(), day.Day(), hour, (i*13)%60, 0, 0, day.Location())
			id := fmt.Sprintf("c%d", n)
			caller := fmt.Sprintf("06%08d", 12340000+n%40)
			did, ext := "0205551234", []string{"201", "214", "230"}[n%3]
			if n%4 == 0 {
				did = "0205551250"
			}
			switch {
			case n%11 == 0: // missed
				insert(t, db, cdrRow{id, at(st, 0), "", at(st, 40), 0, caller, did, "PJSIP/trunk-1-00000a1b", "Local/201@kiestoon-ring-000001;1", "Queue", "NO ANSWER", "inbound"},
					cdrRow{id, at(st, 1), "", at(st, 40), 0, caller, "201", "Local/201@kiestoon-ring-000001;2", "PJSIP/201-00000a1c", "Dial", "NO ANSWER", "internal"})
				if n%2 == 0 { // called back an hour later
					cb := fmt.Sprintf("cb%d", n)
					insert(t, db, cdrRow{cb, at(st, 3600), at(st, 3610), at(st, 3700), 90, "201", caller, "PJSIP/201-00000b1c", "PJSIP/trunk-1-00000b1d", "Dial", "ANSWERED", "outbound"})
				}
			case n%13 == 0: // voicemail
				insert(t, db, cdrRow{id, at(st, 0), at(st, 20), at(st, 60), 40, caller, did, "PJSIP/trunk-1-00000c1b", "", "VoiceMail", "ANSWERED", "inbound"})
			case n%5 == 0: // outbound
				insert(t, db, cdrRow{id, at(st, 0), at(st, 8), at(st, 200), 192, ext, "0612345678", "PJSIP/" + ext + "-00000d1b", "PJSIP/trunk-1-00000d1c", "Dial", "ANSWERED", "outbound"})
			case n%7 == 0: // internal
				insert(t, db, cdrRow{id, at(st, 0), at(st, 5), at(st, 65), 60, "214", "230", "PJSIP/214-00000e1b", "PJSIP/230-00000e1c", "Dial", "ANSWERED", "internal"})
			default: // answered inbound
				wait := 6 + n%25
				insert(t, db, cdrRow{id, at(st, 0), at(st, 1), at(st, wait+180), wait + 179, caller, did, "PJSIP/trunk-1-00000f1b", "Local/" + ext + "@kiestoon-ring-000002;1", "Dial", "ANSWERED", "inbound"},
					cdrRow{id, at(st, 1), at(st, wait), at(st, wait+180), 180, caller, ext, "Local/" + ext + "@kiestoon-ring-000002;2", "PJSIP/" + ext + "-00000f1c", "Dial", "ANSWERED", "internal"})
			}
		}
	}
}

func openDB(t *testing.T) *sql.DB {
	db, err := store.Open(context.Background(), t.TempDir()+"/k.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestCollectAndRender(t *testing.T) {
	db := openDB(t)
	loc, _ := time.LoadLocation("Europe/Amsterdam")
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, loc)
	to := from.AddDate(0, 1, 0)
	seed(t, db, from.AddDate(0, -1, 0), 31+30)
	dir := &Directory{
		Extensions: map[string]string{"201": "Sanne de Vries", "214": "Jeroen Bakker", "230": "Fatima El Amrani"},
		Routes:     map[string]string{Key("0205551234"): "Queue Service", Key("0205551250"): "Queue Sales"},
		Queues:     map[int64]Queue{},
	}
	req := &Request{Name: "Monthly management report", Company: "Example Ltd", Lang: "en", From: from, To: to,
		PrevFrom: from.AddDate(0, -1, 0), PrevTo: from, Compare: true, Generated: time.Date(2026, 12, 1, 8, 0, 0, 0, loc),
		Sections: []string{"summary", "perDay", "heatmap", "direction", "numbers", "employees", "queues", "missed", "quality", "oncall"}}
	d, err := Collect(context.Background(), db, req, dir, quality.Settings{Poor: 3.6})
	if err != nil {
		t.Fatal(err)
	}
	if d.Cur.Calls == 0 || d.Cur.Answered == 0 || d.Cur.Missed == 0 || d.Cur.Voicemail == 0 || !d.HasPrev || d.Prev.Calls == 0 {
		t.Fatalf("totals %+v prev %+v", d.Cur, d.Prev)
	}
	if d.Cur.Calls != d.Cur.Answered+d.Cur.Missed {
		t.Fatalf("answered + missed != calls: %+v", d.Cur)
	}
	if len(d.Buckets) != 30 {
		t.Fatalf("buckets %d", len(d.Buckets))
	}
	if len(d.Numbers) != 2 || d.Numbers[0].Sub != "Queue Service" {
		t.Fatalf("numbers %+v", d.Numbers)
	}
	back := 0
	for _, c := range d.Missed {
		if c.CalledBack {
			back++
		}
	}
	if back == 0 || back == len(d.Missed) {
		t.Fatalf("called back %d of %d", back, len(d.Missed))
	}
	found := false
	for _, s := range d.Staff {
		if s.Sub == "201" && s.Label == "Sanne de Vries" && s.Answered > 0 && s.Outbound > 0 {
			found = true
		}
	}
	if !found {
		t.Fatalf("staff %+v", d.Staff)
	}
	pdf, err := PDF(d)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) || len(pdf) < 10000 {
		t.Fatalf("pdf %d bytes", len(pdf))
	}
	if out := os.Getenv("REPORT_PDF_OUT"); out != "" {
		_ = os.WriteFile(out+"-en.pdf", pdf, 0o644)
		req.Lang, req.Name, req.Company = "nl", "Maandrapport directie", "Voorbeeld B.V."
		d, _ = Collect(context.Background(), db, req, dir, quality.Settings{Poor: 3.6})
		nl, _ := PDF(d)
		_ = os.WriteFile(out+"-nl.pdf", nl, 0o644)
	}
	c := string(CSV(d))
	if !strings.HasPrefix(c, "start,direction,") || strings.Count(c, "\n") != d.Cur.Calls+1 {
		t.Fatalf("csv rows %d calls %d", strings.Count(c, "\n"), d.Cur.Calls)
	}

	// Filters: only the sales number.
	req.Numbers = []string{"+31 20 555 1250"}
	f, err := Collect(context.Background(), db, req, dir, quality.Settings{Poor: 3.6})
	if err != nil {
		t.Fatal(err)
	}
	if f.Cur.Calls == 0 || f.Cur.Outbound != 0 || len(f.Numbers) != 1 {
		t.Fatalf("filtered %+v %+v", f.Cur, f.Numbers)
	}
}

func TestEmptyReport(t *testing.T) {
	db := openDB(t)
	from := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	req := &Request{Name: "Empty", Lang: "nl", From: from, To: from.AddDate(0, 0, 1), Generated: from, Sections: []string{"summary", "perDay", "heatmap", "missed", "employees"}}
	d, err := Collect(context.Background(), db, req, nil, quality.Settings{Poor: 3.6})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PDF(d); err != nil {
		t.Fatal(err)
	}
}

func TestPeriodAndFormat(t *testing.T) {
	loc := time.UTC
	for _, c := range []struct {
		from, to time.Time
		lang     string
		want     string
	}{
		{time.Date(2026, 11, 1, 0, 0, 0, 0, loc), time.Date(2026, 12, 1, 0, 0, 0, 0, loc), "nl", "november 2026"},
		{time.Date(2026, 11, 9, 0, 0, 0, 0, loc), time.Date(2026, 11, 16, 0, 0, 0, 0, loc), "en", "Week 46 · 9 November – 15 November 2026"},
		{time.Date(2026, 12, 3, 0, 0, 0, 0, loc), time.Date(2026, 12, 4, 0, 0, 0, 0, loc), "nl", "donderdag 3 december 2026"},
	} {
		if got := Period(c.from, c.to, c.lang); got != c.want {
			t.Errorf("Period = %q, want %q", got, c.want)
		}
	}
	if Num(4012, "nl") != "4.012" || Num(4012, "en") != "4,012" || Pct(1, 3, "nl") != "33,3%" || Dur(3725) != "1:02:05" {
		t.Fatal("format")
	}
	if Key("+31 20 555 1234") != Key("020-5551234") {
		t.Fatal("key")
	}
}
