package asterisk

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// answers replies like Asterisk 22 does: a contact from the configuration is not in
// PJSIPShowContacts, only in the details of its endpoint.
func answers(l net.Listener) {
	c, err := l.Accept()
	if err != nil {
		return
	}
	defer c.Close()
	fmt.Fprint(c, "Asterisk Call Manager/11.0.0\r\n")
	rd, m := bufio.NewReader(c), map[string]string{}
	for {
		line, err := rd.ReadString('\n')
		if err != nil {
			return
		}
		if k, v, ok := strings.Cut(strings.TrimSpace(line), ": "); ok {
			m[k] = v
			continue
		}
		id := "ActionID: " + m["ActionID"] + "\r\n"
		list := func(events ...string) {
			fmt.Fprint(c, "Response: Success\r\n"+id+"EventList: start\r\n\r\n")
			for _, e := range events {
				fmt.Fprint(c, e+id+"\r\n")
			}
			fmt.Fprint(c, "Event: ListComplete\r\n"+id+"EventList: Complete\r\n\r\n")
		}
		switch {
		case m["Action"] == "PJSIPShowContacts":
			fmt.Fprint(c, "Response: Error\r\n"+id+"Message: No Contacts found\r\n\r\n")
		case m["Action"] == "CoreShowChannels":
			list()
		case m["Action"] == "PJSIPShowRegistrationsOutbound":
			list("Event: OutboundRegistrationDetail\r\nObjectName: trunk-5\r\nStatus: Rejected\r\n")
		case m["Action"] == "PJSIPShowEndpoint" && m["Endpoint"] == "trunk-5":
			list("Event: EndpointDetail\r\nObjectName: trunk-5\r\n",
				"Event: ContactStatusDetail\r\nAOR: trunk-5\r\nURI: sip:192.0.2.1:5060\r\nStatus: Unreachable\r\nRoundtripUsec: N/A\r\nEndpointName: trunk-5\r\n")
		case m["Action"] == "PJSIPShowEndpoint":
			fmt.Fprint(c, "Response: Error\r\n"+id+"Message: Unable to retrieve endpoint\r\n\r\n")
		default:
			fmt.Fprint(c, "Response: Success\r\n"+id+"\r\n")
		}
		m = map[string]string{}
	}
}

func TestLiveFixedContacts(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go answers(l)
	ami := &AMI{Addr: l.Addr().String(), User: "kiestoon", Secret: "x"}
	go ami.Run(ctx)
	for deadline := time.Now().Add(5 * time.Second); !ami.Connected(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("not connected")
		}
	}
	// trunk-6 is not in Asterisk yet; that says nothing about the others.
	c := &LiveCache{AMI: ami, FixedEndpoints: func(context.Context) ([]string, error) { return []string{"trunk-6", "trunk-5"}, nil }}
	got := c.Get(ctx)
	if !got.Complete || len(got.Contacts) != 0 || len(got.Fixed) != 1 {
		t.Fatalf("complete %v, contacts %v, fixed %v", got.Complete, got.Contacts, got.Fixed)
	}
	if f := got.Fixed[0]; f.Endpoint != "trunk-5" || f.Status != "Unreachable" || f.URI != "sip:192.0.2.1:5060" {
		t.Fatalf("%+v", f)
	}
	c = &LiveCache{AMI: ami, FixedEndpoints: func(context.Context) ([]string, error) { return nil, errors.New("database") }}
	if c.Get(ctx).Complete {
		t.Fatal("complete without the list of trunks")
	}
}
