package pbx

import "testing"

func TestRingtoneValidate(t *testing.T) {
	s := RingtoneSettings{Internal: 3, Numbers: map[string]int{"020 555 1234": 5}}
	if err := s.Validate(); err != nil || s.Numbers["0205551234"] != 5 || !s.Enabled() {
		t.Fatalf("valid settings: %v %v", err, s.Numbers)
	}
	for _, bad := range []RingtoneSettings{{Internal: 9}, {External: -1}, {Numbers: map[string]int{"abc": 1}}, {Numbers: map[string]int{"0205551234": 12}}} {
		if bad.Validate() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
	if (RingtoneSettings{Numbers: map[string]int{"0205551234": 0}}).Enabled() {
		t.Error("only phone defaults is not enabled")
	}
}
