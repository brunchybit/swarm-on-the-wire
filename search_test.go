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

func TestNoBroadcastControl(t *testing.T) {
	for _, zero := range []bool{false, true} {
		jobs := workload(42, 4, zero)
		r := run(jobs, "none", 42, 0, 0)
		if r.Answer != oracle(jobs) || r.Generated != 0 || r.Replaced != 0 || r.Sent != 0 || r.Dropped != 0 || r.Pending != 0 || r.Received != 0 || r.Applied != 0 || r.AgeSamples != 0 {
			t.Fatalf("control must solve the search without observations: %+v", r)
		}
		// Total UDP loss should leave workers with exactly the same information.
		lost := run(jobs, "udp", 42, 0, 1)
		if r.Scanned != lost.Scanned || r.Decisions != lost.Decisions || r.Wasted != lost.Wasted || r.LagSum != lost.LagSum || r.Wasted == 0 {
			t.Fatalf("control %+v, total loss %+v", r, lost)
		}
	}
}

func TestSendInterval(t *testing.T) {
	// Ten strictly improving blocks, with nine chances to enqueue an update.
	blocks := make([]block, 10)
	for i := range blocks {
		for j := range blocks[i].Values {
			blocks[i].Values[j] = 10 - i
		}
	}
	for _, tc := range []struct {
		mode                              string
		interval, sent, replaced, pending int
	}{
		{"latest", 1, 9, 0, 0}, {"fifo", 3, 3, 0, 6}, {"latest", 3, 3, 5, 1}, {"latest", 20, 1, 7, 1},
	} {
		r := runEvery([][]block{blocks}, tc.mode, 99, 0, 0, tc.interval)
		if r.Answer != 1 || r.Sent != tc.sent || r.Replaced != tc.replaced || r.Pending != tc.pending {
			t.Fatal(tc, r)
		}
	}
}
