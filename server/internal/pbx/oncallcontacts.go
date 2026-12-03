package pbx

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/mail"
	"strconv"
	"strings"
	"time"
)

// ---- on-call external numbers -------------------------------------------------

// An external number is on call without a user account: a monitoring centre, a subcontractor
// or a service line. It has one or more phone numbers that ring together or one after another.
// Rotations, shifts and escalation steps name it as an engineer with a negative id (-contact id),
// so the resolver and the dialplan treat it like any colleague.

// OnCallNumber is one phone number of an external number.
type OnCallNumber struct {
	Label  string `json:"label"`
	Number string `json:"number"`
}

// OnCallContact is an external number.
type OnCallContact struct {
	ID          int64          `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Numbers     []OnCallNumber `json:"numbers"`
	// RingMode: together (all numbers at once) or sequential (one after another).
	RingMode string `json:"ringMode"`
	// Email gets the reminders, the calendar link and missed-call mails (optional).
	Email      string `json:"email"`
	Language   string `json:"language"`
	LastTestAt string `json:"lastTestAt"`
	LastTestOK bool   `json:"lastTestOk"`
	// UsedIn lists the teams that use it (filled for the list).
	UsedIn []int64 `json:"usedIn"`
}

// ContactEngineerID is the id an external number has in rotations, shifts and steps.
func ContactEngineerID(id int64) int64 { return -id }

const ocContactCols = `id, name, description, numbers, ring_mode, email, language, last_test_at, last_test_ok`

func scanOCContact(row interface{ Scan(...any) error }) (*OnCallContact, error) {
	var c OnCallContact
	var nums string
	var ok int
	err := row.Scan(&c.ID, &c.Name, &c.Description, &nums, &c.RingMode, &c.Email, &c.Language, &c.LastTestAt, &ok)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(nums), &c.Numbers)
	if c.Numbers == nil {
		c.Numbers = []OnCallNumber{}
	}
	c.LastTestOK = ok == 1
	c.UsedIn = []int64{}
	return &c, nil
}

// OnCallContacts returns all external numbers, with the teams that use them.
func (r *Repo) OnCallContacts(ctx context.Context) ([]OnCallContact, error) {
	list, err := queryAll(ctx, r.DB, `SELECT `+ocContactCols+` FROM oncall_contacts ORDER BY name COLLATE NOCASE`, scanOCContact)
	if err != nil {
		return nil, err
	}
	teams, err := r.OnCallTeams(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		for _, t := range teams {
			if t.UsesEngineer(ContactEngineerID(list[i].ID)) {
				list[i].UsedIn = append(list[i].UsedIn, t.ID)
			}
		}
	}
	return list, nil
}

// OnCallContact returns one external number.
func (r *Repo) OnCallContact(ctx context.Context, id int64) (*OnCallContact, error) {
	return scanOCContact(r.DB.QueryRowContext(ctx, `SELECT `+ocContactCols+` FROM oncall_contacts WHERE id = ?`, id))
}

// SaveOnCallContact validates and stores an external number.
func (r *Repo) SaveOnCallContact(ctx context.Context, c *OnCallContact) error {
	c.Name = cleanText(c.Name, 60)
	c.Description = cleanText(c.Description, 120)
	if c.Name == "" {
		return invalid("required", "name")
	}
	nums := []OnCallNumber{}
	seen := map[string]bool{}
	for i, n := range c.Numbers {
		n.Number = NormalizeDID(n.Number)
		n.Label = cleanText(n.Label, 30)
		if n.Number == "" {
			continue
		}
		if !reExternal.MatchString(n.Number) {
			return invalid("invalid", "numbers."+strconv.Itoa(i))
		}
		if seen[n.Number] {
			return invalid("duplicate", "numbers."+strconv.Itoa(i))
		}
		seen[n.Number] = true
		nums = append(nums, n)
	}
	if len(nums) == 0 {
		return invalid("required", "numbers")
	}
	if len(nums) > 5 {
		return invalid("too_many", "numbers")
	}
	c.Numbers = nums
	switch c.RingMode {
	case "":
		c.RingMode = "together"
	case "together", "sequential":
	default:
		return invalid("invalid", "ringMode")
	}
	c.Email = strings.TrimSpace(c.Email)
	if c.Email != "" {
		if a, err := mail.ParseAddress(c.Email); err != nil || a.Address != c.Email {
			return invalid("invalid", "email")
		}
	}
	if c.Language != "en" {
		c.Language = "nl"
	}
	b, _ := json.Marshal(c.Numbers)
	if c.ID == 0 {
		res, err := r.DB.ExecContext(ctx, `INSERT INTO oncall_contacts(name, description, numbers, ring_mode, email, language) VALUES (?,?,?,?,?,?)`,
			c.Name, c.Description, string(b), c.RingMode, c.Email, c.Language)
		if err != nil {
			return uniqueErr(err, "name")
		}
		c.ID, _ = res.LastInsertId()
		return nil
	}
	return updateRow(ctx, r.DB, `UPDATE oncall_contacts SET name=?, description=?, numbers=?, ring_mode=?, email=?, language=? WHERE id=?`,
		[]any{c.Name, c.Description, string(b), c.RingMode, c.Email, c.Language, c.ID}, "name")
}

// DeleteOnCallContact removes an external number that no team uses any more.
func (r *Repo) DeleteOnCallContact(ctx context.Context, id int64) error {
	teams, err := r.OnCallTeams(ctx)
	if err != nil {
		return err
	}
	for _, t := range teams {
		if t.UsesEngineer(ContactEngineerID(id)) {
			return invalid("contact_in_use", "id")
		}
	}
	res, err := r.DB.ExecContext(ctx, `DELETE FROM oncall_contacts WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetOnCallContactTest stores the result of a test call.
func (r *Repo) SetOnCallContactTest(ctx context.Context, id int64, ok bool) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE oncall_contacts SET last_test_at=?, last_test_ok=? WHERE id=?`,
		time.Now().UTC().Format(time.RFC3339), b2i(ok), id)
	return err
}

// UsesEngineer reports whether the team names an engineer (user or external number) anywhere.
func (t *OnCallTeam) UsesEngineer(id int64) bool {
	if id == 0 {
		return false
	}
	if t.BackupUser == id || t.LeadUser == id {
		return true
	}
	for _, m := range t.Members {
		if m == id {
			return true
		}
	}
	for _, st := range t.Steps {
		if st.Kind == "user" && st.Target == strconv.FormatInt(id, 10) {
			return true
		}
	}
	return false
}

// contactEngineers returns the external numbers as engineers, under their negative id.
func (r *Repo) contactEngineers(ctx context.Context, out map[int64]Engineer) error {
	list, err := queryAll(ctx, r.DB, `SELECT `+ocContactCols+` FROM oncall_contacts`, scanOCContact)
	if err != nil {
		return err
	}
	for _, c := range list {
		e := Engineer{ID: ContactEngineerID(c.ID), Name: c.Name, Email: c.Email, Language: c.Language, Enabled: true,
			External: true, RingMode: c.RingMode, Description: c.Description, Numbers: []string{}}
		for _, n := range c.Numbers {
			e.Numbers = append(e.Numbers, n.Number)
		}
		if len(e.Numbers) > 0 {
			e.Mobile = e.Numbers[0]
		}
		out[e.ID] = e
	}
	return nil
}
