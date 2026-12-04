package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func (c *client) post(path string, body any) (int, http.Header, []byte) {
	c.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", c.url+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range c.hdr {
		req.Header.Set(k, v)
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, out
}

func TestReports(t *testing.T) {
	c, s := adminClient(t)
	ctx := context.Background()
	mustDo(t, c, "POST", "/api/pbx/queues", map[string]any{"number": "701", "name": "Support", "enabled": true}, 200)
	// Two calls today: one answered by 201, one missed.
	// Both calls fall today in local time, also when the test runs shortly after midnight.
	now := time.Now()
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	t1, t2 := now.Add(-2*time.Hour), now.Add(-time.Hour)
	if t1.Before(midnight) {
		t1, t2 = midnight.Add(now.Sub(midnight)/3), midnight.Add(2*now.Sub(midnight)/3)
	}
	t1, t2 = t1.UTC(), t2.UTC()
	for i, r := range [][]any{
		{"a1", "a", t1, "0612345678", "0205551234", "PJSIP/trunk-1-00000001", "PJSIP/201-00000002", "ANSWERED", "inbound", 60},
		{"b1", "b", t2, "0687654321", "0205551234", "PJSIP/trunk-1-00000003", "PJSIP/201-00000004", "NO ANSWER", "inbound", 0},
	} {
		at := r[2].(time.Time).Format(time.RFC3339)
		ans := ""
		if r[7] == "ANSWERED" {
			ans = r[2].(time.Time).Add(5 * time.Second).Format(time.RFC3339)
		}
		if _, err := s.DB.ExecContext(ctx, `INSERT INTO cdr(uniqueid, linkedid, start_at, answer_at, end_at, billsec, src, dst, src_channel,
			dst_channel, last_app, disposition, direction) VALUES (?,?,?,?,?,?,?,?,?,?,'Dial',?,?)`, r[0], r[1], at, ans, at, r[9], r[3], r[4], r[5], r[6], r[7], r[8]); err != nil {
			t.Fatal(i, err)
		}
	}

	// Download without saving.
	spec := map[string]any{"name": "Today", "range": "today", "sections": []string{"summary", "perDay", "employees", "missed"}, "language": "nl"}
	code, hdr, body := c.post("/api/reports/render", spec)
	if code != 200 || hdr.Get("Content-Type") != "application/pdf" || !bytes.HasPrefix(body, []byte("%PDF-")) {
		t.Fatalf("render: %d %s %.200s", code, hdr.Get("Content-Type"), body)
	}
	if !strings.Contains(hdr.Get("Content-Disposition"), "kiestoon-today-") {
		t.Fatalf("file name %s", hdr.Get("Content-Disposition"))
	}
	code, _, body = c.post("/api/reports/render?format=csv&download=1", spec)
	if code != 200 || strings.Count(string(body), "\n") != 3 || !strings.Contains(string(body), ",missed,") {
		t.Fatalf("csv: %d %s", code, body)
	}
	mustDo(t, c, "POST", "/api/reports/render", map[string]any{"name": "x", "sections": []string{"nope"}}, 400)

	// Saved, scheduled report.
	mustDo(t, c, "POST", "/api/reports", map[string]any{"name": "Daily", "period": "daily", "time": "08:00", "enabled": true, "sections": []string{"summary"}, "attachPdf": true}, 400)
	r := mustDo(t, c, "POST", "/api/reports", map[string]any{"name": "Daily", "period": "daily", "time": "23:59", "enabled": true,
		"sections": []string{"summary", "queues", "missed"}, "recipients": []string{"lead@example.com"}, "language": "nl", "attachPdf": true,
		"subject": "Dag {period}"}, 200)
	if r["lastSent"] == "" || r["nextSend"] == "" || r["covers"] == "" {
		t.Fatalf("saved %v", r)
	}
	list := mustDo(t, c, "GET", "/api/reports", nil, 200)
	if n := len(list["reports"].([]any)); n != 1 {
		t.Fatalf("list %v", list)
	}
	id := int64(r["id"].(float64))
	rep, _ := s.PBX.Report(ctx, id)
	m, err := s.buildReportMail(ctx, rep, time.Now().In(s.loc(ctx)))
	if err != nil || !strings.HasPrefix(m.subject, "Dag ") || len(m.atts) != 1 || m.atts[0].ContentType != "application/pdf" || !strings.Contains(m.html, "Powered by RHIS") {
		t.Fatalf("mail %v %+v", err, m)
	}
	// The admin has no e-mail address: "send to me" says so.
	mustDo(t, c, "POST", fmt.Sprintf("/api/reports/%d/send", id), map[string]any{}, 409)

	// The scheduler marks a due report as sent, also when the mail server is off.
	if _, err := s.DB.ExecContext(ctx, `UPDATE wallboard_reports SET time = '00:00', last_sent = ''`); err != nil {
		t.Fatal(err)
	}
	s.sendDueReports(ctx, time.Now())
	if rep, _ = s.PBX.Report(ctx, id); rep.LastSent == "" {
		t.Fatal("not marked as sent")
	}

	// Branding: company name and logo.
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for x := 0; x < 40; x++ {
		img.Set(x, 10, color.RGBA{8, 145, 178, 255})
	}
	var pb bytes.Buffer
	_ = png.Encode(&pb, img)
	b := mustDo(t, c, "PUT", "/api/reports/branding", map[string]any{"company": "Voorbeeld B.V.", "logo": "data:image/png;base64," + base64.StdEncoding.EncodeToString(pb.Bytes())}, 200)
	if b["hasLogo"] != true {
		t.Fatalf("branding %v", b)
	}
	mustDo(t, c, "PUT", "/api/reports/branding", map[string]any{"company": "x", "logo": base64.StdEncoding.EncodeToString([]byte("<svg/>"))}, 400)
	if code, ct := c.raw("GET", "/api/reports/logo"); code != 200 || !strings.HasPrefix(ct, "\x89PNG") {
		t.Fatalf("logo %d", code)
	}
	if code, _, body = c.post("/api/reports/render", spec); code != 200 || len(body) < 10000 {
		t.Fatalf("render with logo: %d", code)
	}
	opts := mustDo(t, c, "GET", "/api/reports/options", nil, 200)
	if len(opts["queues"].([]any)) != 1 {
		t.Fatalf("options %v", opts)
	}
	mustDo(t, c, "DELETE", fmt.Sprintf("/api/reports/%d", id), map[string]any{}, 200)
}
