// Package report builds the reports of the reports module: it gathers the figures of a period
// from the call detail records, the queue statistics, call quality and on-call duty, and renders
// them as a branded PDF or as CSV.
package report

import (
	"context"
	"database/sql"
	"encoding/json"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/qstats"
	"github.com/rhisijmuiden/kiestoon/server/internal/quality"
)

// Results of a call.
const (
	Answered  = "answered"
	Voicemail = "voicemail"
	Missed    = "missed"
)

// Queue is what the report needs to know of a queue.
type Queue struct {
	Name   string
	Target int // service level target in seconds
}

// Duty is the time one person was on call for a team in the period.
type Duty struct {
	Name  string
	Line  int // 1 on duty, 2 backup
	Hours float64
}

// OnCallTeam is an on-call team with its duty in the period.
type OnCallTeam struct {
	Number string
	Name   string
	Duty   []Duty
}

// Directory gives names to numbers.
type Directory struct {
	Extensions map[string]string // extension number -> name
	Queues     map[int64]Queue
	Routes     map[string]string // number key (see Key) -> where the number goes
	Trunks     map[int64]string
	OnCall     []OnCallTeam
}

// Request is what to report on.
type Request struct {
	Name     string
	Company  string
	Lang     string // en or nl
	From, To time.Time
	// PrevFrom and PrevTo is the period to compare with (when Compare).
	PrevFrom, PrevTo time.Time
	Compare          bool
	Sections         []string
	Numbers          []string
	Queues           []int64
	Extensions       []string
	Logo             []byte // PNG or JPEG, may be empty
	Generated        time.Time
}

// Has reports whether the report holds a section.
func (r *Request) Has(section string) bool { return slices.Contains(r.Sections, section) }

// Call is one call (all records with the same linked id).
type Call struct {
	ID        string
	Start     time.Time
	Direction string // inbound, outbound, internal
	From      string // caller: external number or extension
	To        string // dialled number (inbound: the number of the company)
	Result    string // answered, voicemail, missed
	Wait      int    // seconds until answered (or until the caller gave up)
	Talk      int    // seconds talked
	By        string // extension that answered
	Caller    string // extension that called (outbound, internal)
	Rung      []string
	Queues    []int64
	// CalledBack is set on missed inbound calls the caller was called back on, After seconds later.
	CalledBack bool
	After      int
}

// Totals are the headline figures of a period.
type Totals struct {
	Calls     int
	Answered  int
	Missed    int // not answered, voicemail included
	Voicemail int
	Inbound   int
	Outbound  int
	Internal  int
	AvgWait   int // seconds, answered inbound calls
	Talk      int // seconds
}

// Row is a line of a table: a label, an optional second label and figures.
type Row struct {
	Label, Sub string
	Calls      int
	Answered   int
	Missed     int
	Outbound   int
	Talk       int
	AvgTalk    int
}

// Data are the figures of a report.
type Data struct {
	Req     *Request
	Dir     *Directory
	Calls   []Call
	Cur     Totals
	Prev    Totals
	HasPrev bool
	// Buckets of the bar chart (per day, week or month).
	Buckets []Bucket
	Heat    [7][24]int // weekday (Monday first) x hour
	Busiest struct{ Day, Hour, Calls int }
	Dirs    []Row // inbound, outbound, internal
	Numbers []Row
	Staff   []Row
	Queues  []QueueRow
	QTotal  qstats.Totals
	Missed  []Call
	Quality *quality.Overview
	QSet    quality.Settings
	OnCall  []OnCallRow
}

// Bucket is one bar of the chart.
type Bucket struct {
	Start            time.Time
	Label            string
	Answered, Missed int
}

// QueueRow are the figures of a queue.
type QueueRow struct {
	Name string
	qstats.Totals
}

// OnCallRow are the figures of an on-call team.
type OnCallRow struct {
	Team     OnCallTeam
	Calls    int
	Answered int
}

var (
	reEndpoint = regexp.MustCompile(`^(?:PJSIP|SIP)/(.+)-[0-9a-f]{6,}(?:;\d)?$`)
	reTrunk    = regexp.MustCompile(`^trunk-(\d+)$`)
)

// party returns the extension of a channel, or "trunk" for a trunk, "" for anything else.
func party(ch string) string {
	m := reEndpoint.FindStringSubmatch(ch)
	if m == nil {
		return ""
	}
	if reTrunk.MatchString(m[1]) {
		return "trunk"
	}
	ep := strings.TrimSuffix(m[1], "-web")
	for _, c := range ep {
		if c < '0' || c > '9' {
			return ""
		}
	}
	return ep
}

// Key makes phone numbers comparable: the last nine digits (020 555 1234 and +31 20 555 1234
// are the same number).
func Key(n string) string {
	d := make([]byte, 0, len(n))
	for i := 0; i < len(n); i++ {
		if n[i] >= '0' && n[i] <= '9' {
			d = append(d, n[i])
		}
	}
	if len(d) > 9 {
		d = d[len(d)-9:]
	}
	return string(d)
}

type rec struct {
	uniq, linked, start, answer, end, src, dst, srcCh, dstCh, lastApp, disp, dir string
	bill                                                                         int
}

func ts(s string) time.Time { t, _ := time.Parse(time.RFC3339, s); return t }

// calls reads the calls that started in [from, to).
func calls(ctx context.Context, db *sql.DB, from, to time.Time) ([]Call, error) {
	rows, err := db.QueryContext(ctx, `SELECT uniqueid, linkedid, start_at, answer_at, end_at, billsec, src, dst, src_channel,
		dst_channel, last_app, disposition, direction FROM cdr WHERE start_at >= ? AND start_at < ? ORDER BY start_at, id`,
		from.UTC().Format(time.RFC3339), to.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := map[string][]rec{}
	order := []string{}
	for rows.Next() {
		var r rec
		if err := rows.Scan(&r.uniq, &r.linked, &r.start, &r.answer, &r.end, &r.bill, &r.src, &r.dst, &r.srcCh, &r.dstCh,
			&r.lastApp, &r.disp, &r.dir); err != nil {
			return nil, err
		}
		id := r.linked
		if id == "" {
			id = r.uniq
		}
		if _, ok := groups[id]; !ok {
			order = append(order, id)
		}
		groups[id] = append(groups[id], r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// The number the caller dialled, from the call journey when it was recorded.
	dids := map[string]string{}
	if ev, err := db.QueryContext(ctx, `SELECT linkedid, data FROM call_events WHERE kind = 'kt_in' AND at >= ? AND at < ?`,
		from.Add(-time.Minute).UTC().Format(time.RFC3339Nano), to.Add(time.Hour).UTC().Format(time.RFC3339Nano)); err == nil {
		for ev.Next() {
			var id, data string
			if ev.Scan(&id, &data) == nil {
				var d map[string]string
				if json.Unmarshal([]byte(data), &d) == nil && d["did"] != "" {
					dids[id] = d["did"]
				}
			}
		}
		ev.Close()
	}
	out := make([]Call, 0, len(order))
	for _, id := range order {
		out = append(out, build(id, groups[id], dids[id]))
	}
	return out, nil
}

func build(id string, rs []rec, did string) Call {
	first := rs[0]
	c := Call{ID: id, Start: ts(first.start), Direction: first.dir, From: first.src, To: first.dst, Result: Missed}
	if c.Direction == "" {
		c.Direction = "internal"
	}
	if c.Direction == "inbound" && did != "" {
		c.To = did
	}
	if c.Direction != "inbound" {
		if p := party(first.srcCh); p != "" && p != "trunk" {
			c.Caller, c.From = p, p
		}
	}
	var end time.Time
	var answered time.Time
	vm := false
	for _, r := range rs {
		if e := ts(r.end); e.After(end) {
			end = e
		}
		if r.lastApp == "VoiceMail" {
			vm = true
		}
		p := party(r.dstCh)
		if p == "" {
			continue
		}
		if p != "trunk" && !slices.Contains(c.Rung, p) && p != c.Caller {
			c.Rung = append(c.Rung, p)
		}
		if r.disp != "ANSWERED" || r.answer == "" {
			continue
		}
		c.Talk += r.bill
		if answered.IsZero() {
			answered = ts(r.answer)
			c.Result = Answered
			if p != "trunk" {
				c.By = p
			}
		}
	}
	if c.Result != Answered && vm {
		c.Result = Voicemail
	}
	switch {
	case !answered.IsZero():
		c.Wait = int(answered.Sub(c.Start).Seconds())
	case !end.IsZero():
		c.Wait = int(end.Sub(c.Start).Seconds())
	}
	if c.Wait < 0 {
		c.Wait = 0
	}
	return c
}

// Collect gathers the figures of a report.
func Collect(ctx context.Context, db *sql.DB, req *Request, dir *Directory, qset quality.Settings) (*Data, error) {
	if dir == nil {
		dir = &Directory{}
	}
	d := &Data{Req: req, Dir: dir, QSet: qset}
	loc := req.From.Location()

	queueOf, err := queueCalls(ctx, db, req.From.Add(-time.Hour), req.To.Add(time.Hour))
	if err != nil {
		return nil, err
	}
	cur, err := calls(ctx, db, req.From, req.To)
	if err != nil {
		return nil, err
	}
	d.Calls = filter(cur, req, queueOf)
	d.Cur = total(d.Calls)
	if req.Compare && !req.PrevFrom.IsZero() {
		pq, err := queueCalls(ctx, db, req.PrevFrom.Add(-time.Hour), req.PrevTo.Add(time.Hour))
		if err != nil {
			return nil, err
		}
		prev, err := calls(ctx, db, req.PrevFrom, req.PrevTo)
		if err != nil {
			return nil, err
		}
		d.Prev, d.HasPrev = total(filter(prev, req, pq)), true
	}
	if err := calledBack(ctx, db, d.Calls, req.To); err != nil {
		return nil, err
	}

	d.Buckets = buckets(d.Calls, req.From, req.To, req.Lang)
	for _, c := range d.Calls {
		t := c.Start.In(loc)
		wd := (int(t.Weekday()) + 6) % 7
		d.Heat[wd][t.Hour()]++
		if n := d.Heat[wd][t.Hour()]; n > d.Busiest.Calls {
			d.Busiest.Day, d.Busiest.Hour, d.Busiest.Calls = wd, t.Hour(), n
		}
	}
	d.Dirs = directions(d.Calls)
	d.Numbers = numbers(d.Calls, dir)
	d.Staff = staff(d.Calls, dir, req.Extensions)
	for _, c := range d.Calls {
		if c.Direction == "inbound" && c.Result != Answered {
			d.Missed = append(d.Missed, c)
		}
	}
	sort.SliceStable(d.Missed, func(i, j int) bool { return d.Missed[i].Start.After(d.Missed[j].Start) })

	if req.Has("queues") {
		if err := d.queues(ctx, db); err != nil {
			return nil, err
		}
	}
	if req.Has("quality") {
		legs, err := (&quality.Store{DB: db}).Between(ctx, req.From, req.To)
		if err != nil {
			return nil, err
		}
		o := quality.Summarize(legs, req.From, req.To.Sub(req.From), 1, qset)
		d.Quality = &o
	}
	if req.Has("oncall") {
		for _, t := range dir.OnCall {
			d.OnCall = append(d.OnCall, OnCallRow{Team: t})
		}
		// A call counts for a team when any of its records dialled the team number.
		if err := d.onCallDialled(ctx, db); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// onCallDialled counts calls of which any record dialled an on-call team number.
func (d *Data) onCallDialled(ctx context.Context, db *sql.DB) error {
	if len(d.OnCall) == 0 {
		return nil
	}
	byID := map[string]*Call{}
	for i := range d.Calls {
		byID[d.Calls[i].ID] = &d.Calls[i]
	}
	rows, err := db.QueryContext(ctx, `SELECT COALESCE(NULLIF(linkedid,''), uniqueid), dst FROM cdr WHERE start_at >= ? AND start_at < ?`,
		d.Req.From.UTC().Format(time.RFC3339), d.Req.To.UTC().Format(time.RFC3339))
	if err != nil {
		return err
	}
	defer rows.Close()
	seen := map[string]map[int]bool{}
	for rows.Next() {
		var id, dst string
		if rows.Scan(&id, &dst) != nil {
			continue
		}
		c := byID[id]
		if c == nil {
			continue
		}
		for i := range d.OnCall {
			if d.OnCall[i].Team.Number == dst {
				if seen[id] == nil {
					seen[id] = map[int]bool{}
				}
				seen[id][i] = true
			}
		}
	}
	for id, teams := range seen {
		for i := range teams {
			d.OnCall[i].Calls++
			if byID[id].Result == Answered {
				d.OnCall[i].Answered++
			}
		}
	}
	return rows.Err()
}

// queueCalls maps linked ids to the queues the call went through.
func queueCalls(ctx context.Context, db *sql.DB, from, to time.Time) (map[string][]int64, error) {
	rows, err := db.QueryContext(ctx, `SELECT COALESCE(NULLIF(linkedid,''), uniqueid), queue_id FROM queue_calls WHERE joined_at >= ? AND joined_at < ?`,
		from.UTC().Format(time.RFC3339), to.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]int64{}
	for rows.Next() {
		var id string
		var q int64
		if rows.Scan(&id, &q) == nil && !slices.Contains(out[id], q) {
			out[id] = append(out[id], q)
		}
	}
	return out, rows.Err()
}

func filter(cs []Call, req *Request, queueOf map[string][]int64) []Call {
	nums := map[string]bool{}
	for _, n := range req.Numbers {
		nums[Key(n)] = true
	}
	out := []Call{}
	for _, c := range cs {
		c.Queues = queueOf[c.ID]
		if len(nums) > 0 && (c.Direction != "inbound" || !nums[Key(c.To)]) {
			continue
		}
		if len(req.Queues) > 0 && !slices.ContainsFunc(c.Queues, func(q int64) bool { return slices.Contains(req.Queues, q) }) {
			continue
		}
		if len(req.Extensions) > 0 && !slices.ContainsFunc(req.Extensions, func(e string) bool {
			return c.By == e || c.Caller == e || slices.Contains(c.Rung, e)
		}) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func total(cs []Call) Totals {
	var t Totals
	wait, waited := 0, 0
	for _, c := range cs {
		t.Calls++
		switch c.Direction {
		case "inbound":
			t.Inbound++
		case "outbound":
			t.Outbound++
		default:
			t.Internal++
		}
		switch c.Result {
		case Answered:
			t.Answered++
			if c.Direction == "inbound" {
				wait += c.Wait
				waited++
			}
		case Voicemail:
			t.Voicemail++
			t.Missed++
		default:
			t.Missed++
		}
		t.Talk += c.Talk
	}
	if waited > 0 {
		t.AvgWait = (wait + waited/2) / waited
	}
	return t
}

// calledBack marks the missed inbound calls of which the caller was called back (an outbound
// call to the same number later, up to a day after the period).
func calledBack(ctx context.Context, db *sql.DB, cs []Call, to time.Time) error {
	first := time.Time{}
	for _, c := range cs {
		if c.Direction == "inbound" && c.Result != Answered && (first.IsZero() || c.Start.Before(first)) {
			first = c.Start
		}
	}
	if first.IsZero() {
		return nil
	}
	rows, err := db.QueryContext(ctx, `SELECT start_at, dst FROM cdr WHERE direction = 'outbound' AND start_at >= ? AND start_at < ? ORDER BY start_at`,
		first.UTC().Format(time.RFC3339), to.Add(24*time.Hour).UTC().Format(time.RFC3339))
	if err != nil {
		return err
	}
	defer rows.Close()
	out := map[string][]time.Time{}
	for rows.Next() {
		var at, dst string
		if rows.Scan(&at, &dst) == nil {
			if k := Key(dst); len(k) >= 6 {
				out[k] = append(out[k], ts(at))
			}
		}
	}
	for i := range cs {
		c := &cs[i]
		if c.Direction != "inbound" || c.Result == Answered {
			continue
		}
		for _, at := range out[Key(c.From)] {
			if at.After(c.Start) {
				c.CalledBack, c.After = true, int(at.Sub(c.Start).Seconds())
				break
			}
		}
	}
	return rows.Err()
}

var (
	monthsNL = []string{"jan", "feb", "mrt", "apr", "mei", "jun", "jul", "aug", "sep", "okt", "nov", "dec"}
	monthsEN = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
)

// buckets splits the period in days (up to 45 days), weeks (up to 26 weeks) or months.
func buckets(cs []Call, from, to time.Time, lang string) []Bucket {
	days := int(to.Sub(from).Hours()/24 + 0.5)
	var out []Bucket
	months := monthsEN
	if lang == "nl" {
		months = monthsNL
	}
	switch {
	case days <= 1:
		for h := 0; h < 24; h++ {
			out = append(out, Bucket{Start: from.Add(time.Duration(h) * time.Hour), Label: twoDigits(h)})
		}
	case days <= 45:
		for t := from; t.Before(to); t = t.AddDate(0, 0, 1) {
			out = append(out, Bucket{Start: t, Label: itoa(t.Day())})
		}
	case days <= 190:
		t := from.AddDate(0, 0, 1-(int(from.Weekday())+6)%7-1)
		t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, from.Location())
		for ; t.Before(to); t = t.AddDate(0, 0, 7) {
			_, wk := t.AddDate(0, 0, 3).ISOWeek()
			out = append(out, Bucket{Start: t, Label: itoa(wk)})
		}
	default:
		t := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, from.Location())
		for ; t.Before(to); t = t.AddDate(0, 1, 0) {
			out = append(out, Bucket{Start: t, Label: months[t.Month()-1]})
		}
	}
	for _, c := range cs {
		i := sort.Search(len(out), func(i int) bool { return out[i].Start.After(c.Start) }) - 1
		if i < 0 {
			continue
		}
		if c.Result == Answered {
			out[i].Answered++
		} else {
			out[i].Missed++
		}
	}
	return out
}

func directions(cs []Call) []Row {
	rows := []Row{{Label: "inbound"}, {Label: "outbound"}, {Label: "internal"}}
	for _, c := range cs {
		i := 2
		switch c.Direction {
		case "inbound":
			i = 0
		case "outbound":
			i = 1
		}
		rows[i].Calls++
		rows[i].Talk += c.Talk
		if c.Result == Answered {
			rows[i].Answered++
		} else {
			rows[i].Missed++
		}
	}
	for i := range rows {
		if rows[i].Answered > 0 {
			rows[i].AvgTalk = rows[i].Talk / rows[i].Answered
		}
	}
	return rows
}

func numbers(cs []Call, dir *Directory) []Row {
	by := map[string]*Row{}
	order := []string{}
	for _, c := range cs {
		if c.Direction != "inbound" {
			continue
		}
		k := Key(c.To)
		r := by[k]
		if r == nil {
			r = &Row{Label: c.To, Sub: dir.Routes[k]}
			by[k] = r
			order = append(order, k)
		}
		r.Calls++
		r.Talk += c.Talk
		if c.Result == Answered {
			r.Answered++
		} else {
			r.Missed++
		}
	}
	out := make([]Row, 0, len(order))
	for _, k := range order {
		out = append(out, *by[k])
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Calls > out[j].Calls })
	return out
}

func staff(cs []Call, dir *Directory, only []string) []Row {
	by := map[string]*Row{}
	get := func(ext string) *Row {
		if len(only) > 0 && !slices.Contains(only, ext) {
			return nil
		}
		r := by[ext]
		if r == nil {
			r = &Row{Label: dir.Extensions[ext], Sub: ext}
			if r.Label == "" {
				r.Label, r.Sub = ext, ""
			}
			by[ext] = r
		}
		return r
	}
	answeredTalk := map[string]int{}
	for _, c := range cs {
		for _, e := range c.Rung {
			if r := get(e); r != nil {
				r.Calls++
				if c.Result != Answered {
					r.Missed++
				}
			}
		}
		if c.By != "" {
			if r := get(c.By); r != nil {
				r.Answered++
				r.Talk += c.Talk
				answeredTalk[c.By]++
			}
		}
		if c.Caller != "" {
			if r := get(c.Caller); r != nil {
				if c.Direction == "outbound" {
					r.Outbound++
				}
				if c.Result == Answered && c.By != c.Caller {
					r.Talk += c.Talk
					answeredTalk[c.Caller]++
				}
			}
		}
	}
	out := make([]Row, 0, len(by))
	for ext, r := range by {
		if n := answeredTalk[ext]; n > 0 {
			r.AvgTalk = r.Talk / n
		}
		out = append(out, *r)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Calls+out[i].Outbound, out[j].Calls+out[j].Outbound
		if a != b {
			return a > b
		}
		return out[i].Label < out[j].Label
	})
	return out
}

func (d *Data) queues(ctx context.Context, db *sql.DB) error {
	all, err := (&qstats.Store{DB: db}).Calls(ctx, d.Req.From, d.Req.To)
	if err != nil {
		return err
	}
	keep := []qstats.Call{}
	for _, c := range all {
		if len(d.Req.Queues) == 0 || slices.Contains(d.Req.Queues, c.QueueID) {
			keep = append(keep, c)
		}
	}
	target := func(id int64) int { return d.Dir.Queues[id].Target }
	sum := qstats.Summarize(keep, target, d.Req.From.Location())
	d.QTotal = qstats.Total(keep, target)
	for id, t := range sum.Queues {
		name := d.Dir.Queues[id].Name
		if name == "" {
			name = "#" + itoa(int(id))
		}
		d.Queues = append(d.Queues, QueueRow{Name: name, Totals: *t})
	}
	sort.Slice(d.Queues, func(i, j int) bool { return d.Queues[i].Offered > d.Queues[j].Offered })
	return nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}
