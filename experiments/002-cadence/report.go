// Paired analysis for the fixed design in experiment 002.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var periods = []int{1, 2, 3, 5, 10, 20}

type row struct {
	Mode                                                                  string
	Rep, Seed, Every, Scanned, Wasted, Workers, DelayNS, Answer, Expected int
	Generated, Replaced, Pending, Sent, Dropped, Received, Applied        int
	Zero                                                                  bool
	UDPLoss                                                               float64
}

func valid(r row) bool {
	return r.Seed >= 1001 && r.Seed <= 1024 && slices.Contains(periods, r.Every) &&
		(r.Mode == "fifo" || r.Mode == "latest") && r.Workers == 4 && !r.Zero && r.DelayNS == 1000000 && r.UDPLoss == 0 &&
		r.Expected > 0 && r.Answer == r.Expected && r.Scanned >= 256 && r.Scanned <= 4*48*64 && r.Scanned%64 == 0 &&
		r.Wasted >= 0 && r.Wasted <= r.Scanned && r.Generated == r.Replaced+r.Pending+r.Sent &&
		r.Dropped == 0 && r.Sent >= r.Received && r.Received >= r.Applied && min(r.Applied, r.Replaced, r.Pending) >= 0 &&
		(r.Replaced == 0 || r.Every > 1 && r.Mode == "latest") && (r.Every > 1 || r.Pending == 0)
}

type cell struct {
	fifo, latest         [3]int
	fifoLine, latestLine [3]int
	replaced             int
}

func sum(a [3]int) int         { return a[0] + a[1] + a[2] }
func (c cell) saving() float64 { return float64(sum(c.fifo)-sum(c.latest)) / 3 }

type dataset map[int][]cell

func read(dir string) (dataset, error) {
	d := dataset{}
	for _, k := range periods {
		d[k] = make([]cell, 24)
	}
	var answers [24]int
	for rep := 1; rep <= 3; rep++ {
		name := filepath.Join(dir, fmt.Sprintf("%d.jsonl", rep))
		f, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		s := bufio.NewScanner(f)
		line := 0
		for s.Scan() {
			line++
			var r row
			if err := json.Unmarshal(s.Bytes(), &r); err != nil {
				return nil, fmt.Errorf("%s:%d: %w", name, line, err)
			}
			if r.Rep != rep || !valid(r) {
				return nil, fmt.Errorf("%s:%d invalid observation", name, line)
			}
			i := r.Seed - 1001
			if answers[i] != 0 && answers[i] != r.Answer {
				return nil, fmt.Errorf("%s:%d inconsistent minimum", name, line)
			}
			answers[i] = r.Answer
			c := &d[r.Every][i]
			counts, lines := &c.fifo, &c.fifoLine
			if r.Mode == "latest" {
				counts, lines = &c.latest, &c.latestLine
			}
			if lines[rep-1] != 0 {
				return nil, fmt.Errorf("%s:%d duplicate condition", name, line)
			}
			counts[rep-1], lines[rep-1] = r.Scanned, line
			c.replaced += r.Replaced
		}
		if err := s.Err(); err != nil {
			return nil, err
		}
		if line != 288 {
			return nil, fmt.Errorf("%s expected 288 rows, got %d", name, line)
		}
	}
	return d, nil
}

func interval(diffs [24]float64) (float64, float64, string) {
	rng := rand.New(rand.NewSource(2002))
	samples := make([]float64, 10000)
	for i := range samples {
		for range diffs {
			samples[i] += diffs[rng.Intn(len(diffs))]
		}
		samples[i] /= 24
	}
	slices.Sort(samples)
	low, high := samples[249], samples[9749]
	decision := "inconclusive"
	if low > 64 {
		decision = "supported"
	} else if high <= 64 {
		decision = "against"
	}
	return low, high, decision
}

func links(scans, lines [3]int) string {
	parts := []string{}
	for i, v := range scans {
		parts = append(parts, fmt.Sprintf("[%d](raw/%d.jsonl#L%d)", v, i+1, lines[i]))
	}
	return strings.Join(parts, " / ")
}

func report(d dataset) string {
	var out strings.Builder
	var diffs [24]float64
	mean := 0.0
	for i := range diffs {
		diffs[i] = d[3][i].saving() - d[1][i].saving()
		mean += diffs[i] / 24
	}
	low, high, decision := interval(diffs)
	fmt.Fprintf(&out, `# Evidence for experiment 002

[Protocol](README.md) · [Manifest](manifest.json) · 864 correct searches across 24 seeds

## Primary comparison

Moving from every round to every third round changed the saving from replacing queued updates by **%.1f values per search** (paired 95%% bootstrap interval %.1f to %.1f). The decision for the prespecified 64-value threshold was **%s**.

Positive savings mean FIFO scanned more. Each row averages 72 searches per policy. Replacements count recipient updates per latest-only search. The last columns count seeds by whether latest-only scanned fewer, equal or more values across three repeats.

| Every (rounds) | FIFO | Latest | Saved | Replacements | Fewer | Equal | More |
|---:|---:|---:|---:|---:|---:|---:|---:|
`, mean, low, high, decision)
	for _, k := range periods {
		var a, b, replaced, win, tie, lose int
		for _, c := range d[k] {
			a += sum(c.fifo)
			b += sum(c.latest)
			replaced += c.replaced
			switch {
			case c.saving() > 0:
				win++
			case c.saving() == 0:
				tie++
			default:
				lose++
			}
		}
		fmt.Fprintf(&out, "| %d | %.1f | %.1f | %.1f | %.1f | %d | %d | %d |\n", k, float64(a)/72, float64(b)/72, float64(a-b)/72, float64(replaced)/72, win, tie, lose)
	}
	out.WriteString("\n## Every observation\n\nEach count links to its raw row. Repetitions appear in order.\n")
	for _, k := range periods {
		fmt.Fprintf(&out, "\n### Interval %d\n\n| Seed | FIFO | Latest | Mean saved |\n|---:|---:|---:|---:|\n", k)
		for i, c := range d[k] {
			fmt.Fprintf(&out, "| %d | %s | %s | %.1f |\n", 1001+i, links(c.fifo, c.fifoLine), links(c.latest, c.latestLine), c.saving())
		}
	}
	return out.String()
}

func main() {
	dir := "published/raw"
	if len(os.Args) == 2 {
		dir = os.Args[1]
	} else if len(os.Args) > 2 {
		log.Fatal("expected one raw directory")
	}
	d, err := read(dir)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(report(d))
}
