package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"time"

	"swarm-on-the-wire/internal/selective"
)

// No job data, trace or seed crosses the routing boundary.
type sender struct {
	best, version int
	delivered     [4]int
}

func (s *sender) route(mode string, reports [4]selective.Report) (sent [4]int) {
	before := s.best
	for _, r := range reports {
		if r.Local > 0 && (s.best == 0 || r.Local < s.best) {
			s.best = r.Local
		}
	}
	improved := before != s.best
	if improved {
		s.version++
	}
	for i, r := range reports {
		if !r.More {
			continue
		}
		needed := s.best < r.Local && (s.delivered[i] == 0 || s.best < s.delivered[i])
		send := false
		switch mode {
		case "local":
		case "broadcast":
			send = improved
		case "informed":
			send = improved && needed
		case "targeted":
			send = needed && r.Bound >= s.best
		default:
			panic("invalid policy")
		}
		if send {
			sent[i] = s.version
			s.delivered[i] = s.best
		}
	}
	return
}

func candidate(job []block, best int) (int, int) {
	for i, b := range job {
		if b.Bound < best {
			return b.Bound, i + 1
		}
	}
	return -1, len(job)
}

func simulate(seed int64, jobs [][]block) (rows [4]selective.Row) {
	expected := oracle(jobs)
	// Block summaries are audit data, never inputs to the sender.
	var input [4][48]selective.Block
	for i, job := range jobs {
		for j, b := range job {
			input[i][j] = selective.Block{Bound: b.Bound, Minimum: slices.Min(b.Values[:])}
		}
	}
	for k, mode := range selective.Modes {
		r := &rows[k]
		r.Seed, r.Mode, r.Expected, r.Input = seed, mode, expected, input
		var s sender
		var workers [4]worker
		var inbox [4]chan Update
		for i, job := range jobs {
			workers[i] = worker{blocks: job, local: math.MaxInt, known: Update{Task: seed, Best: math.MaxInt}}
			inbox[i] = make(chan Update, 1)
		}
		start := time.Now()
		for {
			var round selective.Round
			remaining := false
			for i := range workers {
				w := &workers[i]
				if len(w.blocks) == 0 {
					continue
				}
				// Reuse the ordinary worker. Its timing counters are excluded from this model.
				scanned := w.stats.Scanned
				w.step(inbox[i], Update{Version: s.version, Best: math.MaxInt}, start)
				round.Delivered[i] = w.known.Version
				if w.stats.Scanned > scanned {
					round.Scans[i] = 48 - len(w.blocks)
					r.Scanned += 64
				}
				rep := selective.Report{Local: w.local, More: len(w.blocks) > 0}
				remaining = remaining || rep.More
				if mode == "targeted" && rep.More {
					bound, n := candidate(w.blocks, min(w.local, w.known.Best))
					rep.Bound = bound
					r.Checks += n
					r.Fields++
				}
				round.Reports[i] = rep
				r.Reports++
			}
			round.Sent = s.route(mode, round.Reports)
			round.Global = s.version
			for i, v := range round.Sent {
				if v > 0 {
					inbox[i] <- Update{Task: seed, Version: v, Best: s.best}
					r.Updates++
				}
			}
			r.Rounds = append(r.Rounds, round)
			if !remaining {
				break
			}
		}
		r.Answer = s.best
		r.Up = 5*r.Reports + 4*r.Fields
		r.Down = 96 * r.Updates
	}
	return
}

func runSelective(dir string) {
	files, err := os.ReadDir(dir)
	check(err)
	if len(files) > 0 {
		panic("selective requires an empty directory")
	}
	for seed := int64(5001); seed <= 5100; seed++ {
		rows := simulate(seed, workload(seed, 4, false))
		f, err := os.OpenFile(filepath.Join(dir, fmt.Sprintf("%d.jsonl", seed)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		check(err)
		enc := json.NewEncoder(f)
		for _, row := range rows {
			check(enc.Encode(row))
		}
		check(f.Close())
		check(selective.Validate(rows))
	}
}
