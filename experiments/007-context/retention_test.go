package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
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
	if err != nil || !bytes.Equal(data, saved) {
		t.Fatal("ledger mismatch", err)
	}
}

// Independently partition the applied prefix into four active records and
// two historical slots. Reconstruct job links from source order, without
// using retain, state or a job's version field.
func verifyChoices(t *testing.T, r trial, rows [][]string) {
	t.Helper()
	var active [4]int
	var spare [2][]int
	var jobs []int
	cursor, idx, checks := 0, 0, 0
	for i, x := range r.Steps {
		for _, e := range r.Input.Events[cursor:x.Applied] {
			if e.Kind == job {
				jobs = append(jobs, active[e.Rule])
				if len(jobs) > 12 {
					jobs = jobs[1:]
				}
				continue
			}
			retired := active[e.Rule]
			active[e.Rule] = int(e.ID)
			if retired == 0 {
				continue
			}
			for policy := range spare {
				ids := append(spare[policy], retired)
				if len(ids) > 2 {
					freq := map[int]int{}
					if policy == 1 {
						checks += len(ids) * len(jobs)
						for _, id := range jobs {
							freq[id]++
						}
					}
					slices.SortFunc(ids, func(a, b int) int {
						if freq[a] != freq[b] {
							return freq[b] - freq[a]
						}
						return b - a
					})
					ids = ids[:2]
				}
				spare[policy] = ids
			}
		}
		cursor = x.Applied
		q, ok := r.Input.Queries[i+1]
		if !ok {
			continue
		}
		row := rows[idx]
		idx++
		check := func(col, want int) {
			if row[col] != strconv.Itoa(want) {
				t.Fatalf("seed %d tick %d col %d: %s != %d", r.Seed, i+1, col, row[col], want)
			}
		}
		check(0, r.Seed)
		check(1, i+1)
		check(13, checks)
		for p, ids := range spare {
			check(11+p, active[q.Rule])
			want := 0
			for pos, id := range jobs {
				if cursor-2*(len(jobs)-1-pos) == int(q.Job) && (slices.Contains(active[:], id) || slices.Contains(ids, id)) {
					want = id
				}
			}
			check(8+p, want)
		}
	}
	if idx != 32 {
		t.Fatalf("cutoffs %d", idx)
	}
}
func TestReconstructRetention(t *testing.T) {
	b, err := os.ReadFile("retention.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(bytes.NewReader(b)).ReadAll()
	if err != nil || len(rows) != 1025 {
		t.Fatal(err, len(rows))
	}
	for i := range 32 {
		data, err := os.ReadFile(fmt.Sprintf("published/raw/%d.jsonl", 70101+i))
		if err != nil {
			t.Fatal(err)
		}
		var r trial
		if err = json.Unmarshal(bytes.Split(data, []byte("\n"))[4], &r); err != nil {
			t.Fatal(err)
		}
		verifyChoices(t, r, rows[1+i*32:1+(i+1)*32])
	}
}
