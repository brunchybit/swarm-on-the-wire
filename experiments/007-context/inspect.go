package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
)

type summary struct {
	H, C, Recent, Old, Pending, Expired, Both    int
	PeakQueue, PeakSlots, Evicted, Idle, Applied int
	Scores                                       [32]bool
}

// Derive the evidence from original event order, ignoring the job's version hint.
func reference(prefix []event, q query) (a [2]int, c int) {
	for _, e := range prefix {
		if e.Kind == route && e.Rule == q.Rule {
			c = int(e.ID)
		}
		if e.ID == q.Job {
			a[0] = int(e.ID)
			for _, r := range prefix[:e.ID-1] {
				if r.Kind == route && r.Rule == e.Rule {
					a[1] = int(r.ID)
				}
			}
		}
	}
	return a, c
}

// Determine eviction by counting subsequent records of the same kind.
// This deliberately uses neither the online indexes nor the online queue.
func resident(prefix []event, id int) bool {
	if id <= 0 || id > len(prefix) {
		return false
	}
	e := prefix[id-1]
	limit := 6
	if e.Kind == job {
		limit = 12
	}
	for _, x := range prefix[id:] {
		if x.Kind == e.Kind {
			limit--
		}
	}
	return limit > 0
}
func inspect(r trial) (summary, error) {
	var z summary
	if len(r.Steps) != ticks || r.Drops != 0 || !reflect.DeepEqual(r.Input, generate(r.Seed, r.Burst)) {
		return z, fmt.Errorf("invalid input, coverage or drops")
	}
	seen, done, index := 4, 4, 0
	events := r.Input.Events
	for i, x := range r.Steps {
		t := i + 1
		if r.Burst {
			seen = 4 + 16*(i/8) + [8]int{6, 12, 14, 16, 16, 16, 16, 16}[i%8]
		} else {
			seen = 4 + 2*t
		}
		z.PeakQueue = max(z.PeakQueue, seen-done)
		slots := min(6, 4+(done-4)/2) + min(12, (done-4)/2)
		z.PeakSlots = max(z.PeakSlots, slots+seen-done)
		before := done
		done = min(seen, done+r.Rate)
		if z.PeakQueue > 16 || done != x.Applied || seen != x.Sent || t%8 == 0 && done != seen {
			return z, fmt.Errorf("queue at %d", t)
		}
		z.Applied += done - before
		z.Idle += r.Rate - (done - before)
		var evicted []uint32
		for j := before + 1; j <= done; j++ {
			skip := 6
			if events[j-1].Kind == job {
				skip = 12
			}
			for k := j - 1; k >= 1; k-- {
				if events[k-1].Kind == events[j-1].Kind {
					skip--
					if skip == 0 {
						evicted = append(evicted, uint32(k))
						break
					}
				}
			}
		}
		if !slices.Equal(evicted, x.Evicted) {
			return z, fmt.Errorf("evictions at %d", t)
		}
		z.Evicted += len(evicted)
		q, ask := r.Input.Queries[t]
		if !ask {
			if x.Answer != ([2]int{}) || x.Current != 0 {
				return z, fmt.Errorf("unscheduled query")
			}
			continue
		}
		proof, current := reference(events[:seen], q)
		if proof[1] == 0 || current == 0 || events[proof[1]-1].Version != events[proof[0]-1].Version {
			return z, fmt.Errorf("bad oracle")
		}
		prefix := events[:done]
		expected := proof
		if !resident(prefix, proof[0]) {
			expected = [2]int{}
		} else if !resident(prefix, proof[1]) {
			expected[1] = 0
		}
		latest := 0
		for j := done; j >= 1; j-- {
			e := prefix[j-1]
			if e.Kind == route && e.Rule == q.Rule && resident(prefix, j) {
				latest = j
				break
			}
		}
		if x.Answer != expected || x.Current != latest {
			return z, fmt.Errorf("projection at %d", t)
		}
		if x.Current == current {
			z.C++
		}
		if x.Answer == proof {
			z.H++
			z.Scores[index] = true
			if q.Offset == 0 {
				z.Recent++
			} else {
				z.Old++
			}
		} else {
			missing := 0
			for _, id := range proof {
				if !resident(prefix, id) {
					missing++
					if id > done {
						z.Pending++
					} else {
						z.Expired++
					}
				}
			}
			if missing == 2 {
				z.Both++
			}
		}
		index++
	}
	if index != 32 || done != len(events) {
		return z, fmt.Errorf("incomplete")
	}
	return z, nil
}
func encodeRuns(seed int) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	for _, burst := range []bool{false, true} {
		for _, rate := range []int{2, 4, 8} {
			r := simulate(seed, burst, rate)
			if err := enc.Encode(r); err != nil {
				return nil, err
			}
		}
	}
	return b.Bytes(), nil
}
func decodeRuns(data []byte, seed int) (rows [6]summary, err error) {
	lines := bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n"))
	if len(lines) != 6 {
		return rows, fmt.Errorf("expected six trials")
	}
	for i, line := range lines {
		var r trial
		if err = json.Unmarshal(line, &r); err != nil {
			return rows, err
		}
		if r.Seed != seed || r.Burst != (i >= 3) || r.Rate != 2<<(i%3) {
			return rows, fmt.Errorf("trial order")
		}
		if rows[i], err = inspect(r); err != nil {
			return rows, fmt.Errorf("line %d: %w", i+1, err)
		}
		if i < 3 && rows[i].Scores != rows[0].Scores {
			return rows, fmt.Errorf("steady mismatch")
		}
	}
	return rows, nil
}
