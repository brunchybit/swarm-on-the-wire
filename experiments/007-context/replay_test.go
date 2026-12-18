package main

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestReversal(t *testing.T) {
	events := []event{{1, route, 0, 8}, {2, job, 0, 8}, {3, route, 0, 9}}
	for _, c := range []struct{ rate, slots, h, current int }{{1, 1, 0, 1}, {2, 1, 1, 1}, {3, 1, 0, 3}, {3, 2, 1, 3}} {
		s := newState(c.slots, 1)
		for _, e := range events {
			s.receive(e)
		}
		s.service(c.rate)
		h, r := s.project(query{Job: 2, Rule: 0})
		if h[1] != c.h || r != c.current {
			t.Fatal(c, h, r)
		}
	}
}
func TestLateAndDuplicate(t *testing.T) {
	s := newState(2, 1)
	q := query{Job: 2}
	if h, r := s.project(q); h != ([2]int{}) || r != 0 {
		t.Fatal(h, r)
	}
	for _, e := range []event{{2, job, 0, 8}, {3, route, 0, 9}, {1, route, 0, 8}, {3, route, 0, 9}} {
		s.apply(e)
	}
	if h, r := s.project(q); h != ([2]int{2, 1}) || r != 3 {
		t.Fatal(h, r)
	}
}
func TestReplay(t *testing.T) {
	for _, burst := range []bool{false, true} {
		for _, rate := range []int{2, 4, 8} {
			run := simulate(70001, burst, rate)
			if _, err := inspect(run); err != nil {
				t.Fatal(err)
			}
			run.Steps[11].Answer[0] = 999
			if _, err := inspect(run); err == nil {
				t.Fatal("incorrect projection accepted")
			}
		}
	}
}
func TestAnalysis(t *testing.T) {
	if verdict(5, 6) != "inconclusive" || verdict(1, 5) != "against" || verdict(5.01, 6) != "supported" {
		t.Fatal("threshold")
	}
	var delta [32]int
	for i := range delta {
		delta[i] = 4
	}
	if lo, hi := interval(delta); lo != 12.5 || hi != 12.5 {
		t.Fatal(lo, hi)
	}
}
func TestArchiveChecks(t *testing.T) {
	b, err := encodeRuns(70001)
	if err != nil {
		t.Fatal(err)
	}
	if _, e := decodeRuns(b, 70001); e != nil {
		t.Fatal(e)
	}
	for _, bad := range [][]byte{b[:len(b)/2], bytes.Replace(b, []byte(`"Rate":2`), []byte(`"Rate":4`), 1), append(b, []byte("{}\n")...)} {
		if _, e := decodeRuns(bad, 70001); e == nil {
			t.Fatal("broken archive accepted")
		}
	}
	if !json.Valid(bytes.Split(b, []byte("\n"))[0]) {
		t.Fatal("expected JSON lines")
	}
}

func TestReportSelection(t *testing.T) {
	for _, tc := range []struct {
		args     []string
		mode     string
		first, n int
	}{
		{[]string{"published/raw"}, "report", 70101, 32},
		{[]string{"csv", "published/raw"}, "csv", 70101, 32},
		{[]string{"cal-report", "calibration/raw"}, "report", 70001, 4},
		{[]string{"cal-csv", "calibration/raw"}, "csv", 70001, 4},
	} {
		mode, _, first, n := options(tc.args)
		if mode != tc.mode || first != tc.first || n != tc.n {
			t.Fatal(tc)
		}
	}
}
func TestCalibrationReplay(t *testing.T) {
	for _, file := range []string{"evidence.md", "queries.csv"} {
		expected, err := os.ReadFile("calibration/" + file)
		got, e := report("calibration/raw", 70001, 4, file == "queries.csv")
		if err != nil || e != nil || !bytes.Equal(expected, got) {
			t.Fatal(file, err, e)
		}
	}
}
