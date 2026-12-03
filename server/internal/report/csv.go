package report

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"strings"
	"time"
)

// csvSafe keeps spreadsheet programs from running a cell as a formula.
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// CSV renders the raw figures: one row per call, so every section can be redone in a spreadsheet.
func CSV(d *Data) []byte {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	loc := d.Req.From.Location()
	_ = w.Write([]string{"start", "direction", "from", "to", "destination", "result", "wait", "talk", "answered_by", "caller_extension",
		"rung", "queues", "called_back", "called_back_after"})
	for _, c := range d.Calls {
		qs := []string{}
		for _, q := range c.Queues {
			n := d.Dir.Queues[q].Name
			if n == "" {
				n = strconv.FormatInt(q, 10)
			}
			qs = append(qs, n)
		}
		dest := ""
		if c.Direction == "inbound" {
			dest = d.Dir.Routes[Key(c.To)]
		}
		back, after := "", ""
		if c.Direction == "inbound" && c.Result != Answered {
			back = "no"
			if c.CalledBack {
				back, after = "yes", strconv.Itoa(c.After)
			}
		}
		_ = w.Write([]string{c.Start.In(loc).Format(time.DateTime), c.Direction, csvSafe(c.From), csvSafe(c.To), csvSafe(dest), c.Result,
			strconv.Itoa(c.Wait), strconv.Itoa(c.Talk), c.By, c.Caller, strings.Join(c.Rung, " "), csvSafe(strings.Join(qs, "; ")), back, after})
	}
	w.Flush()
	return b.Bytes()
}
