package pbx

import (
	"context"
	"slices"
	"strconv"
)

// ---- forwarding to an on-call team -----------------------------------------------

// A phone can forward all its calls to an on-call team (with a forward key, the *74 feature code,
// the portal or the admin page). Each team decides whether that is allowed at all
// (ForwardBlocked) and who may do it (ForwardWho). A forward key an admin put on a phone always
// counts as allowed: the admin chose it.

// OnCallTeamFor returns the team a forward value points at: its forward code (**08<id>) or its
// internal number. nil when it points at something else.
func OnCallTeamFor(value string, teams []OnCallTeam) *OnCallTeam {
	if value == "" {
		return nil
	}
	if d, ok := ParseForwardCode(value); ok {
		if d.Type != DestOnCall {
			return nil
		}
		for i := range teams {
			if strconv.FormatInt(teams[i].ID, 10) == d.Target {
				return &teams[i]
			}
		}
		return nil
	}
	for i := range teams {
		if teams[i].Number == value {
			return &teams[i]
		}
	}
	return nil
}

// OnCallForwardValues are the values that forward to a team: its forward code and its number.
func OnCallForwardValues(t *OnCallTeam) []string {
	return []string{ForwardCode(Destination{Type: DestOnCall, Target: strconv.FormatInt(t.ID, 10)}), t.Number}
}

// mayForward reports whether the user may forward to the team (without a forward key).
func (t *OnCallTeam) mayForward(userID int64) bool {
	switch t.ForwardWho {
	case "all":
		return true
	case "users":
		return userID != 0 && slices.Contains(t.ForwardUsers, userID)
	}
	return false
}

// extensionUsers maps extension ids to the user that has them.
func (r *Repo) extensionUsers(ctx context.Context) (map[int64]int64, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id, extension_id FROM users WHERE extension_id IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]int64{}
	for rows.Next() {
		var u, e int64
		if err := rows.Scan(&u, &e); err != nil {
			return nil, err
		}
		out[e] = u
	}
	return out, rows.Err()
}

// forwardKeysOf returns the forward codes of the forward keys on the phones that carry an extension.
func forwardKeysOf(phones []Phone, extID int64) []string {
	out := []string{}
	for _, p := range phones {
		id := p.ActiveExtensionID()
		if id == nil || *id != extID {
			continue
		}
		out = append(out, ForwardTargets([]Phone{p})...)
	}
	return out
}

// OnCallForwardDenied returns, per extension number, the forward values it may not use because
// they point at an on-call team that blocks forwarding or does not allow this extension's user.
// The dialplan refuses those in the *74 feature code.
func (r *Repo) OnCallForwardDenied(ctx context.Context, exts []Extension, phones []Phone) (map[string][]string, error) {
	teams, err := r.OnCallTeams(ctx)
	if err != nil || len(teams) == 0 {
		return map[string][]string{}, err
	}
	users, err := r.extensionUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, e := range exts {
		keys := forwardKeysOf(phones, e.ID)
		for i := range teams {
			t := &teams[i]
			vals := OnCallForwardValues(t)
			if !t.ForwardBlocked && (t.mayForward(users[e.ID]) || slices.Contains(keys, vals[0])) {
				continue
			}
			out[e.Number] = append(out[e.Number], vals...)
		}
	}
	return out, nil
}

// CheckOnCallForward checks a new unconditional forward of an extension. An admin may forward
// to any team that allows forwarding; a user (portal, feature code) only as ForwardWho says, or
// with a forward key on their phone.
func (r *Repo) CheckOnCallForward(ctx context.Context, ext *Extension, value string, admin bool) error {
	teams, err := r.OnCallTeams(ctx)
	if err != nil {
		return err
	}
	t := OnCallTeamFor(value, teams)
	if t == nil || value == ext.Features.ForwardAlways {
		return nil
	}
	if t.ForwardBlocked {
		return invalid("oncall_forward_off", "forwardAlways")
	}
	if admin {
		return nil
	}
	users, err := r.extensionUsers(ctx)
	if err != nil {
		return err
	}
	if t.mayForward(users[ext.ID]) {
		return nil
	}
	phones, err := r.Phones(ctx)
	if err != nil {
		return err
	}
	if slices.Contains(forwardKeysOf(phones, ext.ID), OnCallForwardValues(t)[0]) {
		return nil
	}
	return invalid("oncall_forward_denied", "forwardAlways")
}

// OnCallForward is a phone that forwards all its calls to a team.
type OnCallForward struct {
	ExtensionID int64  `json:"extensionId"`
	Number      string `json:"number"`
	Name        string `json:"name"`
}

// OnCallForwards returns the extensions that forward to a team now.
func (r *Repo) OnCallForwards(ctx context.Context, t *OnCallTeam) ([]OnCallForward, error) {
	exts, err := r.Extensions(ctx)
	if err != nil {
		return nil, err
	}
	vals := OnCallForwardValues(t)
	out := []OnCallForward{}
	for _, e := range exts {
		if e.Features.ForwardAlways != "" && slices.Contains(vals, e.Features.ForwardAlways) {
			out = append(out, OnCallForward{ExtensionID: e.ID, Number: e.Number, Name: e.Name})
		}
	}
	return out, nil
}

// StopOnCallForwards switches off the forwards to a team (of one extension, or all with extID 0)
// and returns how many it stopped.
func (r *Repo) StopOnCallForwards(ctx context.Context, t *OnCallTeam, extID int64) (int, error) {
	list, err := r.OnCallForwards(ctx, t)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, f := range list {
		if extID != 0 && f.ExtensionID != extID {
			continue
		}
		e, err := r.Extension(ctx, f.ExtensionID)
		if err != nil {
			return n, err
		}
		e.Features.ForwardAlways = ""
		if err := r.SaveFeatures(ctx, e.ID, e.Features); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// OnCallTarget is an on-call team a user may forward their phone to (offered in the portal).
type OnCallTarget struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Number string `json:"number"`
	// Code is the value Features.ForwardAlways takes to forward to the team.
	Code string `json:"code"`
}

// OnCallTargetsFor returns the teams the extension's user may forward to.
func (r *Repo) OnCallTargetsFor(ctx context.Context, ext *Extension) []OnCallTarget {
	out := []OnCallTarget{}
	teams, err := r.OnCallTeams(ctx)
	if err != nil {
		return out
	}
	for _, t := range teams {
		if !t.Enabled {
			continue
		}
		code := OnCallForwardValues(&t)[0]
		if r.CheckOnCallForward(ctx, &Extension{ID: ext.ID}, code, false) == nil {
			out = append(out, OnCallTarget{ID: t.ID, Name: t.Name, Number: t.Number, Code: code})
		}
	}
	return out
}
