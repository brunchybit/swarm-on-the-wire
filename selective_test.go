package main

import (
	"swarm-on-the-wire/internal/selective"
	"testing"
)

func TestDeferredSend(t *testing.T) {
	var s sender
	reports := [4]selective.Report{{Local: 81, More: true, Bound: 50}, {Local: 61, More: true, Bound: -1}, {Local: 100, More: false}, {Local: 79, More: true, Bound: 61}}
	if got := s.route("targeted", reports); got != [4]int{0, 0, 0, 1} {
		t.Fatal(got)
	}
	reports[0].Bound = 70
	reports[3].Bound = -1
	if got := s.route("targeted", reports); got != [4]int{1, 0, 0, 0} {
		t.Fatal(got)
	}
	var informed sender
	if got := informed.route("informed", reports); got != [4]int{1, 0, 0, 1} {
		t.Fatal(got)
	}
}
func TestCandidateBoundary(t *testing.T) {
	job := []block{{Bound: 100}, {Bound: 81}, {Bound: 50}, {Bound: 30}}
	if b, n := candidate(job, 81); b != 50 || n != 3 {
		t.Fatal(b, n)
	}
	if b, n := candidate(job, 30); b != -1 || n != 4 {
		t.Fatal(b, n)
	}
}
func TestSelectiveReplay(t *testing.T) {
	jobs := workload(41, 4, false)
	rows := simulate(41, jobs)
	if err := selective.Validate(rows); err != nil {
		t.Fatal(err)
	}
	original := rows[3].Rounds[0].Sent
	jobs[0][47].Values[2]++
	if simulate(41, jobs)[3].Rounds[0].Sent != original {
		t.Fatal("sender used hidden values")
	}
	rows[3].Rounds[0].Sent[0] = 999
	if selective.Validate(rows) == nil {
		t.Fatal("accepted impossible delivery")
	}
	rows = simulate(41, jobs)
	rows[3].Up++
	if selective.Validate(rows) == nil {
		t.Fatal("accepted wrong byte count")
	}
	rows = simulate(41, jobs)
	rows[3].Rounds[0].Scans[0] = 9
	if selective.Validate(rows) == nil {
		t.Fatal("accepted wrong block")
	}
}
