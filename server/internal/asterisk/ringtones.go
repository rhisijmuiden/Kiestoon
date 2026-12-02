package asterisk

import (
	"sort"

	"github.com/rhisijmuiden/kiestoon/server/internal/pbx"
)

// Ringtones: a call carries the inherited variable KT_RING (1-8) when desk phones should ring with
// another tone. Calls from extensions get it from their endpoint (set_var), calls from trunks in
// kiestoon-from-trunk, from the number that was dialled. Every Dial that rings the devices of an
// extension runs kiestoon-ringtone on the new channel, which adds the Alert-Info header the phones
// match: info=kt-ring<n>. Provisioning maps those tags to the phone's own sounds.

// ringtoneOpt is the Dial option that tags the calls to devices, "" when ringtones are not used.
func ringtoneOpt(s *pbx.Snapshot) string {
	if !s.Ringtones.Enabled() {
		return ""
	}
	return "b(kiestoon-ringtone^s^1)"
}

// ringtoneEndpointVar is the endpoint set_var line of an extension for internal calls.
func ringtoneEndpointVar(x *w, s *pbx.Snapshot) {
	if s.Ringtones.Enabled() && s.Ringtones.Internal > 0 {
		x.f("set_var=__KT_RING=%d", s.Ringtones.Internal)
	}
}

// ringtoneFromTrunk writes the dialplan lines in kiestoon-from-trunk that pick the tone of the
// dialled number (KT_DID).
func ringtoneFromTrunk(x *w, s *pbx.Snapshot) {
	if !s.Ringtones.Enabled() {
		return
	}
	if s.Ringtones.External > 0 {
		x.f(" same => n,Set(__KT_RING=%d)", s.Ringtones.External)
	} else {
		x.f(" same => n,Set(__KT_RING=)")
	}
	if len(ringtoneNumbers(s)) > 0 {
		x.f(` same => n,ExecIf($[${DIALPLAN_EXISTS(kiestoon-ringdid,${KT_DID},1)}]?Gosub(kiestoon-ringdid,${KT_DID},1))`)
	}
}

// ringtoneNumbers are the trunk numbers whose tone differs from the external default.
func ringtoneNumbers(s *pbx.Snapshot) map[string]int {
	out := map[string]int{}
	for n, t := range s.Ringtones.Numbers {
		if t != s.Ringtones.External {
			out[n] = t
		}
	}
	return out
}

// genRingtones writes kiestoon-ringtone (the pre-dial handler) and kiestoon-ringdid (the tone per
// dialled number, in all its spellings).
func genRingtones(x *w, s *pbx.Snapshot) {
	if !s.Ringtones.Enabled() {
		return
	}
	x.f("[kiestoon-ringtone]")
	x.f("; runs on each channel to a device before it rings; only SIP phones take the header")
	x.f(`exten => s,1,GotoIf($["${KT_RING}" = "" | "${KT_RING}" = "0" | "${CHANNEL(channeltype)}" != "PJSIP"]?done)`)
	x.f(` same => n,Set(PJSIP_HEADER(add,Alert-Info)=<http://127.0.0.1>\;info=kt-ring${KT_RING})`)
	x.f(" same => n(done),Return()")
	x.nl()
	nums := ringtoneNumbers(s)
	if len(nums) == 0 {
		return
	}
	keys := make([]string, 0, len(nums))
	for n := range nums {
		keys = append(keys, n)
	}
	sort.Strings(keys)
	x.f("[kiestoon-ringdid]")
	done := map[string]bool{}
	for _, n := range keys {
		for _, v := range pbx.DIDVariants(n, s.Settings.CountryCode) {
			if done[v] {
				continue
			}
			done[v] = true
			if t := nums[n]; t > 0 {
				x.f("exten => %s,1,Set(__KT_RING=%d)", v, t)
			} else {
				x.f("exten => %s,1,Set(__KT_RING=)", v)
			}
			x.f(" same => n,Return()")
		}
	}
	x.nl()
}
