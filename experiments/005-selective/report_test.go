package main

import (
	"bytes"
	"os"
	"swarm-on-the-wire/internal/selective"
	"testing"
)

func TestCriteria(t *testing.T) {
	if decision(10, 11) != "inconclusive" || decision(9, 10) != "against" || decision(10.01, 12) != "supported" {
		t.Fatal("threshold")
	}
	var a [100]float64
	for i := range a {
		a[i] = 12
	}
	if l, h := interval(a); l != 12 || h != 12 {
		t.Fatal(l, h)
	}
	if _, err := report(t.TempDir()); err == nil {
		t.Fatal("accepted missing data")
	}
}
func TestPublished(t *testing.T) {
	want, err := os.ReadFile("published/evidence.md")
	if os.IsNotExist(err) {
		t.Skip("no published evidence in source commit")
	}
	got, e := report("published/raw")
	if err != nil || e != nil || !bytes.Equal(want, got) {
		t.Fatal(err, e, "archive mismatch")
	}
}

func TestCostAccounting(t *testing.T) {
	a := selective.Row{Up: 10, Updates: 2}
	b := selective.Row{Up: 14, Updates: 1}
	c := comparison{size: 4}
	c.add(0, a, b)
	if c.ties != 1 || c.sum != 0 {
		t.Fatal(c.sum)
	}
	c = comparison{size: 20}
	c.add(0, a, b)
	if c.sum != 32 || c.wins != 1 {
		t.Fatal(c.sum)
	}
}
