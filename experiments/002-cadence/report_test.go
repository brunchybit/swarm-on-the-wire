package main

import (
	"os"
	"testing"
)

func TestInteraction(t *testing.T) {
	var diffs [24]float64
	for i := range diffs {
		diffs[i] = 64
	}
	if _, _, decision := interval(diffs); decision != "against" {
		t.Fatal(decision)
	}
	diffs[0] = 128
	if _, _, decision := interval(diffs); decision != "inconclusive" {
		t.Fatal(decision)
	}
	for i := range diffs {
		diffs[i] = 128
	}
	if low, high, decision := interval(diffs); low != 128 || high != 128 || decision != "supported" {
		t.Fatal(low, high, decision)
	}
}

func TestPairedSavings(t *testing.T) {
	var c cell
	c.fifo = [3]int{192, 128, 64}
	c.latest = [3]int{64, 128, 64}
	if c.saving() != 128.0/3 {
		t.Fatal(c.saving())
	}
}

func TestBadEvidence(t *testing.T) {
	r := row{Mode: "fifo", Seed: 1001, Every: 1, Scanned: 256, Workers: 4, DelayNS: 1000000, Answer: 1, Expected: 1, Generated: 4, Sent: 4}
	if !valid(r) {
		t.Fatal("valid row rejected")
	}
	for _, change := range []func(*row){
		func(x *row) { x.Expected = 2 }, func(x *row) { x.Every = 0 }, func(x *row) { x.Mode = "udp" },
		func(x *row) { x.Mode = "latest"; x.Replaced = 1; x.Generated++ }, func(x *row) { x.Zero = true },
	} {
		x := r
		change(&x)
		if valid(x) {
			t.Fatal(x)
		}
	}
}

func TestPublished(t *testing.T) {
	if _, err := os.Stat("published"); os.IsNotExist(err) {
		t.Skip("no published dataset at source commit")
	}
	d, err := read("published/raw")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("published/evidence.md")
	if err != nil || report(d) != string(want) {
		t.Fatalf("published report mismatch: %v", err)
	}
}
