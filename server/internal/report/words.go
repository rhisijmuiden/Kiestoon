package report

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

var words = map[string]map[string]string{
	"en": {
		"summary": "Summary", "perDay": "Calls per day", "perWeek": "Calls per week", "perMonth": "Calls per month", "perHour": "Calls per hour",
		"heatmap": "Busiest moments", "direction": "Inbound, outbound and internal", "numbers": "Per incoming number",
		"employees": "Per employee", "queues": "Per queue", "missed": "Missed calls", "quality": "Call quality", "oncall": "On-call",
		"calls": "Total calls", "answered": "Answered", "notAnswered": "Not answered", "avgWait": "Avg. wait", "talk": "Total talk time",
		"vs": "vs. %s", "prevPeriod": "the period before", "answeredLower": "answered", "voicemail": "to voicemail",
		"inbound": "Inbound", "outbound": "Outbound", "internal": "Internal", "direction1": "Direction", "avgCall": "Avg. call",
		"number": "Number", "goesTo": "Goes to", "pct": "%", "employee": "Employee", "rung": "Received", "missedShort": "Missed",
		"queue": "Queue", "offered": "Offered", "level": "Service level", "hungUp": "Hung up", "calledBack": "Called back",
		"time": "Time", "caller": "Caller", "calledNumber": "Called number", "wait": "Wait", "result": "Result",
		"yesAfter": "yes, after %s", "no": "no", "toVoicemail": "voicemail", "more": "… and %d more missed calls (full list in the CSV)",
		"none": "No calls in this period.", "noneSection": "Nothing to show in this period.",
		"generated": "Generated on %s", "page": "Page %d of %d", "at": "at",
		"mos": "Avg. MOS", "poor": "Poor calls", "trunks": "Trunks", "phones": "Weakest phones", "name": "Name", "legs": "Calls", "jitter": "Jitter", "loss": "Loss",
		"team": "Team", "onDuty": "On duty", "backup": "Backup", "hours": "Hours",
		"txtCalls": "In this period there were %s calls", "txtMore": ", %s more than %s", "txtLess": ", %s fewer than %s",
		"txtAnswered": "%s%% were answered.", "txtBusiest": "The busiest time was %s between %02d:00 and %02d:00.",
		"txtWait": "The average wait was %s.", "txtMissed": "%s calls were not answered, %s of them were called back.",
		"filterNumbers": "Numbers: %s", "filterQueues": "Queues: %s", "filterExt": "Employees: %s",
		"days": "Mon,Tue,Wed,Thu,Fri,Sat,Sun", "daysLong": "Monday,Tuesday,Wednesday,Thursday,Friday,Saturday,Sunday",
		"weekLabel": "Week %d", "legendA": "Answered", "legendM": "Not answered", "hourUnit": "h",
	},
	"nl": {
		"summary": "Samenvatting", "perDay": "Gesprekken per dag", "perWeek": "Gesprekken per week", "perMonth": "Gesprekken per maand", "perHour": "Gesprekken per uur",
		"heatmap": "Drukste momenten", "direction": "Inkomend, uitgaand en intern", "numbers": "Per inkomend nummer",
		"employees": "Per medewerker", "queues": "Per wachtrij", "missed": "Gemiste gesprekken", "quality": "Gesprekskwaliteit", "oncall": "Storingsdienst",
		"calls": "Totaal gebeld", "answered": "Opgenomen", "notAnswered": "Niet opgenomen", "avgWait": "Gem. wachttijd", "talk": "Totale beltijd",
		"vs": "t.o.v. %s", "prevPeriod": "de periode ervoor", "answeredLower": "opgenomen", "voicemail": "naar voicemail",
		"inbound": "Inkomend", "outbound": "Uitgaand", "internal": "Intern", "direction1": "Richting", "avgCall": "Gem. gesprek",
		"number": "Nummer", "goesTo": "Gaat naar", "pct": "%", "employee": "Medewerker", "rung": "Ontvangen", "missedShort": "Gemist",
		"queue": "Wachtrij", "offered": "Aangeboden", "level": "Servicelevel", "hungUp": "Opgehangen", "calledBack": "Teruggebeld",
		"time": "Tijd", "caller": "Beller", "calledNumber": "Gebeld naar", "wait": "Wachttijd", "result": "Resultaat",
		"yesAfter": "ja, na %s", "no": "nee", "toVoicemail": "voicemail", "more": "… en nog %d gemiste gesprekken (volledige lijst in de CSV)",
		"none": "Geen gesprekken in deze periode.", "noneSection": "Niets te tonen in deze periode.",
		"generated": "Gemaakt op %s", "page": "Pagina %d van %d", "at": "om",
		"mos": "Gem. MOS", "poor": "Slechte gesprekken", "trunks": "Trunks", "phones": "Zwakste toestellen", "name": "Naam", "legs": "Gesprekken", "jitter": "Jitter", "loss": "Verlies",
		"team": "Team", "onDuty": "Dienst", "backup": "Reserve", "hours": "Uren",
		"txtCalls": "In deze periode is er %s keer gebeld", "txtMore": ", %s meer dan %s", "txtLess": ", %s minder dan %s",
		"txtAnswered": "%s%% is opgenomen.", "txtBusiest": "Het drukst was het op %s tussen %02d:00 en %02d:00.",
		"txtWait": "De gemiddelde wachttijd was %s.", "txtMissed": "%s gesprekken zijn niet opgenomen, daarvan zijn er %s teruggebeld.",
		"filterNumbers": "Nummers: %s", "filterQueues": "Wachtrijen: %s", "filterExt": "Medewerkers: %s",
		"days": "ma,di,wo,do,vr,za,zo", "daysLong": "maandag,dinsdag,woensdag,donderdag,vrijdag,zaterdag,zondag",
		"weekLabel": "Week %d", "legendA": "Opgenomen", "legendM": "Niet opgenomen", "hourUnit": "u",
	},
}

var monthsLongNL = []string{"januari", "februari", "maart", "april", "mei", "juni", "juli", "augustus", "september", "oktober", "november", "december"}

// W returns a word of the report language.
func W(lang, key string) string {
	if lang != "nl" {
		lang = "en"
	}
	if s, ok := words[lang][key]; ok {
		return s
	}
	return words["en"][key]
}

// Num formats a whole number with a thousands separator.
func Num(n int, lang string) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	sep := ","
	if lang == "nl" {
		sep = "."
	}
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// Dec formats a number with one decimal.
func Dec(v float64, lang string) string {
	s := strconv.FormatFloat(v, 'f', 1, 64)
	if lang == "nl" {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

// Pct is part of all as a percentage with one decimal ("–" when all is 0).
func Pct(part, all int, lang string) string {
	if all == 0 {
		return "–"
	}
	return Dec(float64(part)*100/float64(all), lang) + "%"
}

// Dur formats seconds as m:ss, or h:mm:ss from an hour.
func Dur(s int) string {
	if s < 0 {
		s = 0
	}
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s%3600/60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// Hours formats seconds as "12 h 05" / "12 u 05".
func Hours(s int, lang string) string {
	return fmt.Sprintf("%d %s %02d", s/3600, W(lang, "hourUnit"), s%3600/60)
}

// Date formats a day as "3 December 2026" / "3 december 2026".
func Date(t time.Time, lang string, year bool) string {
	if lang == "nl" {
		s := fmt.Sprintf("%d %s", t.Day(), monthsLongNL[t.Month()-1])
		if year {
			s += fmt.Sprintf(" %d", t.Year())
		}
		return s
	}
	if year {
		return t.Format("2 January 2006")
	}
	return t.Format("2 January")
}

// DateTime formats a moment for the footer.
func DateTime(t time.Time, lang string) string {
	return Date(t, lang, true) + " " + W(lang, "at") + " " + t.Format("15:04")
}

// Period describes [from, to): "November 2026", "week 46 (9 – 15 November 2026)", "3 December 2026"
// or "1 November – 15 December 2026".
func Period(from, to time.Time, lang string) string {
	last := to.AddDate(0, 0, -1)
	if !to.After(from) {
		last = from
	}
	switch {
	case from.Day() == 1 && to.Day() == 1 && from.AddDate(0, 1, 0).Equal(to):
		if lang == "nl" {
			return fmt.Sprintf("%s %d", monthsLongNL[from.Month()-1], from.Year())
		}
		return from.Format("January 2006")
	case from.Equal(last) || to.Sub(from) <= 24*time.Hour+time.Hour && last.YearDay() == from.YearDay():
		day := strings.Split(W(lang, "daysLong"), ",")[(int(from.Weekday())+6)%7]
		return day + " " + Date(from, lang, true)
	case from.Weekday() == time.Monday && from.AddDate(0, 0, 7).Equal(to):
		_, wk := from.ISOWeek()
		return fmt.Sprintf(W(lang, "weekLabel"), wk) + " · " + Date(from, lang, false) + " – " + Date(last, lang, true)
	}
	if from.Year() == last.Year() {
		return Date(from, lang, false) + " – " + Date(last, lang, true)
	}
	return Date(from, lang, true) + " – " + Date(last, lang, true)
}
