package main

import (
	"math"
	"math/rand"
	"slices"
	"time"

	"swarm-on-the-wire/internal/decisions"
)

type block struct {
	Bound  int
	Values [64]int
}

// workload fixes the search input for a given seed, worker count and zero flag.
// Each improvement supersedes every earlier minimum. Message delivery still
// determines when a worker knows enough to skip a block.
func workload(seed int64, n int, zero bool) [][]block {
	rng := rand.New(rand.NewSource(seed))
	jobs := make([][]block, n)
	for i := range jobs {
		jobs[i] = make([]block, 48)
		for j := range jobs[i] {
			b := &jobs[i][j]
			b.Bound = rng.Intn(1000)
			// A descending frontier gives the coordinator a burst of improvements.
			if i == 0 {
				b.Bound = 1000 - 20*j
			}
			for k := range b.Values {
				if i == 0 {
					b.Values[k] = b.Bound + 1 + rng.Intn(15)
				} else {
					b.Values[k] = b.Bound + 350 + rng.Intn(1000)
				}
			}
		}
	}
	if zero {
		b := &jobs[0][36]
		b.Bound = 0
		b.Values[0] = 0
	}
	return jobs
}
func oracle(jobs [][]block) int {
	best := math.MaxInt
	for _, job := range jobs {
		for _, b := range job {
			best = min(best, slices.Min(b.Values[:]))
		}
	}
	return best
}

type Result struct {
	Mode                                                                   string
	Seed                                                                   int64
	Answer, Generated, Replaced, Sent, Dropped, Received, Applied, Pending int
	Scanned, Wasted, Decisions, LagSum, AgeSamples                         int
	AgeSumNS, ElapsedNS                                                    int64
}
type worker struct {
	box    *mailbox
	blocks []block
	local  int
	known  Update
	stats  Result
}

func (w *worker) step(in chan Update, global Update, start time.Time) {
	s := &w.stats
	var poll *decisions.Poll
	if w.box != nil {
		poll = w.box.poll(w, global)
		defer func() { poll.After = w.local }()
	}
	for len(in) > 0 {
		s.Received++
		if w.known.accept(<-in) {
			s.Applied++
		}
	}
	for len(w.blocks) > 0 {
		b := w.blocks[0]
		w.blocks = w.blocks[1:]
		s.Decisions++
		s.LagSum += global.Version - w.known.Version
		if w.known.Version > 0 {
			s.AgeSamples++
			s.AgeSumNS += time.Since(start).Nanoseconds() - w.known.CreatedNS
		}
		// Only local or delivered information can justify skipping a block.
		// In the none control, known.Best stays at math.MaxInt. The coordinator's
		// global.Best below measures wasted scans without influencing this decision.
		scan := b.Bound < min(w.local, w.known.Best)
		if poll != nil {
			poll.Choices = append(poll.Choices, decisions.Choice{At: time.Since(start).Nanoseconds(), Bound: b.Bound, Scan: scan})
		}
		if !scan {
			continue
		}
		s.Scanned += len(b.Values)
		if b.Bound >= global.Best {
			s.Wasted += len(b.Values)
		}
		w.local = min(w.local, slices.Min(b.Values[:]))
		break
	}
}

// Each round starts from one global snapshot. Only the instrumentation
// sees the snapshot. Pruning uses local and actually received values.
func run(jobs [][]block, mode string, seed int64, delay time.Duration, loss float64) Result {
	return runEvery(jobs, mode, seed, delay, loss, 3)
}

func runEvery(jobs [][]block, mode string, seed int64, delay time.Duration, loss float64, every int) Result {
	var link wire
	if mode == "none" {
		// Nil inboxes leave workers with only their own observations.
		link.inbox = make([]chan Update, len(jobs))
	} else {
		link = connect(len(jobs), len(jobs[0])+1, mode == "udp")
		defer link.close()
	}
	return search(jobs, mode, seed, delay, loss, every, link)
}

func search(jobs [][]block, mode string, seed int64, delay time.Duration, loss float64, every int, link wire) Result {
	return searchLogged(jobs, mode, seed, delay, loss, every, link, nil)
}
func searchLogged(jobs [][]block, mode string, seed int64, delay time.Duration, loss float64, every int, link wire, boxes []mailbox) Result {
	r := Result{Mode: mode, Seed: seed, Answer: math.MaxInt}
	rng := rand.New(rand.NewSource(seed))
	global := Update{Task: seed, Best: math.MaxInt}
	workers := make([]worker, len(jobs))
	steps := make([]chan Update, len(jobs))
	done := make(chan int, len(jobs))
	var start time.Time
	for i, job := range jobs {
		workers[i] = worker{blocks: job, known: global, local: math.MaxInt}
		if boxes != nil {
			workers[i].box = &boxes[i]
		}
		steps[i] = make(chan Update)
		defer close(steps[i])
		go func() {
			for snapshot := range steps[i] {
				workers[i].step(link.inbox[i], snapshot, start)
				done <- i
			}
		}()
	}
	var queue []Update
	start = time.Now()
	if boxes != nil {
		start = boxes[0].start
	}
	for round := 0; ; round++ {
		active := 0
		for i := range workers {
			if len(workers[i].blocks) > 0 {
				steps[i] <- global
				active++
			}
		}
		if active == 0 {
			break
		}
		remaining := false
		for range active {
			i := <-done
			remaining = remaining || len(workers[i].blocks) > 0
			r.Answer = min(r.Answer, workers[i].local)
		}
		if !remaining || r.Answer == 0 {
			break
		}
		if r.Answer < global.Best {
			global = Update{seed, global.Version + 1, r.Answer, time.Since(start).Nanoseconds()}
			// Maintain the ground truth for wasted scans even in the control.
			if mode != "none" {
				r.Generated += len(jobs)
				if mode != "fifo" && len(queue) > 0 {
					r.Replaced += len(jobs)
					queue = nil
				}
				queue = append(queue, global)
			}
		}
		// Offer a broadcast after the first round and every configured interval thereafter.
		if round%every == 0 && len(queue) > 0 {
			for i := range workers {
				r.Sent++
				if mode == "udp" && rng.Float64() < loss {
					r.Dropped++
					continue
				}
				link.send(i, queue[0])
			}
			queue = queue[1:]
		}
		time.Sleep(delay)
	}
	r.ElapsedNS = time.Since(start).Nanoseconds()
	r.Pending = len(queue) * len(jobs)
	for _, w := range workers {
		s := w.stats
		r.Received += s.Received
		r.Applied += s.Applied
		r.Scanned += s.Scanned
		r.Wasted += s.Wasted
		r.Decisions += s.Decisions
		r.LagSum += s.LagSum
		r.AgeSumNS += s.AgeSumNS
		r.AgeSamples += s.AgeSamples
	}
	return r
}
