// Package selective independently replays the 005 logs from block summaries.
package selective

import (
	"fmt"
	"math"
	"reflect"
)

var Modes = [4]string{"local", "broadcast", "informed", "targeted"}

type Block struct{ Bound, Minimum int }
type Report struct {
	Local int
	More  bool
	Bound int
}
type Round struct {
	Reports                [4]Report
	Delivered, Scans, Sent [4]int
	Global                 int
}
type Row struct {
	Seed                                                                  int64
	Mode                                                                  string
	Input                                                                 [4][48]Block
	Rounds                                                                []Round
	Answer, Expected, Scanned, Reports, Fields, Updates, Checks, Up, Down int
}

func Validate(rows [4]Row) error {
	var reference [4][]int
	for k, r := range rows {
		if r.Seed != rows[0].Seed || r.Input != rows[0].Input || r.Mode != Modes[k] {
			return fmt.Errorf("unmatched seed, input or policy at arm %d", k)
		}
		ids, err := replay(r)
		if err != nil {
			return fmt.Errorf("seed %d %s: %w", r.Seed, r.Mode, err)
		}
		if k == 1 {
			reference = ids
		}
		if k > 1 && !reflect.DeepEqual(reference, ids) {
			return fmt.Errorf("scan sequence changed for seed %d", r.Seed)
		}
	}
	return nil
}

func replay(r Row) ([4][]int, error) {
	var ids [4][]int
	var next, local, known, version [4]int
	best, oracle := math.MaxInt, math.MaxInt
	for i, blocks := range r.Input {
		local[i], known[i] = math.MaxInt, math.MaxInt
		for _, b := range blocks {
			if b.Bound < 0 || b.Minimum <= 0 || b.Minimum < b.Bound {
				return ids, fmt.Errorf("invalid bound or minimum")
			}
			oracle = min(oracle, b.Minimum)
		}
	}
	reports, fields, updates, checks, values, global := 0, 0, 0, 0, 0, 0
	for t, q := range r.Rounds {
		prev := best
		active := 0
		for i, blocks := range r.Input {
			if next[i] == 48 {
				if q.Reports[i] != (Report{}) || q.Scans[i] != 0 || q.Delivered[i] != 0 {
					return ids, fmt.Errorf("finished worker active")
				}
				continue
			}
			active++
			reports++
			if q.Delivered[i] != version[i] {
				return ids, fmt.Errorf("delivery mismatch")
			}
			scan := 0
			for next[i] < 48 {
				b := blocks[next[i]]
				next[i]++
				if b.Bound < local[i] && b.Bound < known[i] {
					scan = next[i]
					ids[i] = append(ids[i], scan)
					values += 64
					local[i] = min(local[i], b.Minimum)
					break
				}
			}
			best = min(best, local[i])
			rep := Report{Local: local[i], More: next[i] < 48}
			if r.Mode == "targeted" && rep.More {
				fields++
				rep.Bound = -1
				for _, b := range blocks[next[i]:] {
					checks++
					if b.Bound < min(known[i], local[i]) {
						rep.Bound = b.Bound
						break
					}
				}
			}
			if q.Scans[i] != scan || q.Reports[i] != rep {
				return ids, fmt.Errorf("round %d worker %d invalid scan or report", t+1, i)
			}
		}
		if best < prev {
			global++
		}
		if active == 0 || global != q.Global {
			return ids, fmt.Errorf("invalid round or version")
		}
		for i, rep := range q.Reports {
			send := false
			if rep.More {
				switch r.Mode {
				case "broadcast":
					send = best < prev
				case "informed":
					send = best < min(prev, local[i], known[i])
				case "targeted":
					// Compare first eligible blocks with and without delivery.
					for _, b := range r.Input[i][next[i]:] {
						if b.Bound < min(local[i], known[i]) {
							send = b.Bound >= best
							break
						}
					}
				}
			}
			want := 0
			if send {
				updates++
				want = global
				known[i] = best
				version[i] = global
			}
			if q.Sent[i] != want {
				return ids, fmt.Errorf("round %d worker %d invalid send", t+1, i)
			}
		}
	}
	if next != [4]int{48, 48, 48, 48} || best != oracle || r.Answer != oracle || r.Expected != oracle {
		return ids, fmt.Errorf("incomplete search or wrong answer")
	}
	if reports != r.Reports || fields != r.Fields || updates != r.Updates || checks != r.Checks || values != r.Scanned || r.Up != 5*reports+4*fields || r.Down != 96*updates {
		return ids, fmt.Errorf("totals disagree")
	}
	return ids, nil
}
