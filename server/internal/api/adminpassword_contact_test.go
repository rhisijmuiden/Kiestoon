package api

import "testing"

func TestContactHost(t *testing.T) {
	for in, want := range map[string]string{
		"sip:101@192.168.1.50:5060;transport=udp;x-ast-orig-host=10.0.0.5:5060": "192.168.1.50",
		"sip:101@192.168.1.50":         "192.168.1.50",
		"sips:101@[2001:db8::5]:5061":  "2001:db8::5",
		"sip:phone.example.nl:5060;ob": "phone.example.nl",
		"":                             "",
	} {
		if got := contactHost(in); got != want {
			t.Errorf("contactHost(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSameAddr(t *testing.T) {
	if !sameAddr("192.168.1.50", []string{"10.0.0.1", "192.168.1.50"}) {
		t.Error("same address not matched")
	}
	if !sameAddr("::ffff:192.168.1.50", []string{"192.168.1.50"}) {
		t.Error("mapped address not matched")
	}
	if sameAddr("192.168.1.66", []string{"192.168.1.50"}) {
		t.Error("other address matched")
	}
	if sameAddr("192.168.1.50", nil) {
		t.Error("empty list matched")
	}
}
