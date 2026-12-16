package main

import (
	"os"
	"testing"
)

func TestDecisionRule(t *testing.T) {
	for _, tc := range []struct {
		lo, hi, miss float64
		want         string
	}{
		{65, 100, 60, "supported"}, {0, 64, 60, "against"}, {64, 100, 60, "inconclusive"}, {100, 200, 59, "inconclusive"},
	} {
		if decide(tc.lo, tc.hi, tc.miss, 10, 9) != tc.want {
			t.Fatal(tc)
		}
	}
	var effects [20]float64
	for i := range effects {
		effects[i] = 128
	}
	if lo, hi := bootstrap(effects); lo != 128 || hi != 128 {
		t.Fatal(lo, hi)
	}
}
func TestContrast(t *testing.T) {
	if contrast([6]int{300, 1200, 200, 500, 12288, 12288}) != 200 {
		t.Fatal("expected paired difference over three repetitions")
	}
}

func TestPublished(t *testing.T) {
	if _, err := os.Stat("published"); os.IsNotExist(err) {
		t.Skip("source commit without published rows")
	}
	d, err := read("published/raw")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("published/evidence.md")
	if err != nil || report(d) != string(want) {
		t.Fatal("report differs from archive", err)
	}
}
