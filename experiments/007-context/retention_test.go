package main

import (
	"bytes"
	"encoding/csv"
	"os"
	"testing"
)

func TestVictim(t *testing.T) {
	// Rule 0 v1 and rule 1 v1 superseded. Rule 2 v1 about to be superseded.
	for _, tc := range []struct {
		policy string
		want   uint32
	}{{"fifo", 1}, {"current", 2}, {"linked", 3}} {
		s := newState(6, 12)
		for i, r := range []uint32{3, 0, 1, 2, 0, 1} {
			v := uint32(1)
			if i >= 4 {
				v = 2
			}
			s.apply(event{uint32(i + 1), route, r, v})
		}
		s.apply(event{7, job, 0, 1})
		dropped, checks := retain(s, event{8, route, 2, 2}, tc.policy)
		if dropped != tc.want {
			t.Fatal(tc, dropped)
		}
		if tc.policy == "linked" && checks != 3 {
			t.Fatal(checks)
		}
		if len(s.routes) != 6 {
			t.Fatal("exceeded capacity")
		}
	}
}
func TestIncomingReplacesItsOwnVersion(t *testing.T) {
	s := newState(4, 12)
	for i := range uint32(4) {
		s.apply(event{i + 1, route, i, 1})
	}
	if id, _ := retain(s, event{5, route, 3, 2}, "current"); id != 4 {
		t.Fatal(id)
	}
}
func TestRetentionArchive(t *testing.T) {
	data, err := retention("published/raw")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil || len(rows) != 1025 {
		t.Fatal(err, len(rows))
	}
	if _, err := retention(t.TempDir()); err == nil {
		t.Fatal("empty input accepted")
	}
	saved, err := os.ReadFile("retention.csv")
	if os.IsNotExist(err) {
		t.Skip("pre-collection")
	}
	if err != nil || !bytes.Equal(data, saved) {
		t.Fatal("ledger mismatch", err)
	}
}
