package api

import (
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/mail"
	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/quality"
	"github.com/rhisijmuiden/kiestoon/server/internal/report"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

// The reports module: reports put together from sections, downloaded as a PDF (or CSV) or mailed
// on a schedule. Only administrators see it.

const (
	settingReportCompany = "report_company"
	settingReportLogo    = "report_logo" // base64 PNG or JPEG
	maxReportLogo        = 512 << 10
)

func (s *Server) reportRoutes(mux *http.ServeMux, admin func(http.HandlerFunc) http.Handler) {
	mux.Handle("GET /api/reports", admin(s.reportList))
	mux.Handle("POST /api/reports", admin(s.reportSave))
	mux.Handle("PUT /api/reports/{id}", admin(s.reportSave))
	mux.Handle("DELETE /api/reports/{id}", admin(s.reportDelete))
	mux.Handle("POST /api/reports/render", admin(s.reportRender))
	mux.Handle("POST /api/reports/{id}/send", admin(s.reportSendMe))
	mux.Handle("GET /api/reports/options", admin(s.reportOptions))
	mux.Handle("PUT /api/reports/branding", admin(s.reportBrandingSave))
	mux.Handle("GET /api/reports/logo", admin(s.reportLogo))
}

type reportView struct {
	pbx.Report
	// NextSend is the next moment a scheduled report goes out (RFC 3339, empty when not scheduled).
	NextSend string `json:"nextSend"`
	// Covers describes the period the next mail covers.
	Covers string `json:"covers"`
}

func (s *Server) reportList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	list, err := s.PBX.Reports(ctx)
	if err != nil {
		s.saveErr(w, err)
		return
	}
	now := time.Now().In(s.loc(ctx))
	out := []reportView{}
	for _, rep := range list {
		out = append(out, s.viewReport(rep, now))
	}
	company, _ := store.GetSetting(ctx, s.DB, settingReportCompany, "")
	logo, _ := store.GetSetting(ctx, s.DB, settingReportLogo, "")
	writeJSON(w, http.StatusOK, map[string]any{"reports": out, "company": company, "hasLogo": logo != ""})
}

func (s *Server) viewReport(rep pbx.Report, now time.Time) reportView {
	v := reportView{Report: rep}
	if next := rep.NextSend(now); !next.IsZero() {
		v.NextSend = next.Format(time.RFC3339)
		from, to, _, _ := rep.ScheduleRange(next)
		v.Covers = report.Period(from, to, rep.Language)
	}
	return v
}

func (s *Server) reportSave(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var rep pbx.Report
	if err := decode(r, &rep); err != nil {
		writeBadBody(w, err)
		return
	}
	rep.ID = pathID(r)
	if r.Method == http.MethodPut && rep.ID == 0 {
		writeErr(w, http.StatusNotFound, "not_found")
		return
	}
	var old *pbx.Report
	if r.Method == http.MethodPut {
		o, err := s.PBX.Report(ctx, rep.ID)
		if err != nil {
			s.saveErr(w, err)
			return
		}
		old = o
		rep.LastSent = o.LastSent
	}
	if err := s.PBX.SaveReport(ctx, &rep); err != nil {
		s.saveErr(w, err)
		return
	}
	// A schedule switched on (or changed) must not send the report straight away for a moment
	// that has already passed today.
	if rep.Enabled && (old == nil || !old.Enabled || old.Period != rep.Period || old.Time != rep.Time || old.Weekday != rep.Weekday) {
		s.PBX.ReportSent(ctx, rep.ID, time.Now())
	}
	s.audit(r, "report.saved", rep.Name)
	saved, err := s.PBX.Report(ctx, rep.ID)
	if err != nil {
		s.saveErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s.viewReport(*saved, time.Now().In(s.loc(ctx))))
}

func (s *Server) reportDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.PBX.DeleteReport(r.Context(), pathID(r)); err != nil {
		s.saveErr(w, err)
		return
	}
	s.audit(r, "report.deleted", strconv.FormatInt(pathID(r), 10))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// reportRender makes the report in the body (saved or not) for its own range: ?format=pdf (default)
// or csv. ?download=1 asks the browser to save it.
func (s *Server) reportRender(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var rep pbx.Report
	if err := decode(r, &rep); err != nil {
		writeBadBody(w, err)
		return
	}
	rep.Enabled = false // a download needs no recipients
	if err := pbx.NormalizeReport(&rep); err != nil {
		s.saveErr(w, err)
		return
	}
	now := time.Now().In(s.loc(ctx))
	from, to, pf, pt := pbx.RangeOf(rep.Range, rep.From, rep.To, now)
	d, err := s.reportData(ctx, &rep, from, to, pf, pt, now)
	if err != nil {
		s.saveErr(w, err)
		return
	}
	name := reportFile(rep.Name, from)
	var body []byte
	ct := "application/pdf"
	if r.URL.Query().Get("format") == "csv" {
		body, ct, name = report.CSV(d), "text/csv; charset=utf-8", name+".csv"
	} else {
		if body, err = report.PDF(d); err != nil {
			s.Log.Warn("report pdf", "err", err)
			writeErr(w, http.StatusInternalServerError, "report_failed")
			return
		}
		name += ".pdf"
	}
	disp := "inline"
	if r.URL.Query().Get("download") == "1" {
		disp = "attachment"
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disp, name))
	h.Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}

// reportFile is a safe file name: kiestoon-<name>-<yyyy-mm-dd>.
func reportFile(name string, from time.Time) string {
	var b strings.Builder
	dash := false
	for _, c := range strings.ToLower(name) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	n := strings.Trim(b.String(), "-")
	if len(n) > 40 {
		n = strings.Trim(n[:40], "-")
	}
	if n == "" {
		n = "report"
	}
	return "kiestoon-" + n + "-" + from.Format("2006-01-02")
}

// reportData gathers the figures of a report for [from, to).
func (s *Server) reportData(ctx context.Context, rep *pbx.Report, from, to, pf, pt, now time.Time) (*report.Data, error) {
	dir, err := s.reportDirectory(ctx, from, to)
	if err != nil {
		return nil, err
	}
	company, _ := store.GetSetting(ctx, s.DB, settingReportCompany, "")
	logo64, _ := store.GetSetting(ctx, s.DB, settingReportLogo, "")
	logo, _ := base64.StdEncoding.DecodeString(logo64)
	req := &report.Request{Name: rep.Name, Company: company, Lang: rep.Language, From: from, To: to, PrevFrom: pf, PrevTo: pt,
		Compare: rep.Compare, Sections: rep.Sections, Numbers: rep.Numbers, Queues: rep.Queues, Extensions: rep.Extensions,
		Logo: logo, Generated: now}
	return report.Collect(ctx, s.DB, req, dir, quality.Load(ctx, s.DB))
}

// reportDirectory gives the report the names of extensions, queues, numbers and trunks, and who
// was on call in [from, to).
func (s *Server) reportDirectory(ctx context.Context, from, to time.Time) (*report.Directory, error) {
	dir := &report.Directory{Extensions: map[string]string{}, Queues: map[int64]report.Queue{}, Routes: map[string]string{}, Trunks: map[int64]string{}}
	exts, err := s.PBX.Extensions(ctx)
	if err != nil {
		return nil, err
	}
	for _, e := range exts {
		dir.Extensions[e.Number] = e.Name
	}
	qs, err := s.PBX.Queues(ctx)
	if err != nil {
		return nil, err
	}
	for _, q := range qs {
		dir.Queues[q.ID] = report.Queue{Name: q.Name, Target: q.Options.SLA.Target}
	}
	if ts, err := s.PBX.Trunks(ctx); err == nil {
		for _, t := range ts {
			dir.Trunks[t.ID] = t.Name
		}
	}
	if routes, err := s.PBX.InboundRoutes(ctx); err == nil {
		for _, rt := range routes {
			if rt.DID != "" {
				dir.Routes[report.Key(rt.DID)] = rt.Name
			}
		}
	}
	if nums, err := s.PBX.Numbers(ctx); err == nil {
		for _, n := range nums {
			if n.RouteName != "" {
				dir.Routes[report.Key(n.Number)] = n.RouteName
			}
		}
	}
	teams, err := s.PBX.OnCallTeams(ctx)
	if err != nil || len(teams) == 0 {
		return dir, nil
	}
	users, _ := s.PBX.Engineers(ctx)
	shifts, _ := s.PBX.OnCallShifts(ctx, 0, from)
	for i := range teams {
		t := &teams[i]
		team := report.OnCallTeam{Number: t.Number, Name: t.Name}
		hours := map[[2]int64]float64{}
		order := [][2]int64{}
		mine := []pbx.OnCallShift{}
		for _, sh := range shifts {
			if sh.TeamID == t.ID {
				mine = append(mine, sh)
			}
		}
		for _, seg := range t.Timeline(mine, from, to, from.Location()) {
			if seg.UserID == 0 || seg.Kind == "gap" {
				continue
			}
			k := [2]int64{int64(seg.Line), seg.UserID}
			if _, ok := hours[k]; !ok {
				order = append(order, k)
			}
			hours[k] += seg.End.Sub(seg.Start).Hours()
		}
		slices.SortStableFunc(order, func(a, b [2]int64) int { return int(a[0] - b[0]) })
		for _, k := range order {
			name := users[k[1]].Name
			if name == "" {
				name = "#" + strconv.FormatInt(k[1], 10)
			}
			team.Duty = append(team.Duty, report.Duty{Name: name, Line: int(k[0]), Hours: hours[k]})
		}
		dir.OnCall = append(dir.OnCall, team)
	}
	return dir, nil
}

// reportOptions lists what a report can be filtered on.
func (s *Server) reportOptions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	type opt struct {
		Value string `json:"value"`
		Label string `json:"label"`
	}
	numbers := []opt{}
	seen := map[string]bool{}
	if nums, err := s.PBX.Numbers(ctx); err == nil {
		for _, n := range nums {
			if !seen[report.Key(n.Number)] {
				seen[report.Key(n.Number)] = true
				numbers = append(numbers, opt{n.Number, n.RouteName})
			}
		}
	}
	if routes, err := s.PBX.InboundRoutes(ctx); err == nil {
		for _, rt := range routes {
			if rt.DID != "" && !seen[report.Key(rt.DID)] {
				seen[report.Key(rt.DID)] = true
				numbers = append(numbers, opt{rt.DID, rt.Name})
			}
		}
	}
	queues := []opt{}
	if qs, err := s.PBX.Queues(ctx); err == nil {
		for _, q := range qs {
			queues = append(queues, opt{strconv.FormatInt(q.ID, 10), q.Number + " · " + q.Name})
		}
	}
	exts := []opt{}
	if es, err := s.PBX.Extensions(ctx); err == nil {
		for _, e := range es {
			exts = append(exts, opt{e.Number, e.Name})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"numbers": numbers, "queues": queues, "extensions": exts, "sections": pbx.ReportSections})
}

// reportBrandingSave sets the company name and logo on the reports. logo: a data URL or base64 of
// a PNG or JPEG; "" keeps the logo, "-" removes it.
func (s *Server) reportBrandingSave(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var in struct {
		Company string `json:"company"`
		Logo    string `json:"logo"`
	}
	if err := decode(r, &in); err != nil {
		writeBadBody(w, err)
		return
	}
	in.Company = strings.TrimSpace(in.Company)
	if len(in.Company) > 80 || strings.ContainsAny(in.Company, "\r\n") {
		fieldErr(w, "company")
		return
	}
	switch in.Logo {
	case "":
	case "-":
		if err := store.SetSetting(ctx, s.DB, settingReportLogo, ""); err != nil {
			s.saveErr(w, err)
			return
		}
	default:
		raw := in.Logo
		if i := strings.Index(raw, ";base64,"); i >= 0 && strings.HasPrefix(raw, "data:") {
			raw = raw[i+8:]
		}
		b, err := base64.StdEncoding.DecodeString(raw)
		if err != nil || len(b) == 0 {
			fieldErr(w, "logo")
			return
		}
		if len(b) > maxReportLogo {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "too_large", "field": "logo"})
			return
		}
		ct := http.DetectContentType(b)
		if ct != "image/png" && ct != "image/jpeg" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid", "field": "logo"})
			return
		}
		if err := store.SetSetting(ctx, s.DB, settingReportLogo, base64.StdEncoding.EncodeToString(b)); err != nil {
			s.saveErr(w, err)
			return
		}
	}
	if err := store.SetSetting(ctx, s.DB, settingReportCompany, in.Company); err != nil {
		s.saveErr(w, err)
		return
	}
	s.audit(r, "report.branding", in.Company)
	logo, _ := store.GetSetting(ctx, s.DB, settingReportLogo, "")
	writeJSON(w, http.StatusOK, map[string]any{"company": in.Company, "hasLogo": logo != ""})
}

func (s *Server) reportLogo(w http.ResponseWriter, r *http.Request) {
	logo64, _ := store.GetSetting(r.Context(), s.DB, settingReportLogo, "")
	b, err := base64.StdEncoding.DecodeString(logo64)
	if err != nil || len(b) == 0 {
		writeErr(w, http.StatusNotFound, "not_found")
		return
	}
	ct := http.DetectContentType(b)
	if ct != "image/png" && ct != "image/jpeg" {
		writeErr(w, http.StatusNotFound, "not_found")
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

// reportSendMe sends a saved report now to the signed-in administrator, as it would be mailed on
// its schedule (the period of the schedule).
func (s *Server) reportSendMe(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rep, err := s.PBX.Report(ctx, pathID(r))
	if err != nil {
		s.saveErr(w, err)
		return
	}
	sess := sessionFrom(r)
	if sess == nil || sess.User.Email == "" {
		writeErr(w, http.StatusConflict, "no_email")
		return
	}
	if !rep.AttachPDF && !rep.AttachCSV {
		rep.AttachPDF = true
	}
	m, err := s.buildReportMail(ctx, rep, time.Now().In(s.loc(ctx)))
	if err != nil {
		s.Log.Warn("report", "name", rep.Name, "err", err)
		writeErr(w, http.StatusInternalServerError, "report_failed")
		return
	}
	if err := s.Mail.SendHTML(ctx, "report", sess.User.Email, m.subject, m.text, m.html, m.atts...); err != nil {
		writeErr(w, http.StatusBadGateway, "mail_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"to": sess.User.Email})
}

// runReports sends the reports that are due, checked every minute.
func (s *Server) runReports(ctx context.Context) {
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			s.sendDueReports(ctx, time.Now())
		}
	}
}

func (s *Server) sendDueReports(ctx context.Context, now time.Time) {
	list, err := s.PBX.Reports(ctx)
	if err != nil {
		return
	}
	local := now.In(s.loc(ctx))
	for _, rep := range list {
		if !rep.Due(local) {
			continue
		}
		// Mark first: a mail server that is down must not make the report go out every minute.
		s.PBX.ReportSent(ctx, rep.ID, now)
		m, err := s.buildReportMail(ctx, &rep, local)
		if err != nil {
			s.Log.Warn("report", "name", rep.Name, "err", err)
			continue
		}
		if m.empty && rep.SkipEmpty {
			continue
		}
		for _, to := range rep.Recipients {
			if err := s.Mail.SendHTML(ctx, "report", to, m.subject, m.text, m.html, m.atts...); err != nil {
				s.Log.Warn("report mail", "name", rep.Name, "to", to, "err", err)
			}
		}
	}
}

// logSLAAlert remembers an alert for the reports.
func (s *Server) logSLAAlert(ctx context.Context, a slaAlert, at time.Time) {
	_, _ = s.DB.ExecContext(ctx, `INSERT INTO sla_alerts(queue_id, kind, at) VALUES (?,?,?)`, a.QueueID, a.Kind, at.UTC().Format(time.RFC3339))
	_, _ = s.DB.ExecContext(ctx, `DELETE FROM sla_alerts WHERE at < ?`, at.AddDate(0, 0, -400).UTC().Format(time.RFC3339))
}

type reportMail struct {
	subject, text, html string
	atts                []mail.Attachment
	empty               bool
}

var reportMailWords = map[string]map[string]string{
	"en": {"intro": "Here is the report \"%s\" over %s.", "attached": "The report is attached as a PDF.", "csv": "The figures per call are attached as CSV.",
		"footer": "Change or stop this mail in Kiestoon under Reports.", "calls": "Total calls", "answered": "Answered", "missed": "Not answered"},
	"nl": {"intro": "Hierbij de rapportage \"%s\" over %s.", "attached": "De rapportage zit als PDF in de bijlage.", "csv": "De cijfers per gesprek zitten als CSV in de bijlage.",
		"footer": "Deze mail aanpassen of stoppen kan in Kiestoon onder Rapportages.", "calls": "Totaal gebeld", "answered": "Opgenomen", "missed": "Niet opgenomen"},
}

// buildReportMail makes the mail of a scheduled report for the period of its schedule at now.
func (s *Server) buildReportMail(ctx context.Context, rep *pbx.Report, now time.Time) (*reportMail, error) {
	from, to, pf, pt := rep.ScheduleRange(now)
	d, err := s.reportData(ctx, rep, from, to, pf, pt, now)
	if err != nil {
		return nil, err
	}
	lang := rep.Language
	wd := reportMailWords[lang]
	if wd == nil {
		wd = reportMailWords["en"]
	}
	period := report.Period(from, to, lang)
	m := &reportMail{empty: d.Cur.Calls == 0}
	m.subject = rep.Name + " · " + period
	if rep.Subject != "" {
		m.subject = strings.ReplaceAll(rep.Subject, "{period}", period)
	}
	file := reportFile(rep.Name, from)
	if rep.AttachPDF {
		b, err := report.PDF(d)
		if err != nil {
			return nil, err
		}
		m.atts = append(m.atts, mail.Attachment{Name: file + ".pdf", ContentType: "application/pdf", Data: b})
	}
	if rep.AttachCSV {
		m.atts = append(m.atts, mail.Attachment{Name: file + ".csv", ContentType: "text/csv", Data: report.CSV(d)})
	}
	esc := html.EscapeString
	intro := fmt.Sprintf(wd["intro"], rep.Name, period)
	notes := []string{}
	if rep.AttachPDF {
		notes = append(notes, wd["attached"])
	}
	if rep.AttachCSV {
		notes = append(notes, wd["csv"])
	}
	kpis := [][2]string{{wd["calls"], report.Num(d.Cur.Calls, lang)}, {wd["answered"], report.Num(d.Cur.Answered, lang)}, {wd["missed"], report.Num(d.Cur.Missed, lang)}}
	var h, t strings.Builder
	h.WriteString(`<!doctype html><html><body style="margin:0;padding:24px;background:#F4F7FB;font-family:Inter,Segoe UI,Arial,sans-serif;color:#0F172A">`)
	h.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:620px;margin:0 auto;background:#FFFFFF;border:1px solid #E2E8F0;border-radius:14px"><tr><td style="padding:28px 32px">`)
	fmt.Fprintf(&h, `<div style="font-size:12px;letter-spacing:.12em;text-transform:uppercase;color:#0891B2">Kiestoon</div><h1 style="margin:6px 0 2px;font-size:22px">%s</h1><div style="color:#526072;font-size:14px">%s</div>`, esc(rep.Name), esc(period))
	fmt.Fprintf(&h, `<p style="font-size:14px;color:#334155;margin:18px 0">%s</p>`, esc(intro))
	h.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr>`)
	fmt.Fprintf(&t, "%s\n%s\n\n%s\n\n", rep.Name, period, intro)
	for _, k := range kpis {
		fmt.Fprintf(&h, `<td style="padding:10px 12px;border:1px solid #E2E8F0;border-radius:10px;width:33%%"><div style="font-size:11px;letter-spacing:.08em;text-transform:uppercase;color:#64748B">%s</div><div style="font-size:24px;font-family:Consolas,monospace;margin-top:4px">%s</div></td>`, esc(k[0]), esc(k[1]))
		fmt.Fprintf(&t, "%s: %s\n", k[0], k[1])
	}
	h.WriteString(`</tr></table>`)
	fmt.Fprintf(&h, `<p style="font-size:13px;color:#334155;margin:18px 0 0">%s</p>`, esc(strings.Join(notes, " ")))
	fmt.Fprintf(&h, `<p style="margin:22px 0 0;padding-top:14px;border-top:1px solid #E2E8F0;font-size:12px;color:#64748B">%s · Powered by RHIS</p>`, esc(wd["footer"]))
	h.WriteString(`</td></tr></table></body></html>`)
	fmt.Fprintf(&t, "\n%s\n\n-- \n%s\n", strings.Join(notes, " "), wd["footer"])
	m.html, m.text = h.String(), t.String()
	return m, nil
}
