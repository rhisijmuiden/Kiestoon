package pbx

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Schedules of a report.
const (
	ReportDaily   = "daily"
	ReportWeekly  = "weekly"
	ReportMonthly = "monthly"
)

// Report is a saved report of the reports module: the sections it holds, the calls it covers
// and, when Enabled, the schedule on which it is mailed.
type Report struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`

	// Range is the period of a report made by hand (download): today, yesterday, thisWeek,
	// lastWeek, thisMonth, lastMonth or custom (From and To, both YYYY-MM-DD, To included).
	Range string `json:"range"`
	From  string `json:"from"`
	To    string `json:"to"`
	// Compare shows the change against the period before.
	Compare bool `json:"compare"`
	// Sections in their order, see ReportSections.
	Sections []string `json:"sections"`
	// Filters; empty means all.
	Numbers    []string `json:"numbers"`
	Queues     []int64  `json:"queues"`
	Extensions []string `json:"extensions"`
	Language   string   `json:"language"`

	// Enabled mails the report on its schedule.
	Enabled bool `json:"enabled"`
	// Period is daily (that day until the send time), weekly (the previous Monday to Sunday) or
	// monthly (the previous calendar month, sent on the 1st).
	Period string `json:"period"`
	// Time is when the report is sent (HH:MM, local time).
	Time string `json:"time"`
	// Weekday is the day a weekly report is sent (1 = Monday ... 7 = Sunday).
	Weekday int `json:"weekday"`
	// Workdays sends a daily report only Monday to Friday.
	Workdays   bool     `json:"workdays"`
	Recipients []string `json:"recipients"`
	// Subject of the mail; {period} is replaced by the period. Empty: name · period.
	Subject   string `json:"subject"`
	AttachPDF bool   `json:"attachPdf"`
	AttachCSV bool   `json:"attachCsv"`
	// SkipEmpty does not send the mail when there were no calls in the period.
	SkipEmpty bool   `json:"skipEmpty"`
	LastSent  string `json:"lastSent"`
}

// ReportSections are the parts a report can hold.
var ReportSections = []string{"summary", "perDay", "heatmap", "direction", "numbers", "employees", "queues", "missed", "quality", "oncall"}

// ReportRanges are the periods of a report made by hand.
var ReportRanges = []string{"today", "yesterday", "thisWeek", "lastWeek", "thisMonth", "lastMonth", "custom"}

var (
	hhmm    = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)
	reDigit = regexp.MustCompile(`^\+?[0-9]{2,20}$`)
	reExtNo = regexp.MustCompile(`^[0-9*#+]{1,20}$`)
)

func cleanList[T comparable](in []T, ok func(T) bool) ([]T, bool) {
	out := []T{}
	for _, v := range in {
		if !ok(v) {
			return nil, false
		}
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out, true
}

func (r *Report) normalize() error {
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" || len(r.Name) > 80 {
		return invalid("required", "name")
	}
	if r.Range == "" {
		r.Range = "lastMonth"
	}
	if !slices.Contains(ReportRanges, r.Range) {
		return invalid("invalid", "range")
	}
	if r.Range == "custom" {
		f, err1 := time.Parse(time.DateOnly, r.From)
		t, err2 := time.Parse(time.DateOnly, r.To)
		if err1 != nil {
			return invalid("invalid", "from")
		}
		if err2 != nil || t.Before(f) || t.Sub(f) > 400*24*time.Hour {
			return invalid("invalid", "to")
		}
	} else {
		r.From, r.To = "", ""
	}
	secs, ok := cleanList(r.Sections, func(s string) bool { return slices.Contains(ReportSections, s) })
	if !ok {
		return invalid("invalid", "sections")
	}
	if len(secs) == 0 {
		return invalid("required", "sections")
	}
	r.Sections = secs
	if r.Numbers, ok = cleanList(trimAll(r.Numbers), func(s string) bool { return reDigit.MatchString(s) }); !ok {
		return invalid("invalid", "numbers")
	}
	if r.Extensions, ok = cleanList(trimAll(r.Extensions), func(s string) bool { return reExtNo.MatchString(s) }); !ok {
		return invalid("invalid", "extensions")
	}
	if r.Queues, ok = cleanList(r.Queues, func(id int64) bool { return id > 0 }); !ok {
		return invalid("invalid", "queues")
	}
	if r.Language != "nl" {
		r.Language = "en"
	}
	if r.Period == "" {
		r.Period = ReportMonthly
	}
	if r.Period != ReportDaily && r.Period != ReportWeekly && r.Period != ReportMonthly {
		return invalid("invalid", "period")
	}
	if r.Time == "" {
		r.Time = "08:00"
	}
	if !hhmm.MatchString(r.Time) {
		return invalid("invalid", "time")
	}
	if r.Weekday == 0 {
		r.Weekday = 1
	}
	if r.Weekday < 1 || r.Weekday > 7 {
		return invalid("invalid", "weekday")
	}
	r.Subject = strings.TrimSpace(r.Subject)
	if len(r.Subject) > 200 || strings.ContainsAny(r.Subject, "\r\n") {
		return invalid("invalid", "subject")
	}
	clean := []string{}
	for _, m := range r.Recipients {
		m = strings.TrimSpace(m)
		if m == "" {
			continue
		}
		if a, err := mail.ParseAddress(m); err != nil || a.Address != m {
			return invalid("invalid", "recipients")
		}
		if !slices.Contains(clean, m) {
			clean = append(clean, m)
		}
	}
	if len(clean) > 20 || (r.Enabled && len(clean) == 0) {
		return invalid("required", "recipients")
	}
	r.Recipients = clean
	if r.Enabled && !r.AttachPDF && !r.AttachCSV {
		return invalid("required", "attachPdf")
	}
	return nil
}

func trimAll(in []string) []string {
	out := []string{}
	for _, s := range in {
		if s = strings.ReplaceAll(strings.TrimSpace(s), " ", ""); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// Due reports whether the report should be sent at now (local time): the send moment of today
// has passed and the report was not sent since.
func (r Report) Due(now time.Time) bool {
	if !r.Enabled {
		return false
	}
	at := r.lastMoment(now)
	if at.IsZero() || now.Before(at) {
		return false
	}
	last, err := time.Parse(time.RFC3339, r.LastSent)
	return err != nil || last.Before(at)
}

// lastMoment is the most recent planned send moment at or before the end of now's day.
func (r Report) lastMoment(now time.Time) time.Time {
	h, m := 0, 0
	if len(r.Time) == 5 {
		h, m = int(r.Time[0]-'0')*10+int(r.Time[1]-'0'), int(r.Time[3]-'0')*10+int(r.Time[4]-'0')
	}
	at := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location())
	wd := isoWeekday(now)
	switch r.Period {
	case ReportDaily:
		if r.Workdays && wd > 5 {
			return time.Time{}
		}
	case ReportWeekly:
		if wd != r.Weekday {
			return time.Time{}
		}
	case ReportMonthly:
		if now.Day() != 1 {
			return time.Time{}
		}
	}
	return at
}

// NextSend is the next moment after now the report goes out (zero when it is not scheduled).
func (r Report) NextSend(now time.Time) time.Time {
	if !r.Enabled {
		return time.Time{}
	}
	for d := 0; d <= 62; d++ {
		day := now.AddDate(0, 0, d)
		if at := r.lastMoment(day); !at.IsZero() && at.After(now) {
			return at
		}
	}
	return time.Time{}
}

func isoWeekday(t time.Time) int {
	wd := int(t.Weekday())
	if wd == 0 {
		wd = 7
	}
	return wd
}

// ScheduleRange returns the period a scheduled report sent at now covers, [from, to), and the period
// before it.
func (r Report) ScheduleRange(now time.Time) (from, to, prevFrom, prevTo time.Time) {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch r.Period {
	case ReportWeekly:
		return RangeOf("lastWeek", "", "", now)
	case ReportMonthly:
		return RangeOf("lastMonth", "", "", now)
	}
	// Daily: that day, compared with the same weekday a week earlier.
	return day, day.AddDate(0, 0, 1), day.AddDate(0, 0, -7), day.AddDate(0, 0, -6)
}

// RangeOf returns the period [from, to) of a range kind at now (local time) and the period of
// the same length before it.
func RangeOf(kind, fromDate, toDate string, now time.Time) (from, to, prevFrom, prevTo time.Time) {
	loc := now.Location()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	monday := day.AddDate(0, 0, 1-isoWeekday(day))
	first := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, loc)
	switch kind {
	case "today":
		return day, day.AddDate(0, 0, 1), day.AddDate(0, 0, -7), day.AddDate(0, 0, -6)
	case "yesterday":
		y := day.AddDate(0, 0, -1)
		return y, day, y.AddDate(0, 0, -7), y.AddDate(0, 0, -6)
	case "thisWeek":
		return monday, monday.AddDate(0, 0, 7), monday.AddDate(0, 0, -7), monday
	case "lastWeek":
		return monday.AddDate(0, 0, -7), monday, monday.AddDate(0, 0, -14), monday.AddDate(0, 0, -7)
	case "thisMonth":
		return first, first.AddDate(0, 1, 0), first.AddDate(0, -1, 0), first
	case "custom":
		f, err1 := time.ParseInLocation(time.DateOnly, fromDate, loc)
		t, err2 := time.ParseInLocation(time.DateOnly, toDate, loc)
		if err1 == nil && err2 == nil && !t.Before(f) {
			t = t.AddDate(0, 0, 1)
			days := int(t.Sub(f).Hours()/24 + 0.5)
			return f, t, f.AddDate(0, 0, -days), f
		}
	}
	return first.AddDate(0, -1, 0), first, first.AddDate(0, -2, 0), first.AddDate(0, -1, 0)
}

const reportCols = `id, name, period, time, weekday, workdays, queues, sections, recipients, language, enabled, last_sent,
	range_kind, range_from, range_to, compare, numbers, extensions, subject, attach_pdf, attach_csv, skip_empty`

func scanReport(row interface{ Scan(...any) error }) (*Report, error) {
	var r Report
	var qs, secs, rc, nums, exts string
	var wk, en, cmp, pdf, csv, skip int
	err := row.Scan(&r.ID, &r.Name, &r.Period, &r.Time, &r.Weekday, &wk, &qs, &secs, &rc, &r.Language, &en, &r.LastSent,
		&r.Range, &r.From, &r.To, &cmp, &nums, &exts, &r.Subject, &pdf, &csv, &skip)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	_ = json.Unmarshal([]byte(qs), &r.Queues)
	_ = json.Unmarshal([]byte(secs), &r.Sections)
	_ = json.Unmarshal([]byte(rc), &r.Recipients)
	_ = json.Unmarshal([]byte(nums), &r.Numbers)
	_ = json.Unmarshal([]byte(exts), &r.Extensions)
	if r.Queues == nil {
		r.Queues = []int64{}
	}
	if r.Recipients == nil {
		r.Recipients = []string{}
	}
	if r.Numbers == nil {
		r.Numbers = []string{}
	}
	if r.Extensions == nil {
		r.Extensions = []string{}
	}
	if r.Sections == nil {
		r.Sections = []string{}
	}
	r.Workdays, r.Enabled, r.Compare = wk == 1, en == 1, cmp == 1
	r.AttachPDF, r.AttachCSV, r.SkipEmpty = pdf == 1, csv == 1, skip == 1
	return &r, err
}

// Reports returns the saved reports.
func (r *Repo) Reports(ctx context.Context) ([]Report, error) {
	return queryAll(ctx, r.DB, `SELECT `+reportCols+` FROM wallboard_reports ORDER BY name`, scanReport)
}

// Report returns one saved report.
func (r *Repo) Report(ctx context.Context, id int64) (*Report, error) {
	return scanReport(r.DB.QueryRowContext(ctx, `SELECT `+reportCols+` FROM wallboard_reports WHERE id = ?`, id))
}

// NormalizeReport checks a report without saving it (for a download of an unsaved report).
func NormalizeReport(rep *Report) error {
	if strings.TrimSpace(rep.Name) == "" {
		rep.Name = "Report"
	}
	return rep.normalize()
}

// SaveReport creates or updates a report.
func (r *Repo) SaveReport(ctx context.Context, rep *Report) error {
	if err := rep.normalize(); err != nil {
		return err
	}
	j := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	args := []any{rep.Name, rep.Period, rep.Time, rep.Weekday, b2i(rep.Workdays), j(rep.Queues), j(rep.Sections), j(rep.Recipients),
		rep.Language, b2i(rep.Enabled), rep.Range, rep.From, rep.To, b2i(rep.Compare), j(rep.Numbers), j(rep.Extensions), rep.Subject,
		b2i(rep.AttachPDF), b2i(rep.AttachCSV), b2i(rep.SkipEmpty)}
	if rep.ID == 0 {
		res, err := r.DB.ExecContext(ctx, `INSERT INTO wallboard_reports(name, period, time, weekday, workdays, queues, sections,
			recipients, language, enabled, range_kind, range_from, range_to, compare, numbers, extensions, subject, attach_pdf,
			attach_csv, skip_empty) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, args...)
		if err != nil {
			return uniqueErr(err, "name")
		}
		rep.ID, _ = res.LastInsertId()
		return nil
	}
	return updateRow(ctx, r.DB, `UPDATE wallboard_reports SET name=?, period=?, time=?, weekday=?, workdays=?, queues=?, sections=?,
		recipients=?, language=?, enabled=?, range_kind=?, range_from=?, range_to=?, compare=?, numbers=?, extensions=?, subject=?,
		attach_pdf=?, attach_csv=?, skip_empty=? WHERE id=?`, append(args, rep.ID), "name")
}

// ReportSent remembers when a report was sent.
func (r *Repo) ReportSent(ctx context.Context, id int64, at time.Time) {
	_, _ = r.DB.ExecContext(ctx, `UPDATE wallboard_reports SET last_sent = ? WHERE id = ?`, at.UTC().Format(time.RFC3339), id)
}

// DeleteReport removes a report.
func (r *Repo) DeleteReport(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM wallboard_reports WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
