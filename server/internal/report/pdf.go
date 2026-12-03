package report

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	_ "image/jpeg" // logos
	_ "image/png"  // logos
	"math"
	"strings"
	"unicode/utf8"

	"github.com/signintech/gopdf"
)

//go:embed fonts/*.ttf
var fontFS embed.FS

const (
	pageW   = 595.28
	pageH   = 841.89
	margin  = 36.0
	bodyW   = pageW - 2*margin
	footerY = pageH - 40
)

type rgb struct{ r, g, b uint8 }

// House style (light, for print).
var (
	cInk     = rgb{0x0F, 0x17, 0x2A}
	cInk2    = rgb{0x33, 0x41, 0x55}
	cMuted   = rgb{0x52, 0x60, 0x72}
	cSubtle  = rgb{0x64, 0x74, 0x8B}
	cFaint   = rgb{0x94, 0xA3, 0xB8}
	cLine    = rgb{0xE2, 0xE8, 0xF0}
	cZebra   = rgb{0xF8, 0xFA, 0xFC}
	cAccent  = rgb{0x08, 0x91, 0xB2}
	cCyan    = rgb{0x22, 0xD3, 0xEE}
	cMiss    = rgb{0xF8, 0x71, 0x71}
	cDanger  = rgb{0xDC, 0x26, 0x26}
	cOK      = rgb{0x05, 0x96, 0x69}
	cWarn    = rgb{0xD9, 0x77, 0x06}
	cBand    = rgb{0x07, 0x0B, 0x14}
	cBand2   = rgb{0x0F, 0x17, 0x2A}
	cBandInk = rgb{0xE2, 0xE8, 0xF0}
	cBandSub = rgb{0x94, 0xA3, 0xB8}
	cWhite   = rgb{0xFF, 0xFF, 0xFF}
)

type doc struct {
	pdf   *gopdf.GoPdf
	d     *Data
	lang  string
	y     float64
	page  int
	logo  image.Image
	title string
	sub   string
	total int
}

func (p *doc) w(key string) string { return W(p.lang, key) }

func (p *doc) font(name string, size float64, c rgb) {
	_ = p.pdf.SetFont(name, "", size)
	p.pdf.SetTextColor(c.r, c.g, c.b)
}

func (p *doc) fill(c rgb)   { p.pdf.SetFillColor(c.r, c.g, c.b) }
func (p *doc) stroke(c rgb) { p.pdf.SetStrokeColor(c.r, c.g, c.b) }

// text writes s in a box of width w and height h at x, y with the given alignment.
func (p *doc) text(x, y, w, h float64, s string, align int) {
	p.pdf.SetX(x)
	p.pdf.SetY(y)
	_ = p.pdf.CellWithOption(&gopdf.Rect{W: w, H: h}, s, gopdf.CellOption{Align: align | gopdf.Middle})
}

func (p *doc) width(s string) float64 { w, _ := p.pdf.MeasureTextWidth(s); return w }

// fit shortens s with an ellipsis until it fits in w.
func (p *doc) fit(s string, w float64) string {
	if p.width(s) <= w {
		return s
	}
	for utf8.RuneCountInString(s) > 1 {
		r := []rune(s)
		s = string(r[:len(r)-1])
		if p.width(s+"…") <= w {
			return s + "…"
		}
	}
	return s
}

func (p *doc) rect(x, y, w, h float64, c rgb) {
	p.fill(c)
	p.pdf.RectFromUpperLeftWithStyle(x, y, w, h, "F")
}

func (p *doc) round(x, y, w, h, r float64, style string) {
	_ = p.pdf.Rectangle(x, y, x+w, y+h, style, r, 6)
}

func (p *doc) circle(cx, cy, r float64, c rgb) {
	pts := make([]gopdf.Point, 0, 48)
	for i := 0; i < 48; i++ {
		a := float64(i) / 48 * 2 * math.Pi
		pts = append(pts, gopdf.Point{X: cx + r*math.Cos(a), Y: cy + r*math.Sin(a)})
	}
	p.fill(c)
	p.pdf.Polygon(pts, "F")
}

// arc fills the ring between r1 and r2 from angle a0 to a1 (radians, 0 = top, clockwise).
func (p *doc) arc(cx, cy, r1, r2, a0, a1 float64, c rgb) {
	if a1-a0 <= 0.0001 {
		return
	}
	n := int(math.Max(4, (a1-a0)/(2*math.Pi)*72))
	pts := make([]gopdf.Point, 0, 2*n+2)
	pt := func(r, a float64) gopdf.Point { return gopdf.Point{X: cx + r*math.Sin(a), Y: cy - r*math.Cos(a)} }
	for i := 0; i <= n; i++ {
		pts = append(pts, pt(r2, a0+(a1-a0)*float64(i)/float64(n)))
	}
	for i := n; i >= 0; i-- {
		pts = append(pts, pt(r1, a0+(a1-a0)*float64(i)/float64(n)))
	}
	p.fill(c)
	p.pdf.Polygon(pts, "F")
}

func (p *doc) tri(x, y, s float64, up bool, c rgb) {
	p.fill(c)
	if up {
		p.pdf.Polygon([]gopdf.Point{{X: x, Y: y + s}, {X: x + s, Y: y + s}, {X: x + s/2, Y: y}}, "F")
	} else {
		p.pdf.Polygon([]gopdf.Point{{X: x, Y: y}, {X: x + s, Y: y}, {X: x + s/2, Y: y + s}}, "F")
	}
}

// mark draws the Kiestoon mark (size s) at x, y.
func (p *doc) mark(x, y, s float64) {
	k := s / 34
	p.stroke(cCyan)
	p.pdf.SetLineWidth(1 * k)
	p.fill(rgb{0x0E, 0x2A, 0x3A})
	p.round(x+k, y+k, 32*k, 32*k, 10*k, "FD")
	p.pdf.SetLineWidth(2 * k)
	pts := [][2]float64{{9, 17}, {12, 17}, {14, 11}, {18, 23}, {20, 17}, {25, 17}}
	for i := 1; i < len(pts); i++ {
		p.pdf.Line(x+pts[i-1][0]*k, y+pts[i-1][1]*k, x+pts[i][0]*k, y+pts[i][1]*k)
	}
}

func (p *doc) header() {
	p.page++
	p.pdf.AddPage()
	first := p.page == 1
	h := 52.0
	if first {
		h = 96
	}
	p.rect(0, 0, pageW, h, cBand)
	// A soft glow at the right, in the spirit of the interface.
	for i, a := range []float64{0.10, 0.08, 0.06, 0.04} {
		if tr, err := gopdf.NewTransparency(a, ""); err == nil {
			_ = p.pdf.SetTransparency(tr)
			p.circle(pageW-60, -10, 150-float64(i)*30, cCyan)
			p.pdf.ClearTransparency()
		}
	}
	// The glow stays inside the band.
	p.rect(0, h, pageW, 160, cWhite)
	x := margin
	if first {
		if p.logo != nil {
			b := p.logo.Bounds()
			bw, bh := float64(b.Dx()), float64(b.Dy())
			box := 44.0
			sc := math.Min(box/bw, box/bh)
			p.fill(cWhite)
			p.round(x, (h-52)/2, 52, 52, 10, "F")
			_ = p.pdf.ImageFrom(p.logo, x+26-bw*sc/2, h/2-bh*sc/2, &gopdf.Rect{W: bw * sc, H: bh * sc})
			x += 66
		}
		if p.d.Req.Company != "" {
			p.font("inter-semibold", 7.5, cCyan)
			p.text(x, 22, 300, 10, strings.ToUpper(p.d.Req.Company), gopdf.Left)
		}
		p.font("grotesk-semibold", 20, cWhite)
		p.text(x, 34, 360, 26, p.fit(p.title, 360), gopdf.Left)
		p.font("inter", 9, cBandSub)
		p.text(x, 61, 380, 14, p.fit(p.sub, 380), gopdf.Left)
	} else {
		p.font("grotesk-semibold", 11.5, cWhite)
		t := p.fit(p.title, 300)
		p.text(margin, 16, 300, 20, t, gopdf.Left)
		tw := p.width(t)
		p.font("inter", 8.5, cBandSub)
		p.text(margin+tw+8, 16, 240, 20, p.fit("· "+p.sub, 240), gopdf.Left)
	}
	ms := 22.0
	if first {
		ms = 26
	}
	p.font("grotesk-bold", ms*0.5, cWhite)
	name := "Kiestoon"
	nw := p.width(name)
	mx := pageW - margin - nw - ms - 7
	p.mark(mx, (h-ms)/2, ms)
	p.text(mx+ms+7, (h-ms)/2, nw+2, ms, name, gopdf.Left)

	// Footer.
	p.stroke(cLine)
	p.pdf.SetLineWidth(0.6)
	p.pdf.Line(margin, footerY-8, pageW-margin, footerY-8)
	p.font("inter", 7.5, cSubtle)
	p.text(margin, footerY, 200, 14, fmt.Sprintf(p.w("generated"), DateTime(p.d.Req.Generated, p.lang)), gopdf.Left)
	p.text(pageW/2-60, footerY, 120, 14, fmt.Sprintf(p.w("page"), p.page, p.total), gopdf.Center)
	// Powered by RHIS.
	_ = p.pdf.SetFont("inter", "", 6.5)
	a := "Powered by"
	aw := p.width(a)
	_ = p.pdf.SetFont("grotesk-bold", "", 9)
	bw := p.width("RHIS")
	w := aw + bw + 18
	bx := pageW - margin - w
	p.fill(rgb{0x0B, 0x11, 0x20})
	p.round(bx, footerY-1, w, 16, 4, "F")
	p.font("inter", 6.5, rgb{0xCB, 0xD5, 0xE1})
	p.text(bx+6, footerY-1, aw, 16, a, gopdf.Left)
	p.font("grotesk-bold", 9, cWhite)
	p.text(bx+aw+11, footerY-1, bw+1, 16, "RHIS", gopdf.Left)

	p.y = h + 24
}

// need starts a new page when h points do not fit on this one.
func (p *doc) need(h float64) {
	if p.y+h > footerY-20 {
		p.header()
	}
}

func (p *doc) heading(s string) {
	p.need(60)
	p.fill(cAccent)
	p.round(margin, p.y+2, 3, 11, 1.5, "F")
	p.font("grotesk-semibold", 12, cInk)
	p.text(margin+9, p.y, bodyW, 15, s, gopdf.Left)
	p.y += 22
}

func (p *doc) note(s string) {
	p.font("inter", 8.5, cSubtle)
	p.text(margin, p.y, bodyW, 14, s, gopdf.Left)
	p.y += 22
}

func (p *doc) paragraph(s string, size float64) {
	p.font("inter", size, cInk2)
	lines, _ := p.pdf.SplitTextWithWordWrap(s, bodyW)
	for _, l := range lines {
		p.need(size * 1.6)
		p.text(margin, p.y, bodyW, size*1.6, l, gopdf.Left)
		p.y += size * 1.6
	}
}

// ---- tables --------------------------------------------------------------

type col struct {
	head  string
	w     float64 // share of the body width
	right bool
	mono  bool
}

type cell struct {
	s     string
	color *rgb
	bar   float64 // 0..1: draw a small bar after the value
	sub   string  // grey text after the value
}

func (p *doc) table(cols []col, rows [][]cell) {
	sum := 0.0
	for _, c := range cols {
		sum += c.w
	}
	xs := make([]float64, len(cols))
	ws := make([]float64, len(cols))
	x := margin
	for i, c := range cols {
		xs[i], ws[i] = x, c.w/sum*bodyW
		x += ws[i]
	}
	head := func() {
		p.font("inter-medium", 6.8, cSubtle)
		for i, c := range cols {
			al := gopdf.Left
			if c.right {
				al = gopdf.Right
			}
			p.text(xs[i]+5, p.y, ws[i]-10, 16, strings.ToUpper(c.head), al)
		}
		p.stroke(cInk)
		p.pdf.SetLineWidth(1)
		p.pdf.Line(margin, p.y+17, margin+bodyW, p.y+17)
		p.y += 18
	}
	const rh = 17.0
	p.need(18 + 2*rh)
	head()
	for n, r := range rows {
		if p.y+rh > footerY-20 {
			p.header()
			head()
		}
		if n%2 == 1 {
			p.rect(margin, p.y, bodyW, rh, cZebra)
		}
		for i, c := range r {
			if i >= len(cols) {
				break
			}
			col := cols[i]
			fnt, size, color := "inter", 8.3, cInk2
			if col.mono {
				fnt, size = "mono", 8
			}
			if i == 0 && !col.mono {
				fnt, color = "inter-medium", cInk
			}
			if c.color != nil {
				color = *c.color
			}
			p.font(fnt, size, color)
			al := gopdf.Left
			if col.right {
				al = gopdf.Right
			}
			avail := ws[i] - 10
			if c.bar > 0 {
				avail -= 46
			}
			s := c.s
			if c.sub != "" {
				s = p.fit(s, avail*0.7)
				p.text(xs[i]+5, p.y, avail, rh, s, al)
				w := p.width(s)
				p.font("mono", 7.5, cFaint)
				p.text(xs[i]+5+w+4, p.y, avail-w-4, rh, p.fit(c.sub, avail-w-4), gopdf.Left)
			} else {
				p.text(xs[i]+5, p.y, avail, rh, p.fit(s, avail), al)
			}
			if c.bar > 0 {
				bx := xs[i] + ws[i] - 5 - 40
				p.fill(cLine)
				p.round(bx, p.y+rh/2-2, 40, 4, 2, "F")
				p.fill(cAccent)
				p.round(bx, p.y+rh/2-2, math.Max(4, 40*math.Min(c.bar, 1)), 4, 2, "F")
			}
		}
		p.stroke(cLine)
		p.pdf.SetLineWidth(0.6)
		p.pdf.Line(margin, p.y+rh, margin+bodyW, p.y+rh)
		p.y += rh
	}
	p.y += 20
}

func red() *rgb   { c := cDanger; return &c }
func green() *rgb { c := cOK; return &c }
func amber() *rgb { c := cWarn; return &c }

// ---- rendering -----------------------------------------------------------

func loadFonts(pdf *gopdf.GoPdf) error {
	for name, file := range map[string]string{
		"inter": "Inter-Regular.ttf", "inter-medium": "Inter-Medium.ttf", "inter-semibold": "Inter-SemiBold.ttf",
		"grotesk-semibold": "SpaceGrotesk-SemiBold.ttf", "grotesk-bold": "SpaceGrotesk-Bold.ttf",
		"mono": "JetBrainsMono-Regular.ttf", "mono-medium": "JetBrainsMono-Medium.ttf",
	} {
		b, err := fontFS.ReadFile("fonts/" + file)
		if err != nil {
			return err
		}
		if err := pdf.AddTTFFontData(name, b); err != nil {
			return fmt.Errorf("font %s: %w", file, err)
		}
	}
	return nil
}

// PDF renders the report. It is rendered twice: the first pass counts the pages for the footer.
func PDF(d *Data) ([]byte, error) {
	p, err := render(d, 0)
	if err != nil {
		return nil, err
	}
	p, err = render(d, p.page)
	if err != nil {
		return nil, err
	}
	return p.pdf.GetBytesPdf(), nil
}

func render(d *Data, total int) (*doc, error) {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4, Unit: gopdf.UnitPT})
	if err := loadFonts(pdf); err != nil {
		return nil, err
	}
	req := d.Req
	pdf.SetInfo(gopdf.PdfInfo{Title: req.Name, Subject: Period(req.From, req.To, req.Lang), Creator: "Kiestoon", Producer: "Kiestoon", CreationDate: req.Generated})
	p := &doc{pdf: pdf, d: d, lang: req.Lang, title: req.Name, total: total}
	if len(req.Logo) > 0 {
		if img, _, err := image.Decode(bytes.NewReader(req.Logo)); err == nil {
			p.logo = img
		}
	}
	p.sub = Period(req.From, req.To, req.Lang)
	if f := p.filters(); f != "" {
		p.sub += " · " + f
	}
	p.header()
	for _, s := range req.Sections {
		switch s {
		case "summary":
			p.summary()
		case "perDay":
			p.chart()
		case "heatmap":
			p.heatmap()
		case "direction":
			p.directions()
		case "numbers":
			p.numbers()
		case "employees":
			p.staff()
		case "queues":
			p.queues()
		case "missed":
			p.missed()
		case "quality":
			p.quality()
		case "oncall":
			p.oncall()
		}
	}
	return p, nil
}

func (p *doc) filters() string {
	req := p.d.Req
	parts := []string{}
	if len(req.Numbers) > 0 {
		parts = append(parts, fmt.Sprintf(p.w("filterNumbers"), strings.Join(req.Numbers, ", ")))
	}
	if len(req.Queues) > 0 {
		ns := []string{}
		for _, id := range req.Queues {
			n := p.d.Dir.Queues[id].Name
			if n == "" {
				n = "#" + itoa(int(id))
			}
			ns = append(ns, n)
		}
		parts = append(parts, fmt.Sprintf(p.w("filterQueues"), strings.Join(ns, ", ")))
	}
	if len(req.Extensions) > 0 {
		parts = append(parts, fmt.Sprintf(p.w("filterExt"), strings.Join(req.Extensions, ", ")))
	}
	return strings.Join(parts, " · ")
}

func (p *doc) summary() {
	d := p.d
	p.heading(p.w("summary"))
	p.need(150)
	type kpi struct {
		label, value string
		cur, prev    float64
		lowerBetter  bool
		secs         bool
	}
	ks := []kpi{
		{p.w("calls"), Num(d.Cur.Calls, p.lang), float64(d.Cur.Calls), float64(d.Prev.Calls), false, false},
		{p.w("answered"), Num(d.Cur.Answered, p.lang), float64(d.Cur.Answered), float64(d.Prev.Answered), false, false},
		{p.w("notAnswered"), Num(d.Cur.Missed, p.lang), float64(d.Cur.Missed), float64(d.Prev.Missed), true, false},
		{p.w("avgWait"), Dur(d.Cur.AvgWait), float64(d.Cur.AvgWait), float64(d.Prev.AvgWait), true, true},
		{p.w("talk"), Hours(d.Cur.Talk, p.lang), float64(d.Cur.Talk), float64(d.Prev.Talk), false, false},
	}
	gap := 8.0
	w := (bodyW - gap*4) / 5
	h := 58.0
	if !d.HasPrev {
		h = 46
	}
	for i, k := range ks {
		x := margin + float64(i)*(w+gap)
		p.stroke(cLine)
		p.pdf.SetLineWidth(0.8)
		p.fill(cWhite)
		p.round(x, p.y, w, h, 8, "FD")
		p.font("inter-medium", 6.3, cSubtle)
		p.text(x+9, p.y+7, w-14, 10, strings.ToUpper(k.label), gopdf.Left)
		p.font("mono-medium", 15, cInk)
		p.text(x+9, p.y+18, w-14, 20, p.fit(k.value, w-14), gopdf.Left)
		if d.HasPrev {
			diff := k.cur - k.prev
			var s string
			if k.secs {
				s = Dur(int(math.Abs(diff)))
			} else if k.prev > 0 {
				s = Dec(math.Abs(diff)*100/k.prev, p.lang) + "%"
			} else {
				s = "–"
			}
			good := (diff >= 0) != k.lowerBetter
			c := cOK
			if !good {
				c = cDanger
			}
			if diff == 0 || s == "–" {
				c = cSubtle
			}
			tx := x + 9
			if diff != 0 && s != "–" {
				p.tri(tx, p.y+43.5, 5, diff > 0, c)
				tx += 8
			}
			p.font("inter-medium", 7, c)
			p.text(tx, p.y+40, w-20, 12, s, gopdf.Left)
			sw := p.width(s)
			prev := Num(int(k.prev), p.lang)
			if k.secs {
				prev = Dur(int(k.prev))
			} else if k.label == p.w("talk") {
				prev = Hours(int(k.prev), p.lang)
			}
			p.font("inter", 7, cFaint)
			p.text(tx+sw+4, p.y+40, w-20-sw-8, 12, p.fit(fmt.Sprintf(p.w("vs"), prev), w-26-sw-8), gopdf.Left)
		}
	}
	p.y += h + 14

	// Donut with the text next to it.
	top := p.y
	cx, cy, r := margin+42, top+42, 40.0
	p.circle(cx, cy, r, cLine)
	if d.Cur.Calls > 0 {
		f := float64(d.Cur.Answered) / float64(d.Cur.Calls)
		p.arc(cx, cy, r-11, r, 0, 2*math.Pi*f, cAccent)
		p.arc(cx, cy, r-11, r, 2*math.Pi*f, 2*math.Pi, cMiss)
	}
	p.circle(cx, cy, r-11, cWhite)
	p.font("mono-medium", 12, cInk)
	p.text(cx-30, cy-11, 60, 14, Pct(d.Cur.Answered, d.Cur.Calls, p.lang), gopdf.Center)
	p.font("inter", 6.5, cSubtle)
	p.text(cx-30, cy+3, 60, 10, p.w("answeredLower"), gopdf.Center)

	tx := margin + 104
	tw := bodyW - 104
	p.font("inter", 9.5, cInk2)
	lines, _ := p.pdf.SplitTextWithWordWrap(p.story(), tw)
	ty := top + 4
	for _, l := range lines {
		p.text(tx, ty, tw, 15, l, gopdf.Left)
		ty += 15
	}
	ly := math.Max(ty+6, top+60)
	p.legend(tx, ly)
	if d.Cur.Voicemail > 0 {
		p.font("inter", 7.5, cSubtle)
		p.text(tx+190, ly, 160, 10, fmt.Sprintf("%s %s", Num(d.Cur.Voicemail, p.lang), p.w("voicemail")), gopdf.Left)
	}
	p.y = math.Max(top+90, ly+14) + 18
}

func (p *doc) legend(x, y float64) {
	for _, it := range []struct {
		c rgb
		s string
	}{{cAccent, p.w("legendA")}, {cMiss, p.w("legendM")}} {
		p.fill(it.c)
		p.round(x, y+1.5, 7, 7, 1.5, "F")
		p.font("inter", 7.5, cMuted)
		p.text(x+10, y, 80, 10, it.s, gopdf.Left)
		x += 14 + p.width(it.s) + 8
	}
}

// story is the summary in words.
func (p *doc) story() string {
	d := p.d
	l := p.lang
	var b strings.Builder
	fmt.Fprintf(&b, p.w("txtCalls"), Num(d.Cur.Calls, l))
	if d.HasPrev && d.Prev.Calls > 0 && d.Cur.Calls != d.Prev.Calls {
		diff := d.Cur.Calls - d.Prev.Calls
		pct := Dec(math.Abs(float64(diff))*100/float64(d.Prev.Calls), l) + "%"
		if diff > 0 {
			fmt.Fprintf(&b, p.w("txtMore"), pct, p.w("prevPeriod"))
		} else {
			fmt.Fprintf(&b, p.w("txtLess"), pct, p.w("prevPeriod"))
		}
	}
	b.WriteString(". ")
	if d.Cur.Calls == 0 {
		return p.w("none")
	}
	fmt.Fprintf(&b, p.w("txtAnswered"), strings.TrimSuffix(Pct(d.Cur.Answered, d.Cur.Calls, l), "%"))
	if d.Busiest.Calls > 0 {
		day := strings.Split(p.w("daysLong"), ",")[d.Busiest.Day]
		b.WriteString(" ")
		fmt.Fprintf(&b, p.w("txtBusiest"), day, d.Busiest.Hour, d.Busiest.Hour+1)
	}
	if d.Cur.Inbound > 0 {
		b.WriteString(" ")
		fmt.Fprintf(&b, p.w("txtWait"), Dur(d.Cur.AvgWait))
	}
	if n := len(d.Missed); n > 0 {
		back := 0
		for _, c := range d.Missed {
			if c.CalledBack {
				back++
			}
		}
		b.WriteString(" ")
		fmt.Fprintf(&b, p.w("txtMissed"), Num(n, l), Num(back, l))
	}
	return b.String()
}

func (p *doc) chart() {
	d := p.d
	bs := d.Buckets
	key := "perDay"
	days := d.Req.To.Sub(d.Req.From).Hours() / 24
	switch {
	case days <= 1.05:
		key = "perHour"
	case days > 190:
		key = "perMonth"
	case days > 45:
		key = "perWeek"
	}
	p.heading(p.w(key))
	const h = 120.0
	p.need(h + 40)
	p.legend(pageW-margin-170, p.y-20)
	max := 0
	for _, b := range bs {
		if n := b.Answered + b.Missed; n > max {
			max = n
		}
	}
	top := nice(max)
	ox := 24.0
	x0, y0 := margin+ox, p.y+h
	cw := bodyW - ox
	p.pdf.SetLineWidth(0.5)
	p.stroke(cLine)
	for _, f := range []float64{0, 0.5, 1} {
		y := y0 - f*h
		p.pdf.Line(x0, y, margin+bodyW, y)
		p.font("mono", 6.5, cFaint)
		p.text(margin, y-6, ox-4, 12, Num(int(float64(top)*f), p.lang), gopdf.Right)
	}
	if len(bs) > 0 {
		bw := cw / float64(len(bs))
		gap := math.Min(bw*0.28, 6)
		every := int(math.Ceil(float64(len(bs)) / 16))
		for i, b := range bs {
			x := x0 + float64(i)*bw + gap/2
			ha := float64(b.Answered) / float64(top) * h
			hm := float64(b.Missed) / float64(top) * h
			r := math.Min(2, (bw-gap)/3)
			if ha > 0 {
				p.fill(cAccent)
				p.round(x, y0-ha, bw-gap, ha, math.Min(r, ha/2), "F")
			}
			if hm > 0 {
				p.fill(cMiss)
				p.round(x, y0-ha-hm-(map[bool]float64{true: 1.2, false: 0})[ha > 0], bw-gap, hm, math.Min(r, hm/2), "F")
			}
			if i%every == 0 || i == len(bs)-1 {
				p.font("mono", 6.5, cSubtle)
				p.text(x-6, y0+3, bw-gap+12, 10, b.Label, gopdf.Center)
			}
		}
	}
	p.y += h + 32
}

// nice rounds a maximum up to a pleasant axis top.
func nice(n int) int {
	if n <= 4 {
		return 4
	}
	mag := math.Pow(10, math.Floor(math.Log10(float64(n))))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if v := m * mag; v >= float64(n) {
			return int(v)
		}
	}
	return n
}

func (p *doc) heatmap() {
	d := p.d
	p.heading(p.w("heatmap"))
	lo, hi := 8, 18
	max := 0
	for _, row := range d.Heat {
		for h, n := range row {
			if n > 0 {
				lo, hi = min(lo, h), max2(hi, h+1)
			}
			if n > max {
				max = n
			}
		}
	}
	hours := hi - lo
	lw := 26.0
	cw := (bodyW - lw) / float64(hours)
	rh := 15.0
	p.need(8*rh + 30)
	p.font("mono", 6.5, cSubtle)
	for h := lo; h < hi; h++ {
		p.text(margin+lw+float64(h-lo)*cw, p.y, cw, 10, twoDigits(h), gopdf.Center)
	}
	p.y += 12
	days := strings.Split(p.w("days"), ",")
	for wd := 0; wd < 7; wd++ {
		p.font("inter", 7, cSubtle)
		p.text(margin, p.y, lw, rh, days[wd], gopdf.Left)
		for h := lo; h < hi; h++ {
			v := 0.0
			if max > 0 {
				v = float64(d.Heat[wd][h]) / float64(max)
			}
			p.fill(mix(cWhite, cAccent, 0.07+0.93*v))
			p.round(margin+lw+float64(h-lo)*cw+1.2, p.y+1.2, cw-2.4, rh-2.4, 2.5, "F")
		}
		p.y += rh
	}
	p.y += 22
}

func max2(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func mix(a, b rgb, f float64) rgb {
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*f + 0.5) }
	return rgb{m(a.r, b.r), m(a.g, b.g), m(a.b, b.b)}
}

func (p *doc) empty(rows int) bool {
	if rows == 0 {
		p.note(p.w("noneSection"))
		return true
	}
	return false
}

func (p *doc) directions() {
	p.heading(p.w("direction"))
	l := p.lang
	rows := [][]cell{}
	for _, r := range p.d.Dirs {
		rows = append(rows, []cell{{s: p.w(r.Label)}, {s: Num(r.Calls, l)}, {s: Num(r.Answered, l)}, {s: Num(r.Missed, l), color: red()},
			{s: Dur(r.AvgTalk)}, {s: Hours(r.Talk, l)}})
	}
	p.table([]col{{p.w("direction1"), 2.2, false, false}, {p.w("calls"), 1, true, true}, {p.w("answered"), 1, true, true},
		{p.w("notAnswered"), 1.1, true, true}, {p.w("avgCall"), 1, true, true}, {p.w("talk"), 1.1, true, true}}, rows)
}

func (p *doc) numbers() {
	p.heading(p.w("numbers"))
	if p.empty(len(p.d.Numbers)) {
		return
	}
	l := p.lang
	rows := [][]cell{}
	for _, r := range p.d.Numbers {
		rows = append(rows, []cell{{s: r.Label}, {s: r.Sub}, {s: Num(r.Calls, l)}, {s: Num(r.Answered, l)}, {s: Num(r.Missed, l), color: red()},
			{s: Pct(r.Answered, r.Calls, l), bar: float64(r.Answered) / math.Max(1, float64(r.Calls))}})
	}
	p.table([]col{{p.w("number"), 1.3, false, true}, {p.w("goesTo"), 1.6, false, false}, {p.w("calls"), 0.8, true, true},
		{p.w("answered"), 0.9, true, true}, {p.w("notAnswered"), 1, true, true}, {p.w("pct"), 1.2, true, true}}, rows)
}

func (p *doc) staff() {
	p.heading(p.w("employees"))
	if p.empty(len(p.d.Staff)) {
		return
	}
	l := p.lang
	rows := [][]cell{}
	for _, r := range p.d.Staff {
		rows = append(rows, []cell{{s: r.Label, sub: r.Sub}, {s: Num(r.Calls, l)}, {s: Num(r.Answered, l)}, {s: Num(r.Missed, l), color: red()},
			{s: Num(r.Outbound, l)}, {s: Dur(r.AvgTalk)}, {s: Hours(r.Talk, l)}})
	}
	p.table([]col{{p.w("employee"), 2.2, false, false}, {p.w("rung"), 0.9, true, true}, {p.w("answered"), 0.9, true, true},
		{p.w("missedShort"), 0.8, true, true}, {p.w("outbound"), 0.8, true, true}, {p.w("avgCall"), 0.9, true, true}, {p.w("talk"), 1, true, true}}, rows)
}

func (p *doc) queues() {
	p.heading(p.w("queues"))
	if p.empty(len(p.d.Queues)) {
		return
	}
	l := p.lang
	rows := [][]cell{}
	for _, q := range p.d.Queues {
		sl := cell{s: "–"}
		if q.ServiceLevel >= 0 {
			sl = cell{s: Dec(q.ServiceLevel, l) + "%", color: green()}
			if q.ServiceLevel < 80 {
				sl.color = red()
			} else if q.ServiceLevel < 90 {
				sl.color = amber()
			}
		}
		rows = append(rows, []cell{{s: q.Name}, {s: Num(q.Offered, l)}, {s: Num(q.Answered, l)}, sl, {s: Dur(q.AvgWait)},
			{s: Num(q.Abandoned-q.ShortAbandoned, l)}, {s: Num(q.Callbacks, l)}})
	}
	p.table([]col{{p.w("queue"), 1.8, false, false}, {p.w("offered"), 0.9, true, true}, {p.w("answered"), 0.9, true, true},
		{p.w("level"), 1, true, true}, {p.w("avgWait"), 0.9, true, true}, {p.w("hungUp"), 0.9, true, true}, {p.w("calledBack"), 0.9, true, true}}, rows)
}

// MissedInPDF is how many missed calls the PDF lists; the CSV has them all.
const MissedInPDF = 40

func (p *doc) missed() {
	p.heading(p.w("missed"))
	if p.empty(len(p.d.Missed)) {
		return
	}
	l := p.lang
	loc := p.d.Req.From.Location()
	rows := [][]cell{}
	for i, c := range p.d.Missed {
		if i == MissedInPDF {
			break
		}
		res := cell{s: p.w("no"), color: red()}
		if c.CalledBack {
			res = cell{s: fmt.Sprintf(p.w("yesAfter"), short(c.After, l)), color: green()}
		}
		from := c.From
		if from == "" {
			from = "–"
		}
		vm := ""
		if c.Result == Voicemail {
			vm = p.w("toVoicemail")
		}
		rows = append(rows, []cell{{s: c.Start.In(loc).Format("02-01 15:04")}, {s: from, sub: vm}, {s: c.To}, {s: Dur(c.Wait)}, res})
	}
	p.table([]col{{p.w("time"), 1, false, true}, {p.w("caller"), 1.5, false, true}, {p.w("calledNumber"), 1.3, false, true},
		{p.w("wait"), 0.7, true, true}, {p.w("calledBack"), 1.3, false, false}}, rows)
	if n := len(p.d.Missed) - MissedInPDF; n > 0 {
		p.y -= 14
		p.note(fmt.Sprintf(p.w("more"), n))
	}
}

// short formats a delay: 12 min, 3 h 05, 2 d.
func short(s int, lang string) string {
	switch {
	case s < 3600:
		return fmt.Sprintf("%d min", max2(1, s/60))
	case s < 86400:
		return fmt.Sprintf("%d %s %02d", s/3600, W(lang, "hourUnit"), s%3600/60)
	}
	d := "d"
	if lang == "nl" {
		d = "dg"
	}
	return fmt.Sprintf("%d %s", s/86400, d)
}

func (p *doc) quality() {
	p.heading(p.w("quality"))
	o := p.d.Quality
	if o == nil || o.Total.Calls == 0 {
		p.note(p.w("noneSection"))
		return
	}
	l := p.lang
	mosColor := func(m float64) *rgb {
		switch {
		case m == 0:
			return nil
		case m < p.d.QSet.Poor:
			return red()
		case m < p.d.QSet.Poor+0.4:
			return amber()
		}
		return green()
	}
	p.paragraph(fmt.Sprintf("%s: %s · %s: %s (%s)", p.w("mos"), Dec(o.Total.MOS, l), p.w("poor"), Num(o.Total.Poor, l), Dec(o.Total.PoorPct, l)+"%"), 9.5)
	p.y += 8
	if len(o.Trunks) > 0 {
		rows := [][]cell{}
		for _, g := range o.Trunks {
			name := g.Name
			if name == "" {
				var id int64
				fmt.Sscan(g.Key, &id)
				name = p.d.Dir.Trunks[id]
			}
			if name == "" {
				name = "trunk " + g.Key
			}
			rows = append(rows, []cell{{s: name}, {s: Num(g.Legs, l)}, {s: Dec(g.MOS, l), color: mosColor(g.MOS)}, {s: Num(g.Poor, l)},
				{s: Dec(math.Max(g.RxJitter, g.TxJitter), l) + " ms"}, {s: Dec(math.Max(g.RxLoss, g.TxLoss), l) + "%"}})
		}
		p.table([]col{{p.w("trunks"), 2, false, false}, {p.w("legs"), 1, true, true}, {p.w("mos"), 1, true, true}, {p.w("poor"), 1.1, true, true},
			{p.w("jitter"), 1, true, true}, {p.w("loss"), 0.9, true, true}}, rows)
	}
	if len(o.Phones) > 0 {
		rows := [][]cell{}
		for i, g := range o.Phones {
			if i == 10 {
				break
			}
			rows = append(rows, []cell{{s: firstNonEmpty(p.d.Dir.Extensions[g.Key], g.Key), sub: g.Key}, {s: Num(g.Legs, l)},
				{s: Dec(g.MOS, l), color: mosColor(g.MOS)}, {s: Num(g.Poor, l)}, {s: Dec(math.Max(g.RxJitter, g.TxJitter), l) + " ms"},
				{s: Dec(math.Max(g.RxLoss, g.TxLoss), l) + "%"}})
		}
		p.table([]col{{p.w("phones"), 2, false, false}, {p.w("legs"), 1, true, true}, {p.w("mos"), 1, true, true}, {p.w("poor"), 1.1, true, true},
			{p.w("jitter"), 1, true, true}, {p.w("loss"), 0.9, true, true}}, rows)
	}
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}

func (p *doc) oncall() {
	p.heading(p.w("oncall"))
	if p.empty(len(p.d.OnCall)) {
		return
	}
	l := p.lang
	rows := [][]cell{}
	for _, t := range p.d.OnCall {
		rows = append(rows, []cell{{s: t.Team.Name, sub: t.Team.Number}, {s: ""}, {s: Num(t.Calls, l)}, {s: Num(t.Answered, l)},
			{s: Num(t.Calls-t.Answered, l), color: red()}})
		for _, du := range t.Team.Duty {
			line := p.w("onDuty")
			if du.Line == 2 {
				line = p.w("backup")
			}
			rows = append(rows, []cell{{s: "   " + du.Name, sub: line}, {s: Dec(du.Hours, l)}, {s: ""}, {s: ""}, {s: ""}})
		}
	}
	p.table([]col{{p.w("team"), 2.4, false, false}, {p.w("hours"), 0.8, true, true}, {p.w("calls"), 0.9, true, true},
		{p.w("answered"), 0.9, true, true}, {p.w("notAnswered"), 1, true, true}}, rows)
}
