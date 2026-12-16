// Recompute 004 from the worker polls and update histories.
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

	"swarm-on-the-wire/internal/decisions"
)

type observation struct {
	decisions.Stats
	line int
}
type dataset [20][3][6]observation

func readFile(name string, seed, rep int) ([6]observation, error) {
	var cells [6]observation
	f, err := os.Open(name)
	if err != nil {
		return cells, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1024*1024)
	count := 0
	for sc.Scan() {
		count++
		var t decisions.Trace
		if err := json.Unmarshal(sc.Bytes(), &t); err != nil {
			return cells, err
		}
		s, err := decisions.Analyze(t)
		if err != nil {
			return cells, fmt.Errorf("%s:%d %w", name, count, err)
		}
		i := slices.Index(decisions.Conditions(), t.Condition)
		if cells[i].line != 0 || t.Rep != rep || t.Seed != seed {
			return cells, fmt.Errorf("%s:%d duplicate or mismatched observation", name, count)
		}
		cells[i] = observation{s, count}
	}
	if err := sc.Err(); err != nil {
		return cells, err
	}
	if count != 6 {
		return cells, fmt.Errorf("%s has %d searches", name, count)
	}
	return cells, nil
}

func read(dir string) (dataset, error) {
	var d dataset
	for i := range d {
		for j := range d[i] {
			name := filepath.Join(dir, fmt.Sprintf("%d-%d.jsonl", j+1, i+4001))
			cells, err := readFile(name, i+4001, j+1)
			if err != nil {
				return d, err
			}
			d[i][j] = cells
		}
	}
	return d, nil
}

func contrast(totals [6]int) float64 {
	return float64((totals[1]-totals[0])-(totals[3]-totals[2])) / 3
}

func bootstrap(effects [20]float64) (float64, float64) {
	rng := rand.New(rand.NewSource(4004))
	means := make([]float64, 10000)
	for i := range means {
		for range effects {
			means[i] += effects[rng.Intn(20)]
		}
		means[i] /= 20
	}
	slices.Sort(means)
	return means[249], means[9749]
}

func decide(lo, hi, delayed, immediate, long float64) string {
	if delayed-immediate < 50 || delayed-long < 50 {
		return "inconclusive"
	}
	if lo > 64 {
		return "supported"
	}
	if hi <= 64 {
		return "against"
	}
	return "inconclusive"
}

func report(d dataset) string {
	var out, detail strings.Builder
	var effects [20]float64
	var sums [6]decisions.Stats
	var rate [6]float64
	mean := 0.0
	detail.WriteString(`
## Every observation

Each linked scan count points to one JSON line. Within each cell the order is repetition 1, 2, 3. Headings give pause / hold in ms. The last column is the paired effect in values per search.

| Seed | 1 / 0 | 1 / 2 | 4 / 0 | 4 / 2 | Blind 1 / 0 | Blind 1 / 2 | Effect |
|---:|---|---|---|---|---|---|---:|
`)
	for i, seed := range d {
		var totals [6]int
		fmt.Fprintf(&detail, "| %d |", 4001+i)
		for k := range totals {
			var links []string
			for rep, row := range seed {
				r := row[k]
				totals[k] += r.Scanned
				a := &sums[k]
				a.Scanned += r.Scanned
				a.Avoidable += r.Avoidable
				a.StaleSame += r.StaleSame
				a.Missed += r.Missed
				a.Opportunities += r.Opportunities
				a.InFlight += r.InFlight
				a.Held += r.Held
				a.Unread += r.Unread
				links = append(links, fmt.Sprintf("[%d](raw/%d-%d.jsonl#L%d)", r.Scanned, rep+1, 4001+i, r.line))
			}
			fmt.Fprintf(&detail, " %s |", strings.Join(links, " / "))
		}
		effects[i] = contrast(totals)
		mean += effects[i] / 20
		fmt.Fprintf(&detail, " %.1f |\n", effects[i])
	}
	for k, s := range sums {
		rate[k] = 100 * float64(s.Missed) / float64(s.Opportunities)
	}
	low, high := bootstrap(effects)
	fmt.Fprintf(&out, `# Evidence for experiment 004

[Protocol](README.md) · [Manifest](manifest.json) · 360 correct searches across 20 seeds

The extra cost of a 2 ms hold at a 1 ms pause compared with a 4 ms pause was **%.1f values per search** (paired 95%% bootstrap interval %.1f to %.1f). Decision for a cost above 64 values with the required timing contrast — **%s**.

## Poll timing and work

Each row covers 60 searches. Eligible sends have a subsequent worker poll. Misses entered the inbox after that poll. Scans are mean values examined per search. Blind bounds disable skipping.

| Bounds | Pause ms | Hold ms | Eligible sends | Misses | Miss rate | Scans |
|---|---:|---:|---:|---:|---:|---:|
`, mean, low, high, decide(low, high, rate[1], rate[0], rate[3]))
	names := map[bool]string{false: "Original", true: "Blind"}
	for i, c := range decisions.Conditions() {
		s := sums[i]
		fmt.Fprintf(&out, "| %s | %d | %d | %d | %d | %.2f%% | %.1f |\n", names[c.Blind], c.PauseMS, c.HoldMS, s.Opportunities, s.Missed, rate[i], float64(s.Scanned)/60)
	}
	out.WriteString(`
## Which stale decisions mattered?

Each condition covers 11,520 block choices. Counts below include only choices where the worker trailed the global version. A changed choice means the worker scanned a block the coordinator could rule out. The last three columns classify those cases by the first sufficient update at poll time. They sum to the changed count. These one-step effects can differ from whole-search savings.

| Bounds | Pause ms | Hold ms | Same choice | Changed | Before decode | Waiting for insertion | Available but unread |
|---|---:|---:|---:|---:|---:|---:|---:|
`)
	for i, c := range decisions.Conditions() {
		s := sums[i]
		fmt.Fprintf(&out, "| %s | %d | %d | %d | %d | %d | %d | %d |\n", names[c.Blind], c.PauseMS, c.HoldMS, s.StaleSame, s.Avoidable, s.InFlight, s.Held, s.Unread)
	}
	return out.String() + detail.String()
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
