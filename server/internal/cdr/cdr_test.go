package cdr

import (
	"testing"
	"time"
)

func TestFromEventTrunkOffline(t *testing.T) {
	event := func(change map[string]string) Record {
		e := map[string]string{"UniqueID": "1", "LinkedID": "1", "Source": "201", "Destination": "s", "Channel": "PJSIP/201-00000001",
			"LastApplication": "Dial", "Disposition": "ANSWERED", "Trunk": "Provider", "StartTime": "2026-12-01 10:00:00",
			"AnswerTime": "2026-12-01 10:00:00", "EndTime": "2026-12-01 10:00:05", "Duration": "5", "BillableSeconds": "5"}
		for k, v := range change {
			e[k] = v
		}
		return FromEvent(func(k string) string { return e[k] }, time.UTC)
	}
	r := event(nil)
	if r.Disposition != "FAILED" || r.BillSec != 0 || r.Answer != "" || r.Direction != "outbound" || r.Duration != 5 {
		t.Fatalf("call that never reached the trunk: %+v", r)
	}
	for name, change := range map[string]map[string]string{
		"answered by the provider":      {"DestinationChannel": "PJSIP/trunk-1-00000002"},
		"rang at the on-call number":    {"DestinationChannel": "Local/0612345678@kiestoon-outbound-00000001;1"},
		"announcement on an inbound":    {"Channel": "PJSIP/trunk-1-00000001"},
		"internal call to an own menu":  {"Trunk": "", "LastApplication": "BackGround"},
		"internal dial without a trunk": {"Trunk": ""},
		"conference after a transfer":   {"LastApplication": "ConfBridge"},
	} {
		if r := event(change); r.Disposition != "ANSWERED" || r.BillSec != 5 || r.Answer == "" {
			t.Errorf("%s: %+v", name, r)
		}
	}
	if r := event(map[string]string{"Disposition": "BUSY", "BillableSeconds": "0"}); r.Disposition != "BUSY" {
		t.Errorf("busy: %+v", r)
	}
}
