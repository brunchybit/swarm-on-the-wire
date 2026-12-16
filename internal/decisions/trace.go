// Package decisions describes and audits the traces from experiment 004.
package decisions

import (
	"fmt"
	"math"
	"slices"
)

type Condition struct {
	PauseMS, HoldMS int
	Blind           bool
}

func Conditions() []Condition {
	return []Condition{{1, 0, false}, {1, 2, false}, {4, 0, false}, {4, 2, false}, {1, 0, true}, {1, 2, true}}
}

// Messages are in send order. A one-based index identifies the version.
// All times are nanoseconds from a shared monotonic origin for this search.
type Message struct {
	Best                                      int
	Created, Sent, Decoded, Inserted, Applied int64
}
type Choice struct {
	At    int64
	Bound int
	Scan  bool
}
type Poll struct {
	At                            int64
	Global, Applied, Local, After int
	Choices                       []Choice
}
type Worker struct {
	Messages []Message
	Polls    []Poll
}
type Trace struct {
	Condition
	Seed, Rep, Answer, Expected, Scanned, Wasted, GOMAXPROCS int
	Workers                                                  [4]Worker
}
type Stats struct {
	Scanned, Avoidable, StaleSame, Opportunities, Missed, InFlight, Held, Unread int
}

// Analyze replays block decisions without changing the live workers.
// It counts a deadline miss only if the addressed worker has another poll.
func Analyze(t Trace) (Stats, error) {
	var s Stats
	if !slices.Contains(Conditions(), t.Condition) || t.Answer != t.Expected || t.Answer <= 0 || t.Rep < 1 || t.Rep > 3 {
		return s, fmt.Errorf("invalid condition or answer")
	}
	answer := math.MaxInt
	ref := t.Workers[0].Messages
	for id, w := range t.Workers {
		if len(w.Messages) != len(ref) || len(w.Polls) == 0 {
			return s, fmt.Errorf("worker %d missing events", id)
		}
		best := []int{math.MaxInt}
		next := 0
		for j, m := range w.Messages {
			if m.Best != ref[j].Best || m.Created != ref[j].Created || m.Best <= 0 || m.Best >= best[j] || m.Created <= 0 || m.Sent < m.Created || m.Decoded < m.Sent || m.Inserted < m.Decoded+int64(t.HoldMS)*1000000 || m.Applied < 0 || j > 0 && m.Sent <= w.Messages[j-1].Sent {
				return s, fmt.Errorf("worker %d invalid message %d", id, j+1)
			}
			best = append(best, m.Best)
			for next < len(w.Polls) && w.Polls[next].At <= m.Sent {
				next++
			}
			if next < len(w.Polls) {
				s.Opportunities++
				if m.Inserted > w.Polls[next].At {
					s.Missed++
				}
			}
		}
		local, blocks, lastVersion := math.MaxInt, 0, 0
		var last int64
		for pi, p := range w.Polls {
			if len(p.Choices) == 0 || p.Local != local || p.At <= last || p.Global < 0 || p.Global >= len(best) || p.Applied < lastVersion || p.Applied > p.Global {
				return s, fmt.Errorf("worker %d invalid poll %d", id, pi)
			}
			global, known := 0, 0
			for j, m := range w.Messages {
				if m.Sent <= p.At {
					global = j + 1
				}
				if m.Applied != 0 && m.Applied <= p.Choices[0].At {
					if m.Applied < m.Inserted || m.Inserted > p.At {
						return s, fmt.Errorf("invalid application")
					}
					known = j + 1
				}
			}
			if p.Global != global || p.Applied != known {
				return s, fmt.Errorf("worker %d version mismatch", id)
			}
			lastVersion = p.Applied
			last = p.At
			for j, b := range p.Choices {
				if b.At < last || b.Bound < 0 || t.Blind && b.Bound != 0 || b.Scan != (b.Bound < min(local, best[known])) || b.Scan && j != len(p.Choices)-1 {
					return s, fmt.Errorf("invalid choice worker %d poll %d", id, pi)
				}
				last = b.At
				blocks++
				if b.Scan {
					s.Scanned += 64
				}
				if b.Scan && b.Bound >= best[global] {
					s.Avoidable++
					// Classify the first coordinator improvement sufficient to skip this block.
					v := known + 1
					for best[v] > b.Bound {
						v++
					}
					m := w.Messages[v-1]
					switch {
					case m.Decoded > p.At:
						s.InFlight++
					case m.Inserted > p.At:
						s.Held++
					default:
						s.Unread++
					}
				} else if known < global {
					s.StaleSame++
				}
			}
			if p.After < 1 || p.After > local || p.After != local && !p.Choices[len(p.Choices)-1].Scan {
				return s, fmt.Errorf("invalid local minimum")
			}
			local = p.After
		}
		if blocks != 48 {
			return s, fmt.Errorf("worker %d covered %d blocks", id, blocks)
		}
		answer = min(answer, local)
	}
	if answer != t.Expected || t.Scanned != s.Scanned || t.Wasted != 64*s.Avoidable || t.Blind && s.Scanned != 12288 {
		return s, fmt.Errorf("search totals disagree")
	}
	return s, nil
}
