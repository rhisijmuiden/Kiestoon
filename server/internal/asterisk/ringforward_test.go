package asterisk

import (
	"strings"
	"testing"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
)

// section returns the dialplan of one context.
func section(d, ctx string) string {
	i := strings.Index(d, "["+ctx+"]\n")
	if i < 0 {
		return ""
	}
	j := strings.Index(d[i+1:], "\n[")
	if j < 0 {
		return d[i:]
	}
	return d[i : i+1+j]
}

// exten returns the lines of one extension inside a context.
func exten(sec, num string) string {
	i := strings.Index(sec, "exten => "+num+",1,")
	if i < 0 {
		return ""
	}
	j := strings.Index(sec[i+1:], "\nexten => ")
	if j < 0 {
		return sec[i:]
	}
	return sec[i : i+1+j]
}

// An extension that forwards all its calls must not ring its own phones when it is one of the
// targets that ring at the same time (IVR "ring together", ring group, queue, on-call team): the
// forward target rings instead.
func TestRingLegFollowsForwarding(t *testing.T) {
	s := sample()
	s.Extensions = append(s.Extensions,
		pbx.Extension{ID: 3, Number: "203", Name: "Meldkamer", RingSeconds: 20, Enabled: true,
			Features: pbx.Features{ForwardAlways: "0612345678"}},
		pbx.Extension{ID: 4, Number: "204", Name: "Rg forward", RingSeconds: 20, Enabled: true,
			Features: pbx.Features{ForwardAlways: pbx.ForwardCode(pbx.Destination{Type: pbx.DestRingGroup, Target: "7"})}},
		pbx.Extension{ID: 5, Number: "205", Name: "Vm forward", RingSeconds: 20, Enabled: true,
			Features: pbx.Features{ForwardAlways: pbx.ForwardCode(pbx.Destination{Type: pbx.DestVoicemail, Target: "205"})}},
		pbx.Extension{ID: 6, Number: "206", Name: "Dnd", RingSeconds: 20, Enabled: true,
			Features: pbx.Features{DND: true, ForwardAlways: "0611111111"}},
	)
	d := Generate(s, Options{})["extensions.conf"]
	ring := section(d, "kiestoon-ring")
	if ring == "" {
		t.Fatal("no kiestoon-ring context")
	}

	// External number: out through kiestoon-forward with the rights of the forwarder.
	e := exten(ring, "203")
	for _, want := range []string{
		"CELGenUserEvent(kt_fwd,num=0612345678&by=203)",
		"Set(__KT_RFWD=$[0${KT_RFWD} + 1])",
		"GotoIf($[${KT_RFWD} > 2]?loop)",
		"Set(__KT_FWDBY=203)",
		"Goto(kiestoon-forward,0612345678,1)",
		"same => n(loop),NoOp(Forwarding loop)",
	} {
		if !strings.Contains(e, want) {
			t.Errorf("203 leg misses %q:\n%s", want, e)
		}
	}
	if strings.Contains(e, "Dial(") {
		t.Errorf("a forwarded extension must not ring its phones:\n%s", e)
	}

	// Forward code to a ring group: the group rings in its place.
	if e := exten(ring, "204"); !strings.Contains(e, "Goto(kiestoon-rg-7,s,1)") || strings.Contains(e, "Dial(") {
		t.Errorf("204 should ring ring group 7:\n%s", e)
	}
	// Forward to voicemail would answer and take the call away from the other targets: not available.
	if e := exten(ring, "205"); !strings.Contains(e, "Busy(5)") || strings.Contains(e, "kiestoon-vm") || strings.Contains(e, "Dial(") {
		t.Errorf("205 should be busy in a ring leg:\n%s", e)
	}
	// DND wins over forwarding.
	if e := exten(ring, "206"); !strings.Contains(e, "Busy(5)") || strings.Contains(e, "0611111111") {
		t.Errorf("206 (DND) should be busy:\n%s", e)
	}
	// Not forwarded: rings its phones as before.
	if e := exten(ring, "201"); !strings.Contains(e, "Dial(${KT_DIAL},,tT") {
		t.Errorf("201 should ring its phones:\n%s", e)
	}

	// Calls Kiestoon starts for the user itself (click-to-call, IVR test, supervision) ring the
	// user's own phones, also when the extension forwards.
	dev := section(d, "kiestoon-ringdev")
	if e := exten(dev, "203"); !strings.Contains(e, "Dial(${KT_DIAL},,tT") || strings.Contains(e, "0612345678") {
		t.Errorf("ringdev should ring the phones of 203:\n%s", e)
	}

	// The direct call still forwards as before.
	if ext := section(d, "kiestoon-ext-203"); !strings.Contains(ext, "Goto(kiestoon-forward,0612345678,1)") {
		t.Errorf("direct call to 203 should forward:\n%s", ext)
	}
}

// The IVR "ring together" step, ring groups and queues all reach an extension through
// kiestoon-ring, so they all get the forwarding above.
func TestRoutingPathsUseRingLeg(t *testing.T) {
	s := sample()
	s.RingGroups = []pbx.RingGroup{{ID: 7, Number: "600", Name: "Sales", Strategy: "simultaneous", RingSeconds: 20,
		Members: []string{"201", "0612345678"}, Enabled: true}}
	s.Queues = []pbx.Queue{{ID: 3, Number: "700", Name: "Support", Strategy: "ringall", Enabled: true,
		Members: []pbx.QueueMember{{Number: "202", Name: "Bas", LoggedIn: true}}}}
	files := Generate(s, Options{})
	if rg := section(files["extensions.conf"], "kiestoon-rg-7"); !strings.Contains(rg, "Local/201@kiestoon-ring/n") {
		t.Errorf("ring group should ring 201 through kiestoon-ring:\n%s", rg)
	}
	if !strings.Contains(files["queues.conf"], "member => Local/202@kiestoon-ring/n") {
		t.Error("queue member 202 should ring through kiestoon-ring")
	}
	x := &w{}
	genParallel(x, 1, []*pbx.FlowNode{
		{Destination: &pbx.Destination{Type: pbx.DestExternal, Target: "0617688809"}},
		{Destination: &pbx.Destination{Type: pbx.DestExtension, Target: "203"}},
	}, nil, nil)
	if !strings.Contains(x.b.String(), "Dial(Local/0617688809@kiestoon-external/n&Local/203@kiestoon-ring/n,60,tTr)") {
		t.Errorf("ring together should ring the extension through kiestoon-ring:\n%s", x.b.String())
	}
}

// A phone that forwards on its own (302 from the Yealink forward menu) is followed through
// kiestoon-redirect with the rights of the extension, also inside a ring leg.
func TestPhoneRedirectFollowed(t *testing.T) {
	d := Generate(sample(), Options{})["extensions.conf"]
	ring := exten(section(d, "kiestoon-ring"), "201")
	for _, want := range []string{"Set(__KT_REDIRBY=201)", "Set(__FORWARD_CONTEXT=kiestoon-redirect)"} {
		if !strings.Contains(ring, want) {
			t.Errorf("201 leg misses %q", want)
		}
		if !strings.Contains(section(d, "kiestoon-ext-201"), want) {
			t.Errorf("kiestoon-ext-201 misses %q", want)
		}
	}
	red := section(d, "kiestoon-redirect")
	for _, want := range []string{"Gosub(kiestoon-redirvars,${KT_REDIRBY},1)", "Goto(kiestoon-forward,${EXTEN},1)", "GotoIf($[${KT_RFWD} > 2]?loop)"} {
		if !strings.Contains(red, want) {
			t.Errorf("kiestoon-redirect misses %q", want)
		}
	}
	if v := exten(section(d, "kiestoon-redirvars"), "201"); !strings.Contains(v, "Set(__KT_FWDBY=201)") || !strings.Contains(v, "Return()") {
		t.Errorf("kiestoon-redirvars 201:\n%s", v)
	}
}

// A queue member that forwards all its calls is rung without the state of its own phone, so the
// queue also follows the forward when the phone is busy or offline.
func TestQueueMemberForwardIgnoresPhoneState(t *testing.T) {
	s := sample()
	s.Extensions[1].Features.ForwardAlways = "0612345678"
	s.Queues = []pbx.Queue{{ID: 3, Number: "700", Name: "Support", Strategy: "ringall", Enabled: true,
		Members: []pbx.QueueMember{{Number: "201", Name: "Anna", LoggedIn: true}, {Number: "202", Name: "Bas", LoggedIn: true}}}}
	qc := Generate(s, Options{})["queues.conf"]
	if !strings.Contains(qc, "member => Local/201@kiestoon-ring/n,0,Anna,hint:201@kiestoon-extensions") {
		t.Errorf("201 should keep its phone state:\n%s", qc)
	}
	if !strings.Contains(qc, "member => Local/202@kiestoon-ring/n,0,Bas\n") {
		t.Errorf("202 forwards and should ring without phone state:\n%s", qc)
	}
	// The leg itself rings the forward target.
	d := Generate(s, Options{})["extensions.conf"]
	if e := exten(section(d, "kiestoon-ring"), "202"); !strings.Contains(e, "Goto(kiestoon-forward,0612345678,1)") {
		t.Errorf("202 leg should forward:\n%s", e)
	}
}
