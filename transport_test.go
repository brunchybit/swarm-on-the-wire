package main

import (
	"encoding/json"
	"testing"
)

func TestMatchedEncoding(t *testing.T) {
	for _, u := range []Update{{7, 1, 99, 0}, {3020, 48, 999999, 999999999999}} {
		b := frame(u)
		var got Update
		if len(b) != 96 || b[95] != '\n' || json.Unmarshal(b, &got) != nil || got != u {
			t.Fatal(string(b))
		}
	}
}
func TestTransport(t *testing.T) {
	jobs := workload(73, 4, false)
	for _, mode := range []string{"h2", "tcp", "udp"} {
		for _, k := range []int{1, 3, 20} {
			r := measure(jobs, mode, 73, k, 1)
			if r.Answer != oracle(jobs) || r.Sent == 0 || len(r.LatencyNS) != r.Sent || r.Received > r.Sent || r.Dropped != 0 || r.Generated != r.Sent+r.Pending+r.Replaced {
				t.Fatal(r)
			}
			if mode == "h2" && r.SocketBytes <= 96*r.Sent || mode != "h2" && r.SocketBytes != 96*r.Sent {
				t.Fatal(r.SocketBytes, r.Sent)
			}
			for _, n := range r.LatencyNS {
				if n < 0 {
					t.Fatal(n)
				}
			}
		}
	}
}
