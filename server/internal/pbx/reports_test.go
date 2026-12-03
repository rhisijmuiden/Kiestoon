package pbx

import (
	"testing"
	"time"
)

func TestReportDueAndRange(t *testing.T) {
	loc := time.UTC
	mon := time.Date(2026, 11, 16, 8, 30, 0, 0, loc) // Monday
	w := Report{Period: ReportWeekly, Time: "08:00", Weekday: 1, Enabled: true}
	if !w.Due(mon) || w.Due(mon.Add(-time.Hour)) || w.Due(mon.AddDate(0, 0, 1)) {
		t.Fatal("weekly due")
	}
	w.LastSent = mon.Add(-10 * time.Minute).Format(time.RFC3339)
	if w.Due(mon) {
		t.Fatal("sent twice")
	}
	from, to, pf, pt := w.ScheduleRange(mon)
	if from.Format("2006-01-02") != "2026-11-09" || to.Format("2006-01-02") != "2026-11-16" || pf.Format("2006-01-02") != "2026-11-02" || !pt.Equal(from) {
		t.Fatalf("week range %v %v %v %v", from, to, pf, pt)
	}
	d := Report{Period: ReportDaily, Time: "18:00", Workdays: true, Enabled: true}
	if d.Due(time.Date(2026, 11, 15, 19, 0, 0, 0, loc)) || !d.Due(time.Date(2026, 11, 16, 19, 0, 0, 0, loc)) {
		t.Fatal("daily workdays")
	}
	m := Report{Period: ReportMonthly, Time: "07:00", Enabled: true}
	first := time.Date(2026, 12, 1, 7, 5, 0, 0, loc)
	if !m.Due(first) || m.Due(first.AddDate(0, 0, 1)) {
		t.Fatal("monthly due")
	}
	from, to, pf, _ = m.ScheduleRange(first)
	if from.Format("2006-01-02") != "2026-11-01" || to.Format("2006-01-02") != "2026-12-01" || pf.Format("2006-01-02") != "2026-10-01" {
		t.Fatalf("month range %v %v %v", from, to, pf)
	}
	m.Enabled = false
	if m.Due(first) {
		t.Fatal("disabled report due")
	}
}

func TestReportNormalize(t *testing.T) {
	r := Report{Name: " Week ", Period: ReportWeekly, Time: "08:00", Recipients: []string{"a@example.com", " a@example.com "}, Language: "de",
		Sections: []string{"summary", "missed", "summary"}, Numbers: []string{"+31 20 555 1234"}, Enabled: true, AttachPDF: true}
	if err := r.normalize(); err != nil || r.Name != "Week" || len(r.Recipients) != 1 || r.Language != "en" || len(r.Sections) != 2 ||
		r.Weekday != 1 || r.Range != "lastMonth" || r.Numbers[0] != "+31205551234" {
		t.Fatalf("%v %+v", err, r)
	}
	// A report that is not mailed needs no recipients.
	d := Report{Name: "Download", Sections: []string{"summary"}}
	if err := d.normalize(); err != nil || d.Period != ReportMonthly || d.Time != "08:00" {
		t.Fatalf("%v %+v", err, d)
	}
	ok := func() Report {
		return Report{Name: "x", Period: ReportDaily, Time: "08:00", Recipients: []string{"a@example.com"}, Sections: []string{"summary"}, Enabled: true, AttachPDF: true}
	}
	for i, mut := range []func(*Report){
		func(r *Report) { r.Period = "yearly" },
		func(r *Report) { r.Time = "25:00" },
		func(r *Report) { r.Recipients = nil },
		func(r *Report) { r.Sections = []string{"bad"} },
		func(r *Report) { r.Sections = nil },
		func(r *Report) { r.AttachPDF = false },
		func(r *Report) { r.Range = "custom"; r.From = "2026-12-01"; r.To = "2026-11-01" },
		func(r *Report) { r.Numbers = []string{"abc"} },
		func(r *Report) { r.Subject = "a\r\nBcc: x@example.com" },
	} {
		bad := ok()
		mut(&bad)
		if err := bad.normalize(); err == nil {
			t.Fatalf("case %d accepted %+v", i, bad)
		}
	}
}

func TestRangeOf(t *testing.T) {
	now := time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC) // Thursday
	for kind, want := range map[string][3]string{
		"today":     {"2026-12-03", "2026-12-04", "2026-11-26"},
		"yesterday": {"2026-12-02", "2026-12-03", "2026-11-25"},
		"thisWeek":  {"2026-11-30", "2026-12-07", "2026-11-23"},
		"lastWeek":  {"2026-11-23", "2026-11-30", "2026-11-16"},
		"thisMonth": {"2026-12-01", "2027-01-01", "2026-11-01"},
		"lastMonth": {"2026-11-01", "2026-12-01", "2026-10-01"},
	} {
		f, to, pf, _ := RangeOf(kind, "", "", now)
		if got := [3]string{f.Format(time.DateOnly), to.Format(time.DateOnly), pf.Format(time.DateOnly)}; got != want {
			t.Errorf("%s: %v, want %v", kind, got, want)
		}
	}
	f, to, pf, pt := RangeOf("custom", "2026-11-10", "2026-11-19", now)
	if f.Format(time.DateOnly) != "2026-11-10" || to.Format(time.DateOnly) != "2026-11-20" || pf.Format(time.DateOnly) != "2026-10-31" || !pt.Equal(f) {
		t.Fatalf("custom %v %v %v %v", f, to, pf, pt)
	}
}
