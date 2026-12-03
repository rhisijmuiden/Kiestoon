package pbx_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
	"github.com/rhisijmuiden/kiestoon/server/internal/store"
)

// A ring group and an on-call team (or any two dialable kinds) must not share a number:
// Asterisk keeps only the first, so the second could never be called.
func TestNumberSharedAcrossKinds(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "k.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := &pbx.Repo{DB: db}
	plan := pbx.PlanFor(4)
	for _, n := range []string{"2010", "2020"} {
		if err := r.SaveExtension(ctx, plan, &pbx.Extension{Number: n, Name: "E" + n, RecordMode: "ondemand", OutboundClass: "national", Enabled: true}); err != nil {
			t.Fatal(err)
		}
	}
	oc := &pbx.OnCallTeam{Number: "6002", Name: "Storingsdienst", Enabled: true, Mode: "manual", Steps: pbx.DefaultOnCallSteps()}
	if err := r.SaveOnCallTeam(ctx, plan, oc); err != nil {
		t.Fatal(err)
	}
	var ve *pbx.ValidationError
	g := &pbx.RingGroup{Number: "6002", Name: "Kantoor", Members: []string{"2010", "2020"}, Enabled: true}
	if err := r.SaveRingGroup(ctx, plan, g); err == nil || !asVE(err, &ve) || ve.Field != "number" || ve.Code != "duplicate" {
		t.Fatalf("ring group on the on-call team's number accepted: %v", err)
	}
	g.Number = "6003"
	if err := r.SaveRingGroup(ctx, plan, g); err != nil {
		t.Fatal(err)
	}
	// Saving an item again under its own number is fine.
	if err := r.SaveRingGroup(ctx, plan, g); err != nil {
		t.Fatalf("resave refused: %v", err)
	}
	if err := r.SaveOnCallTeam(ctx, plan, oc); err != nil {
		t.Fatalf("resave refused: %v", err)
	}
	oc.Number = "6003"
	if err := r.SaveOnCallTeam(ctx, plan, oc); err == nil {
		t.Fatal("on-call team on the ring group's number accepted")
	}
}
