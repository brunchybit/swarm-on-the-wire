package main

import "math/rand"

const (
	route = 1
	job   = 2
	ticks = 112
)

type event struct{ ID, Kind, Rule, Version uint32 }
type query struct {
	Job, Rule uint32
	Offset    int
}
type stream struct {
	Events  []event
	Queries map[int]query
}

func arrivals(t int, burst bool) int {
	if !burst {
		return 2
	}
	return [8]int{6, 6, 2, 2}[(t-1)%8]
}
func generate(seed int, burst bool) stream {
	rng := rand.New(rand.NewSource(int64(seed)))
	questions := rand.New(rand.NewSource(int64(seed + 100000)))
	order := rand.New(rand.NewSource(int64(seed + 200000))).Perm(32)
	var recent [32]bool
	for _, i := range order[:16] {
		recent[i] = true
	}
	s := stream{Queries: map[int]query{}}
	var versions [4]uint32
	emit := func(kind, key uint32) {
		if kind == route {
			versions[key]++
		}
		s.Events = append(s.Events, event{uint32(len(s.Events) + 1), kind, key, versions[key]})
	}
	for i := range uint32(4) {
		emit(route, i)
	}
	for t := 1; t <= ticks; t++ {
		for range arrivals(t, burst) / 2 {
			emit(route, uint32(rng.Intn(4)))
			emit(job, uint32(rng.Intn(4)))
		}
		if t >= 12 && t <= 105 && t%3 == 0 {
			offset := 1 + questions.Intn(11)
			if recent[len(s.Queries)] {
				offset = 0
			}
			s.Queries[t] = query{uint32(len(s.Events) - 2*offset), uint32(questions.Intn(4)), offset}
		}
	}
	return s
}

type key struct{ Rule, Version uint32 }

func (e event) key() key { return key{e.Rule, e.Version} }

type state struct {
	queue        [16]event
	depth, drops int
	routes, jobs []event
	byVersion    map[key]uint32
	byJob        map[uint32]key
	current      [4]event
}

func newState(routes, jobs int) *state {
	return &state{routes: make([]event, 0, routes), jobs: make([]event, 0, jobs), byVersion: map[key]uint32{}, byJob: map[uint32]key{}}
}
func (s *state) receive(e event) {
	if s.depth == len(s.queue) {
		s.drops++
		return
	}
	s.queue[s.depth] = e
	s.depth++
}

// A record has one stable identity. Duplicate resident facts do not refresh expiry.
func (s *state) apply(e event) uint32 {
	var evicted uint32
	if e.Kind == job {
		if _, ok := s.byJob[e.ID]; ok {
			return 0
		}
		if len(s.jobs) == cap(s.jobs) {
			evicted = s.jobs[0].ID
			delete(s.byJob, evicted)
			s.jobs = s.jobs[:copy(s.jobs, s.jobs[1:])]
		}
		s.byJob[e.ID] = e.key()
		s.jobs = append(s.jobs, e)
	} else {
		if _, ok := s.byVersion[e.key()]; ok {
			return 0
		}
		if len(s.routes) == cap(s.routes) {
			old := s.routes[0]
			evicted = old.ID
			delete(s.byVersion, old.key())
			s.routes = s.routes[:copy(s.routes, s.routes[1:])]
			if s.current[old.Rule] == old {
				s.current[old.Rule] = event{}
				for _, r := range s.routes {
					if r.Rule == old.Rule && r.Version > s.current[r.Rule].Version {
						s.current[r.Rule] = r
					}
				}
			}
		}
		s.routes = append(s.routes, e)
		s.byVersion[e.key()] = e.ID
		if e.Version > s.current[e.Rule].Version {
			s.current[e.Rule] = e
		}
	}
	return evicted
}
func (s *state) service(rate int) []uint32 {
	var evictions []uint32
	n := min(s.depth, rate)
	for _, e := range s.queue[:n] {
		if id := s.apply(e); id != 0 {
			evictions = append(evictions, id)
		}
	}
	copy(s.queue[:], s.queue[n:s.depth])
	s.depth -= n
	clear(s.queue[s.depth:])
	return evictions
}
func (s *state) project(q query) (h [2]int, current int) {
	if k, ok := s.byJob[q.Job]; ok {
		h = [2]int{int(q.Job), int(s.byVersion[k])}
	}
	return h, int(s.current[q.Rule].ID)
}

type step struct {
	Sent, Applied int      // inclusive event IDs. Queue is (Applied,Sent].
	Evicted       []uint32 `json:",omitempty"`
	Answer        [2]int
	Current       int
}
type trial struct {
	Seed  int
	Burst bool
	Rate  int
	Input stream
	Steps []step
	Drops int
}

func simulate(seed int, burst bool, rate int) trial {
	r := trial{Seed: seed, Burst: burst, Rate: rate, Input: generate(seed, burst)}
	s := newState(6, 12)
	for _, e := range r.Input.Events[:4] {
		s.apply(e)
	}
	sent := 4
	for t := 1; t <= ticks; t++ {
		end := sent + arrivals(t, burst)
		for _, e := range r.Input.Events[sent:end] {
			s.receive(e)
		}
		sent = end
		x := step{Sent: sent, Evicted: s.service(rate), Applied: sent - s.depth}
		if q, ok := r.Input.Queries[t]; ok {
			x.Answer, x.Current = s.project(q)
		}
		r.Steps = append(r.Steps, x)
	}
	r.Drops = s.drops
	return r
}
