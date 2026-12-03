package pbx_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

func TestOnCallExternalNumbersAndForwarding(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "k.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := &pbx.Repo{DB: db}
	plan := pbx.PlanFor(3)
	var ve *pbx.ValidationError

	// An external number needs a name and at least one valid number.
	if err := r.SaveOnCallContact(ctx, &pbx.OnCallContact{Name: "Jansen"}); !asVE(err, &ve) || ve.Field != "numbers" {
		t.Fatalf("no numbers: %v", err)
	}
	if err := r.SaveOnCallContact(ctx, &pbx.OnCallContact{Name: "Jansen", Numbers: []pbx.OnCallNumber{{Number: "06x12"}}}); !asVE(err, &ve) || ve.Field != "numbers.0" {
		t.Fatalf("bad number: %v", err)
	}
	if err := r.SaveOnCallContact(ctx, &pbx.OnCallContact{Name: "Jansen", Email: "nope", Numbers: []pbx.OnCallNumber{{Number: "0612345678"}}}); !asVE(err, &ve) || ve.Field != "email" {
		t.Fatalf("bad email: %v", err)
	}
	c := &pbx.OnCallContact{Name: "Jansen Installatietechniek", RingMode: "sequential",
		Numbers: []pbx.OnCallNumber{{Label: "Mobiel", Number: "06 1234 5678"}, {Label: "Kantoor", Number: "020-5551234"}, {Number: ""}}}
	if err := r.SaveOnCallContact(ctx, c); err != nil {
		t.Fatal(err)
	}
	if len(c.Numbers) != 2 || c.Numbers[1].Number != "0205551234" {
		t.Fatalf("numbers not cleaned: %+v", c.Numbers)
	}
	if err := r.SaveOnCallContact(ctx, &pbx.OnCallContact{Name: "jansen installatietechniek", Numbers: []pbx.OnCallNumber{{Number: "0611111111"}}}); !asVE(err, &ve) || ve.Code != "duplicate" {
		t.Fatalf("duplicate name: %v", err)
	}

	// Engineers holds the external number under its negative id.
	eng, err := r.Engineers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	x := eng[-c.ID]
	if !x.External || x.Mobile != "0612345678" || len(x.Numbers) != 2 || x.RingMode != "sequential" {
		t.Fatalf("engineer: %+v", x)
	}

	// A user and an extension, for the lead and for forwarding.
	ext := &pbx.Extension{Number: "201", Name: "Receptie", RecordMode: "ondemand", OutboundClass: "national", Enabled: true}
	if err := r.SaveExtension(ctx, plan, ext); err != nil {
		t.Fatal(err)
	}
	res, err := db.ExecContext(ctx, `INSERT INTO users(username, display_name, password_hash, role, language, extension_id, enabled) VALUES('rec','Receptie','x','user','nl',?,1)`, ext.ID)
	if err != nil {
		t.Fatal(err)
	}
	uid, _ := res.LastInsertId()

	// A team that is not time-bound, with only external numbers; the lead must be a colleague.
	team := &pbx.OnCallTeam{Number: "650", Name: "Storingsdienst ICT", Enabled: true, Mode: "free", Members: []int64{-c.ID},
		Backup: "none", LeadUser: -c.ID, Steps: pbx.DefaultOnCallSteps()}
	if err := r.SaveOnCallTeam(ctx, plan, team); !asVE(err, &ve) || ve.Field != "leadUser" {
		t.Fatalf("external lead: %v", err)
	}
	team.LeadUser = uid
	if err := r.SaveOnCallTeam(ctx, plan, team); err != nil {
		t.Fatal(err)
	}
	if team.ForwardWho != "admins" {
		t.Fatalf("default forwardWho %q", team.ForwardWho)
	}
	loc := time.UTC
	now := time.Date(2026, 12, 3, 22, 0, 0, 0, loc)
	p, b, _ := team.OnDuty(nil, now, loc)
	if p != -c.ID || b != 0 {
		t.Fatalf("free mode on duty %d/%d", p, b)
	}
	live, err := r.OnCallLive(ctx, now)
	if err != nil || len(live) != 1 || live[0].Primary == nil || !live[0].Primary.External {
		t.Fatalf("live: %v %+v", err, live)
	}
	// An admin plans a take-over by another external number.
	c2 := &pbx.OnCallContact{Name: "Liftservice", Numbers: []pbx.OnCallNumber{{Number: "0881234567"}}}
	if err := r.SaveOnCallContact(ctx, c2); err != nil {
		t.Fatal(err)
	}
	team.Members = append(team.Members, -c2.ID)
	if err := r.SaveOnCallTeam(ctx, plan, team); err != nil {
		t.Fatal(err)
	}
	sh := &pbx.OnCallShift{Line: 1, UserID: -c2.ID, Start: now, End: now.Add(time.Hour), Kind: "override", Status: "approved"}
	if err := r.AddOnCallShift(ctx, team, sh); err != nil {
		t.Fatal(err)
	}
	shifts, _ := r.OnCallShifts(ctx, team.ID, now.Add(-time.Minute))
	if p, _, _ := team.OnDuty(shifts, now.Add(time.Minute), loc); p != -c2.ID {
		t.Fatalf("take-over by external number: %d", p)
	}
	// A used external number cannot be deleted; its shifts go when it is.
	if err := r.DeleteOnCallContact(ctx, c2.ID); !asVE(err, &ve) || ve.Code != "contact_in_use" {
		t.Fatalf("delete in use: %v", err)
	}
	list, _ := r.OnCallContacts(ctx)
	if len(list) != 2 || !slices.Contains(list[1].UsedIn, team.ID) {
		t.Fatalf("contacts: %+v", list)
	}
	team.Members = team.Members[:1]
	if err := r.SaveOnCallTeam(ctx, plan, team); err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteOnCallContact(ctx, c2.ID); err != nil {
		t.Fatal(err)
	}
	if shifts, _ := r.OnCallShifts(ctx, team.ID, now.Add(-time.Minute)); len(shifts) != 0 {
		t.Fatalf("shifts of a deleted external number stay: %+v", shifts)
	}

	// Forwarding: admins may, the user only when the team allows them, never when blocked.
	code := pbx.OnCallForwardValues(team)[0]
	if err := r.CheckOnCallForward(ctx, ext, code, true); err != nil {
		t.Fatalf("admin forward: %v", err)
	}
	if err := r.CheckOnCallForward(ctx, ext, "650", false); !asVE(err, &ve) || ve.Code != "oncall_forward_denied" {
		t.Fatalf("user forward by number: %v", err)
	}
	if got := r.OnCallTargetsFor(ctx, ext); len(got) != 0 {
		t.Fatalf("targets without permission: %+v", got)
	}
	exts, _ := r.Extensions(ctx)
	denied, _ := r.OnCallForwardDenied(ctx, exts, nil)
	if !slices.Contains(denied["201"], code) || !slices.Contains(denied["201"], "650") {
		t.Fatalf("denied: %+v", denied)
	}
	team.ForwardWho, team.ForwardUsers = "users", []int64{uid}
	if err := r.SaveOnCallTeam(ctx, plan, team); err != nil {
		t.Fatal(err)
	}
	if err := r.CheckOnCallForward(ctx, ext, code, false); err != nil {
		t.Fatalf("allowed user: %v", err)
	}
	if got := r.OnCallTargetsFor(ctx, ext); len(got) != 1 || got[0].Code != code {
		t.Fatalf("targets: %+v", got)
	}
	ext.Features.ForwardAlways = code
	if err := r.SaveFeatures(ctx, ext.ID, ext.Features); err != nil {
		t.Fatal(err)
	}
	if fw, _ := r.OnCallForwards(ctx, team); len(fw) != 1 || fw[0].Number != "201" {
		t.Fatalf("forwards: %+v", fw)
	}
	team.ForwardBlocked = true
	if err := r.SaveOnCallTeam(ctx, plan, team); err != nil {
		t.Fatal(err)
	}
	if n, err := r.StopOnCallForwards(ctx, team, 0); err != nil || n != 1 {
		t.Fatalf("stop: %d %v", n, err)
	}
	got, _ := r.Extension(ctx, ext.ID)
	if got.Features.ForwardAlways != "" {
		t.Fatalf("forward not stopped: %q", got.Features.ForwardAlways)
	}
	if err := r.CheckOnCallForward(ctx, got, code, true); !asVE(err, &ve) || ve.Code != "oncall_forward_off" {
		t.Fatalf("blocked: %v", err)
	}

	// Deleting a user removes their shifts (the trigger replaces the old foreign key).
	if err := r.AddOnCallShift(ctx, team, &pbx.OnCallShift{Line: 1, UserID: -c.ID, Start: now, End: now.Add(time.Hour), Kind: "override", Status: "approved"}); err != nil {
		t.Fatal(err)
	}
	team.Members = append(team.Members, uid)
	_ = r.SaveOnCallTeam(ctx, plan, team)
	if err := r.AddOnCallShift(ctx, team, &pbx.OnCallShift{Line: 1, UserID: uid, Start: now, End: now.Add(time.Hour), Kind: "override", Status: "approved"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, uid); err != nil {
		t.Fatal(err)
	}
	if shifts, _ := r.OnCallShifts(ctx, team.ID, now.Add(-time.Minute)); len(shifts) != 1 || shifts[0].UserID != -c.ID {
		t.Fatalf("after user delete: %+v", shifts)
	}
}
