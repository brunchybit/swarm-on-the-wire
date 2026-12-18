package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// retain operates on 007A's ordered revisions. Move only the victim to the
// head, retaining insertion order for every survivor, then reuse FIFO apply.
func retain(s *state, e event, policy string) (uint32, int) {
	if e.Kind == job || len(s.routes) < cap(s.routes) || policy == "fifo" {
		return s.apply(e), 0
	}
	victim, best, checks := -1, len(s.jobs)+1, 0
	for i, r := range s.routes {
		if r.Rule != e.Rule && s.current[r.Rule] == r {
			continue
		}
		if policy == "current" {
			victim = i
			break
		}
		links := 0
		for _, j := range s.jobs {
			checks++
			if j.key() == r.key() {
				links++
			}
		}
		if links < best {
			victim, best = i, links
		}
	}
	old := s.routes[victim]
	copy(s.routes[1:victim+1], s.routes[:victim])
	s.routes[0] = old
	return s.apply(e), checks
}

func retention(dir string) ([]byte, error) {
	var out bytes.Buffer
	fmt.Fprintln(&out, "seed,tick,offset,job,route,latest,slowOK,fifoRoute,currentRoute,linkedRoute,fifoLatest,currentLatest,linkedLatest,linkChecks")
	for seed := 70101; seed <= 70132; seed++ {
		data, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("%d.jsonl", seed)))
		if err != nil {
			return nil, err
		}
		if _, err = decodeRuns(data, seed); err != nil {
			return nil, fmt.Errorf("%d: %w", seed, err)
		}
		lines := bytes.Split(data, []byte("\n"))
		var slow, base trial
		if err = json.Unmarshal(lines[3], &slow); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(lines[4], &base); err != nil {
			return nil, err
		}
		states := [3]*state{newState(6, 12), newState(6, 12), newState(6, 12)}
		applied, checks, cutoffs := 0, 0, 0
		for i, x := range base.Steps {
			// All arms receive precisely the same completed prefix, including preload.
			for _, e := range base.Input.Events[applied:x.Applied] {
				for k, p := range []string{"fifo", "current", "linked"} {
					_, n := retain(states[k], e, p)
					checks += n
				}
			}
			applied = x.Applied
			q, ok := base.Input.Queries[i+1]
			if !ok {
				continue
			}
			cutoffs++
			proof, latest := reference(base.Input.Events[:x.Sent], q)
			var h, c [3]int
			for k, s := range states {
				a, r := s.project(q)
				if a[0] != x.Answer[0] || k == 0 && (a != x.Answer || r != x.Current) {
					return nil, fmt.Errorf("seed %d tick %d: baseline mismatch", seed, i+1)
				}
				h[k], c[k] = a[1], r
			}
			if c[1] != c[2] || q.Offset == 0 && (h[1] != h[2] || (x.Applied == x.Sent) != (h[1] == proof[1])) {
				return nil, fmt.Errorf("seed %d tick %d: current-version invariant", seed, i+1)
			}
			fmt.Fprintf(&out, "%d,%d,%d,%d,%d,%d,%t,%d,%d,%d,%d,%d,%d,%d\n", seed, i+1, q.Offset, q.Job, proof[1], latest, slow.Steps[i].Answer == proof, h[0], h[1], h[2], c[0], c[1], c[2], checks)
		}
		if cutoffs != 32 {
			return nil, fmt.Errorf("seed %d: %d cutoffs", seed, cutoffs)
		}
	}
	return out.Bytes(), nil
}
