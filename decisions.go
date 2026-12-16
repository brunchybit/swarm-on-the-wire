package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"swarm-on-the-wire/internal/decisions"
)

type mailbox struct {
	mu    sync.Mutex
	ready []Update
	log   *decisions.Worker
	start time.Time
}

// Snapshot the ready queue and stamp the poll under the same lock as insertion.
// A timer can release an update after the poll but before a later block choice.
func (b *mailbox) poll(w *worker, global Update) *decisions.Poll {
	b.mu.Lock()
	defer b.mu.Unlock()
	p := decisions.Poll{At: time.Since(b.start).Nanoseconds(), Global: global.Version, Local: w.local}
	for _, u := range b.ready {
		if w.known.accept(u) {
			b.log.Messages[u.Version-1].Applied = time.Since(b.start).Nanoseconds()
		}
	}
	b.ready = b.ready[:0]
	p.Applied = w.known.Version
	b.log.Polls = append(b.log.Polls, p)
	return &b.log.Polls[len(b.log.Polls)-1]
}

func decisionSearch(seed int64, rep int, c decisions.Condition) decisions.Trace {
	jobs := workload(seed, 4, false)
	if c.Blind {
		for _, job := range jobs {
			for j := range job {
				job[j].Bound = 0
			}
		}
	}
	t := decisions.Trace{Seed: int(seed), Rep: rep, Condition: c, Expected: oracle(jobs), GOMAXPROCS: runtime.GOMAXPROCS(0)}
	var boxes [4]mailbox
	var pending sync.WaitGroup
	start := time.Now()
	for i := range boxes {
		boxes[i] = mailbox{start: start, log: &t.Workers[i]}
	}
	p := tcpPath(func(i int, data []byte) {
		var u Update
		check(json.Unmarshal(data, &u))
		decoded := time.Since(start).Nanoseconds()
		b := &boxes[i]
		release := func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			m := &b.log.Messages[u.Version-1]
			m.Decoded = decoded
			b.ready = append(b.ready, u)
			m.Inserted = time.Since(start).Nanoseconds()
		}
		if c.HoldMS == 0 {
			release()
			return
		}
		pending.Add(1)
		time.AfterFunc(time.Duration(c.HoldMS)*time.Millisecond, func() { defer pending.Done(); release() })
	}, &atomic.Int64{})
	link := wire{inbox: make([]chan Update, 4), send: func(i int, u Update) {
		b := &boxes[i]
		b.mu.Lock()
		b.log.Messages = append(b.log.Messages, decisions.Message{Best: u.Best, Created: u.CreatedNS, Sent: time.Since(start).Nanoseconds()})
		b.mu.Unlock()
		p.send(i, frame(u))
	}}
	r := searchLogged(jobs, "tcp", seed, time.Duration(c.PauseMS)*time.Millisecond, 0, 1, link, boxes[:])
	p.close() // All decoder callbacks finish before waiting on the release timers.
	pending.Wait()
	t.Scanned, t.Wasted, t.Answer = r.Scanned, r.Wasted, r.Answer
	return t
}

func runDecisions(dir string) {
	for rep := 1; rep <= 3; rep++ {
		order := rand.New(rand.NewSource(int64(4004 + rep)))
		for seed := int64(4001); seed <= 4020; seed++ {
			cells := decisions.Conditions()
			order.Shuffle(len(cells), func(i, j int) { cells[i], cells[j] = cells[j], cells[i] })
			name := filepath.Join(dir, fmt.Sprintf("%d-%d.jsonl", rep, seed))
			f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
			check(err)
			enc := json.NewEncoder(f)
			for _, c := range cells {
				r := decisionSearch(seed, rep, c)
				check(enc.Encode(r))
				_, err = decisions.Analyze(r)
				check(err)
			}
			check(f.Close())
		}
	}
}
