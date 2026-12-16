package main

import (
	"os"
	"strings"
	"testing"
)

func TestRanks(t *testing.T) {
	a := []int64{50, 10, 40, 20}
	if rank(a, 50) != 20 || rank(a, 95) != 50 || rank(a, 99) != 50 || a[0] != 50 {
		t.Fatal(a)
	}
}
func TestDecisions(t *testing.T) {
	for _, tc := range []struct {
		v       float64
		missing bool
		want    string
	}{{10000, false, "against"}, {10001, false, "supported"}, {50000, true, "inconclusive"}} {
		var a [20]float64
		for i := range a {
			a[i] = tc.v
		}
		low, high := bootstrap(a)
		if low != tc.v || high != tc.v || decision(low, high, tc.missing) != tc.want {
			t.Fatal(tc)
		}
	}
	if decision(9999, 10001, false) != "inconclusive" {
		t.Fatal("straddled threshold")
	}
}
func TestValidate(t *testing.T) {
	r := row{Mode: "tcp", Rep: 1, Every: 3, Seed: 3001, Expected: 42, Answer: 42, Generated: 4, Sent: 4, SocketBytes: 384, LatencyNS: []int64{70, 80, 90, 100}, Scanned: 256, Workers: 4, DelayNS: 1000000, ElapsedNS: 1000, Decisions: 192}
	if !valid(r) {
		t.Fatal(r)
	}
	for _, change := range []func(*row){
		func(x *row) { x.Answer++ }, func(x *row) { x.LatencyNS = nil }, func(x *row) { x.SocketBytes++ }, func(x *row) { x.Received = 5 }, func(x *row) { x.Dropped = 1 }, func(x *row) { x.Every = 7 },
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
		t.Skip("no published data at source commit")
	}
	d, err := read("published/raw")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("published/evidence.md")
	if err != nil || report(d) != string(want) {
		t.Fatalf("report mismatch: %v", err)
	}
}

func TestPrimaryPairsSearchMedians(t *testing.T) {
	d := data{}
	for seed := 3001; seed <= 3020; seed++ {
		for rep := 1; rep <= 3; rep++ {
			d[key{"h2", seed, 3, rep}] = row{Sent: 3, LatencyNS: []int64{10, 22000, 300000}, Scanned: 512}
			d[key{"udp", seed, 3, rep}] = row{Sent: 1, LatencyNS: []int64{2000}, Scanned: 384}
		}
	}
	if s := primary(d); !strings.Contains(s, "20.00 µs") || !strings.Contains(s, "128.00 values") || !strings.Contains(s, "supported") {
		t.Fatal(s)
	}
	d[key{"udp", 3001, 3, 1}] = row{Sent: 2, LatencyNS: []int64{2000}, Scanned: 384}
	if !strings.Contains(primary(d), "inconclusive") {
		t.Fatal("delivery gap ignored")
	}
}
