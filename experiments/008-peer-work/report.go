package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
)

func checkTrial(t task, r trial) error {
	if !validateCall(r.A, prompt(t.Shared, t.Key), 0) || !validateCall(r.Private, prompt(t.Private, t.Keys), 0) || r.Poll < r.Private.End {
		return fmt.Errorf("initial calls")
	}
	w := r.Wire
	if !validWire(w, r.Mode, wire(packet{t.ID, t.Key, r.A.Text}), r.A.End) {
		return fmt.Errorf("path")
	}
	want := ""
	if timely(w.Arrived, r.Poll) {
		want = w.Received
	}
	if r.Inbox != want || !validFinal(t, want, r.Final, r.Poll) {
		return fmt.Errorf("inbox or B context")
	}
	return nil
}

const deadline = 10_000_000_000

type score struct {
	AOK, BOK, Used, Arrived, Early, Fallback int
	AI, AO, BI, BO, Calls                    int
	Time, BTime                              int64
}

func one(b bool) int {
	if b {
		return 1
	}
	return 0
}
func cost(a []call) int {
	n := 0
	for _, c := range a {
		n += c.In + c.Out
	}
	return n
}
func (s score) work() int { return s.BI + s.BO }
func grade(t task, r trial) score {
	f := r.Final[len(r.Final)-1]
	s := score{AI: r.A.In, AO: r.A.Out, Calls: 1 + len(r.Final), BI: r.Private.In, BO: r.Private.Out,
		AOK:  one(correct(r.A, t.Shared, t.Key) && r.A.End <= deadline),
		BOK:  one(correct(r.Private, t.Private, t.Keys) && correct(f, t.Shared, t.Key) && f.End <= deadline),
		Used: one(usable(r.Inbox, t.ID, t.Key)), Early: one(r.Inbox != ""), Arrived: one(r.Wire.Arrived > 0), Fallback: len(r.Final) - 1,
		BTime: f.End, Time: max(f.End, r.A.End)}
	for _, c := range r.Final {
		s.BI += c.In
		s.BO += c.Out
	}
	return s
}
func (s *score) add(v score) {
	s.AOK += v.AOK
	s.BOK += v.BOK
	s.AI += v.AI
	s.AO += v.AO
	s.BI += v.BI
	s.BO += v.BO
	s.Used += v.Used
	s.Early += v.Early
	s.Arrived += v.Arrived
	s.Fallback += v.Fallback
	s.Calls += v.Calls
	s.Time += v.Time
	s.BTime += v.BTime
}
func read(dir, name string, v any) error {
	b, e := os.ReadFile(filepath.Join(dir, name))
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func mean(d [24]float64) float64 {
	n := 0.
	for _, v := range d {
		n += v
	}
	return n / 24
}
func median(times []int64) float64 {
	if len(times) == 0 {
		return math.NaN()
	}
	slices.Sort(times)
	return float64(times[(len(times)-1)/2]) / 1000
}

type point struct {
	t      task
	values map[string]score
}

func contrasts(b *bytes.Buffer, all []point) {
	fmt.Fprint(b, "\n### Paired differences\n\nPositive means fewer B tokens. B quality is candidate minus reference in percentage points. Intervals resample 24 tasks with repeats together. Win/tie/loss counts use individual matched trials.\n\n|Candidate vs reference|Mean saved [95%]|B quality [95%]|Wins / ties / losses|Short / long means|Decision|\n|---|---|---|---|---|---|\n")
	for _, pair := range [][2]string{{"h2", "none"}, {"udp", "h2"}, {"udp", "none"}} {
		var d, q [24]float64
		var wins, losses int
		var groups [2]float64
		for _, p := range all {
			x, y := p.values[pair[0]], p.values[pair[1]]
			i := p.t.ID - 100
			v := y.work() - x.work()
			d[i] += float64(v) / 2
			q[i] += float64(x.BOK-y.BOK) * 50
			groups[i%2] += float64(v) / 24
			wins += one(v > 0)
			losses += one(v < 0)
		}
		lo, hi := interval(d)
		ql, qh := interval(q)
		outcome := "descriptive"
		if pair[0] == "h2" {
			outcome = decision(lo, hi, ql, qh, 20)
		}
		if pair[1] == "h2" {
			outcome = decision(lo, hi, ql, qh, 10)
		}
		fmt.Fprintf(b, "|%s vs %s|%.2f [%.2f, %.2f]|%+.2f [%.2f, %.2f]|%d / %d / %d|%.2f / %.2f|%s|\n", pair[0], pair[1], mean(d), lo, hi, mean(q), ql, qh, wins, 48-wins-losses, losses, groups[0], groups[1], outcome)
	}
}
func report(dir string, cal bool) ([]byte, error) {
	plans := plan(cal)
	n := len(plans)
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != n+1 {
		return nil, fmt.Errorf("invalid coverage for %s", dir)
	}
	var warm []call
	if read(dir, "warm.json", &warm) != nil || len(warm) != 2 {
		return nil, fmt.Errorf("warmups")
	}
	for _, c := range warm {
		if !validateCall(c, wrap("Return only 123."), 0) {
			return nil, fmt.Errorf("warmup")
		}
	}
	var b, detail bytes.Buffer
	var all []point
	totals := map[string]*score{"none": {}, "h2": {}, "udp": {}}
	lat := map[string][]int64{}
	probeTimes := map[string][]int64{}
	var fixtureSaved, wrongAccepted, different, probesDiffer, lateBoth, earlyBoth, payloadChanges int
	fmt.Fprint(&detail, "\n## Every observation\n\nEach link contains all calls, packets and elapsed nanoseconds from that trial start. Times in this table are milliseconds. B tokens include input and output. A zero arrival means no delivery.\n\n|Bundle|Task|Pass|Mode|A tokens|B tokens|B calls|A OK|B OK|Send|Arrival|Poll|Used|B finish|\n|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for i, p := range plans {
		var a bundle
		name := filename(i)
		if e := read(dir, name, &a); e != nil {
			return nil, e
		}
		t := taskFor(p.ID)
		if a.Plan != p || a.Task != t || len(a.Live) != 3 || len(a.Replay) != 2 || len(a.Fixtures) != 4*one(cal) {
			return nil, fmt.Errorf("bad bundle %s", name)
		}
		values := map[string]score{}
		var ref trial
		var udp string
		for j, r := range a.Live {
			if r.Mode != p.Order[j] {
				return nil, fmt.Errorf("order %s", name)
			}
			if e := checkTrial(t, r); e != nil {
				return nil, fmt.Errorf("%s %s: %w", name, r.Mode, e)
			}
			if r.Mode == "h2" {
				ref = r
			}
			if r.Mode == "udp" {
				udp = r.Wire.Payload
			}
			v := grade(t, r)
			values[r.Mode] = v
			totals[r.Mode].add(v)
			w := r.Wire
			if w.Arrived > 0 {
				lat[r.Mode] = append(lat[r.Mode], w.Arrived-w.Sent)
			}
			fmt.Fprintf(&detail, "|[%03d](raw/%s)|%d|%d|%s|%d|%d|%d|%d|%d|%.3f|%.3f|%.3f|%d|%.3f|\n", i, name, p.ID, p.Pass, r.Mode, v.AI+v.AO, v.work(), v.Calls, v.AOK, v.BOK, float64(w.Sent)/1e6, float64(w.Arrived)/1e6, float64(r.Poll)/1e6, v.Used, float64(v.BTime)/1e6)
		}
		payloadChanges += one(udp != ref.Wire.Payload)
		different += one(values["h2"].Used != values["udp"].Used)
		all = append(all, point{t, values})
		hits := 0
		for j, pr := range a.Replay {
			w := pr.Wire
			if pr.Mode != probeOrder(i)[j] || !validWire(w, pr.Mode, ref.Wire.Payload, 0) {
				return nil, fmt.Errorf("replay %s", name)
			}
			if w.Arrived > 0 {
				probeTimes[pr.Mode] = append(probeTimes[pr.Mode], w.Arrived-w.Sent)
				hits += one(w.Arrived-w.Sent <= ref.Poll-ref.Wire.Sent)
			}
		}
		probesDiffer += one(hits == 1)
		earlyBoth += one(hits == 2)
		lateBoth += one(hits == 0)
		if cal {
			for j, f := range fixtures(t) {
				got := a.Fixtures[j]
				if f.Kind != got.Kind || f.Input != got.Input || !validFinal(t, f.Input, got.Final, 0) {
					return nil, fmt.Errorf("bad fixture")
				}
				last := got.Final[len(got.Final)-1]
				if j == 1 && correct(last, t.Shared, t.Key) && cost(got.Final) < cost(a.Fixtures[0].Final) {
					fixtureSaved++
				}
				if j == 2 && !correct(last, t.Shared, t.Key) {
					wrongAccepted++
				}
			}
		}
	}
	fmt.Fprintln(&b, "# Sharing a model lookup")
	if cal {
		fmt.Fprintf(&b, "\nExcluded calibration. Correct short-prompt savings %d/4. Wrong-fixture errors %d/4.\n", fixtureSaved, wrongAccepted)
		if totals["none"].BOK < 3 || fixtureSaved < 3 || totals["h2"].Used+totals["udp"].Used < 1 {
			fmt.Fprintln(&b, "\nGATE FAILED")
		} else {
			fmt.Fprintln(&b, "\nGATE PASSED")
		}
	} else {
		contrasts(&b, all)
	}
	fmt.Fprintf(&b, "\nTotals across %d trials per path. A makes one call per trial. End times are mean seconds to final model response.\n\n|Path|A in / out|B in / out|B calls|Combined tokens|A OK|B OK|B finish|Pair finish|\n|---|---|---|---|---|---|---|---|---|\n", n)
	for _, m := range []string{"none", "h2", "udp"} {
		s := totals[m]
		fmt.Fprintf(&b, "|%s|%d / %d|%d / %d|%d|%d|%d|%d|%.3f|%.3f|\n", m, s.AI, s.AO, s.BI, s.BO, s.Calls, s.AI+s.AO+s.work(), s.AOK, s.BOK, float64(s.BTime)/float64(n)/1e9, float64(s.Time)/float64(n)/1e9)
	}
	fmt.Fprint(&b, "\n|Path|Arrived|Late|Used|Fallback|Live median µs|Probe median µs|Probes received|\n|---|---|---|---|---|---|---|---|\n")
	for _, m := range []string{"h2", "udp"} {
		s := totals[m]
		fmt.Fprintf(&b, "|%s|%d|%d|%d|%d|%.2f|%.2f|%d|\n", m, s.Arrived, s.Arrived-s.Early, s.Used, s.Fallback, median(lat[m]), median(probeTimes[m]), len(probeTimes[m]))
	}
	fmt.Fprintf(&b, "\nAcross %d bundles, live H2 and UDP payloads differed in %d and inclusion differed in %d. At the recorded H2 time budget, both matched probes fit in %d, neither fit in %d and only one fit in %d.\n", n, payloadChanges, different, earlyBoth, lateBoth, probesDiffer)
	return append(b.Bytes(), detail.Bytes()...), nil
}
func main() {
	args := os.Args[1:]
	err := fmt.Errorf("use [collect|calibrate|cal-report] DIR")
	if len(args) == 2 && (args[0] == "collect" || args[0] == "calibrate") {
		err = collect(args[1], args[0] == "calibrate")
	} else if len(args) == 1 || len(args) == 2 && args[0] == "cal-report" {
		var data []byte
		data, err = report(args[len(args)-1], len(args) == 2)
		if err == nil {
			_, err = os.Stdout.Write(data)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
