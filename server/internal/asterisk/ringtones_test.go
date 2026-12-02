package asterisk

import (
	"strings"
	"testing"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
)

func TestRingtonesOff(t *testing.T) {
	s := sample()
	out := Generate(s, Options{})
	if strings.Contains(out["extensions.conf"], "kiestoon-ringtone") || strings.Contains(out["pjsip.conf"], "KT_RING") {
		t.Error("ringtone tags without ringtones set")
	}
}

func TestRingtones(t *testing.T) {
	s := sample()
	s.Settings.CountryCode = "31"
	s.Ringtones = pbx.RingtoneSettings{Internal: 4, External: 2, Numbers: map[string]int{
		"0205551234": 1, "0205551250": 2, "+31205551299": 0,
	}}
	out := Generate(s, Options{})
	d, p := out["extensions.conf"], out["pjsip.conf"]
	for _, want := range []string{
		"[kiestoon-ringtone]",
		`exten => s,1,GotoIf($["${KT_RING}" = "" | "${KT_RING}" = "0" | "${CHANNEL(channeltype)}" != "PJSIP"]?done)`,
		`same => n,Set(PJSIP_HEADER(add,Alert-Info)=<http://127.0.0.1>\;info=kt-ring${KT_RING})`,
		"same => n,Set(__KT_RING=2)\n same => n,ExecIf($[${DIALPLAN_EXISTS(kiestoon-ringdid,${KT_DID},1)}]?Gosub(kiestoon-ringdid,${KT_DID},1))",
		"exten => 0205551234,1,Set(__KT_RING=1)",
		"exten => +31205551234,1,Set(__KT_RING=1)",
		"exten => 0031205551234,1,Set(__KT_RING=1)",
		"exten => 0205551299,1,Set(__KT_RING=)",
		"b(kiestoon-ringtone^s^1)",
	} {
		if !strings.Contains(d, want) {
			t.Errorf("missing %q", want)
		}
	}
	// Same tone as the external default: no separate entry.
	if strings.Contains(d, "exten => 0205551250,") {
		t.Error("number with the default tone listed")
	}
	if !strings.Contains(p, "set_var=__KT_RING=4") {
		t.Error("internal tone missing on the endpoints")
	}
	// Every Dial of an extension's devices carries the pre-dial handler.
	for _, l := range strings.Split(d, "\n") {
		if strings.Contains(l, "Dial(${KT_DIAL},") && !strings.Contains(l, ",20,b(kiestoon-autoanswer") && !strings.Contains(l, "b(kiestoon-ringtone^s^1)") {
			t.Errorf("Dial without ringtone: %s", l)
		}
	}
}
