package main

import (
	"reflect"
	"testing"
	"time"
)

func TestBounds(t *testing.T) {
	for seed := int64(1); seed <= 30; seed++ {
		for _, zero := range []bool{false, true} {
			jobs := workload(seed, 4, zero)
			if len(jobs) != 4 || !reflect.DeepEqual(jobs, workload(seed, 4, zero)) || (oracle(jobs) == 0) != zero {
				t.Fatal(seed, zero)
			}
			for _, blocks := range jobs {
				for _, b := range blocks {
					for _, v := range b.Values {
						if v < b.Bound || b.Bound < 0 {
							t.Fatal(b)
						}
					}
				}
			}
		}
	}
}
func TestStale(t *testing.T) {
	w := Update{Task: 1, Version: 5, Best: 9}
	for _, u := range []Update{{2, 6, 4, 0}, {1, 5, 9, 0}, {1, 3, 12, 0}} {
		if w.accept(u) {
			t.Fatal(u)
		}
	}
	if !w.accept(Update{1, 6, 3, 10}) || w.Best != 3 {
		t.Fatal(w)
	}
}
func TestSearch(t *testing.T) {
	for _, mode := range []string{"fifo", "latest", "udp"} {
		for _, zero := range []bool{true, false} {
			for _, loss := range []float64{0, 1} {
				jobs := workload(42, 4, zero)
				r := run(jobs, mode, 42, time.Millisecond, loss)
				if r.Answer != oracle(jobs) || r.Sent == 0 || r.Generated != r.Sent+r.Replaced+r.Pending {
					t.Fatal(r)
				}
				if (mode == "fifo") != (r.Replaced == 0) {
					t.Fatal(r)
				}
				if mode == "udp" && loss == 1 {
					if r.Received != 0 {
						t.Fatal(r)
					}
				} else if r.Applied == 0 {
					t.Fatal(r)
				}
			}
		}
	}
}
