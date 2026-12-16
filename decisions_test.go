package main

import (
	"swarm-on-the-wire/internal/decisions"
	"testing"
	"time"
)

func TestDecisionTrace(t *testing.T) {
	for _, c := range decisions.Conditions() {
		r := decisionSearch(87, 1, c)
		stats, err := decisions.Analyze(r)
		if err != nil || stats.Scanned != r.Scanned || stats.Avoidable*64 != r.Wasted {
			t.Fatal(c, err, stats)
		}
		if c.Blind && r.Scanned != 12288 {
			t.Fatal("invalid negative control")
		}
		bad := r
		bad.Workers[0].Polls[0].Choices[0].Scan = false
		if _, err := decisions.Analyze(bad); err == nil {
			t.Fatal("invalid action accepted")
		}
	}
}
func TestDecisionExample(t *testing.T) {
	for _, bound := range []int{75, 10} {
		for _, delivered := range []bool{false, true} {
			w := worker{local: 90, known: Update{Task: 1, Best: 90}, blocks: []block{{Bound: bound}}}
			ch := make(chan Update, 1)
			u := Update{Task: 1, Best: 42, Version: 1}
			if delivered {
				ch <- u
			}
			w.step(ch, u, time.Now())
			if (w.stats.Scanned == 0) != (delivered && bound == 75) {
				t.Fatal(bound, delivered)
			}
		}
	}
}
