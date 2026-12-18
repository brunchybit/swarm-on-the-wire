package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
)

func verdict(lo, hi float64) string {
	if lo > 5 {
		return "supported"
	}
	if hi <= 5 {
		return "against"
	}
	return "inconclusive"
}
func interval(d [32]int) (float64, float64) {
	rng := rand.New(rand.NewSource(70800))
	var totals [10000]int
	for i := range totals {
		for range d {
			totals[i] += d[rng.Intn(len(d))]
		}
	}
	slices.Sort(totals[:])
	return float64(totals[249]) * 100 / 1024, float64(totals[9749]) * 100 / 1024
}
func collect(dir string, first, n int) error {
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		return fmt.Errorf("need empty raw directory")
	}
	for seed := first; seed < first+n; seed++ {
		b, err := encodeRuns(seed)
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.jsonl", seed)), b, 0644); err != nil {
			return err
		}
	}
	return nil
}
func table(data []byte, b *bytes.Buffer) {
	for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		var r trial
		// decodeRuns already validated every line.
		if err := json.Unmarshal(line, &r); err != nil {
			panic(err)
		}
		for t, x := range r.Steps {
			q, ok := r.Input.Queries[t+1]
			if !ok {
				continue
			}
			h, c := reference(r.Input.Events[:x.Sent], q)
			status := func(id int) string {
				if id > x.Applied {
					return "pending"
				}
				if !resident(r.Input.Events[:x.Applied], id) {
					return "evicted"
				}
				return "resident"
			}
			fmt.Fprintf(b, "%d,%t,%d,%d,%d,%d,%d,%d,%d,%d,%d,%s,%s,%d,%d,%d,%t,%t\n", r.Seed, r.Burst, r.Rate, t+1, x.Sent, x.Applied, q.Offset, h[0], h[1], x.Answer[0], x.Answer[1], status(h[0]), status(h[1]), q.Rule, c, x.Current, h == x.Answer, c == x.Current)
		}
	}
}
func report(dir string, first, n int, csv bool) ([]byte, error) {
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != n {
		return nil, fmt.Errorf("expected %d files in %s", n, dir)
	}
	var totals [6]summary
	var diff [32]int
	var b, details bytes.Buffer
	var helped, harmed, shared, neither int
	if csv {
		fmt.Fprintln(&b, "seed,burst,rate,tick,sentThrough,appliedThrough,offset,job,route,outJob,outRoute,jobState,routeState,rule,latest,outLatest,historicalOK,currentOK")
	}
	for i := 0; i < n; i++ {
		seed := first + i
		path := fmt.Sprintf("%d.jsonl", seed)
		data, e := os.ReadFile(filepath.Join(dir, path))
		if e != nil {
			return nil, e
		}
		rows, e := decodeRuns(data, seed)
		if e != nil {
			return nil, fmt.Errorf("%s: %w", path, e)
		}
		if csv {
			table(data, &b)
			continue
		}
		diff[i] = rows[4].H - rows[3].H
		for k, a := range rows[3].Scores {
			c := rows[4].Scores[k]
			switch {
			case a && c:
				shared++
			case a:
				harmed++
			case c:
				helped++
			default:
				neither++
			}
		}
		fmt.Fprintf(&details, "|%d|", seed)
		for j, v := range rows {
			z := &totals[j]
			z.H += v.H
			z.C += v.C
			z.Pending += v.Pending
			z.Expired += v.Expired
			z.Both += v.Both
			z.Recent += v.Recent
			z.Old += v.Old
			z.PeakQueue = max(z.PeakQueue, v.PeakQueue)
			z.PeakSlots = max(z.PeakSlots, v.PeakSlots)
			z.Applied += v.Applied
			z.Idle += v.Idle
			z.Evicted += v.Evicted
			fmt.Fprintf(&details, "[%d / %d](raw/%s#L%d)|", v.H, v.C, path, j+1)
		}
		fmt.Fprintf(&details, "%+d|\n", diff[i])
	}
	if csv {
		return b.Bytes(), nil
	}
	count := n * 32
	if n == 4 {
		fmt.Fprintln(&b, "# Calibration only")
		for _, j := range []int{3, 4} {
			if totals[j].H == 0 || totals[j].H == count {
				return nil, fmt.Errorf("calibration floor or ceiling at index %d", j)
			}
		}
		fmt.Fprintln(&b, "\nBoth primary arms include successes and failures. These four seeds are excluded from measurement.")
	} else {
		lo, hi := interval(diff)
		fmt.Fprintf(&b, "# Context recovery at the cutoff\n\nBurst historical recovery, 4 minus 2 records per tick, changed by **%+.2f percentage points** (paired 95%% interval %.2f to %.2f). Decision for a gain above 5 points **%s**.\n", float64(helped-harmed)*100/float64(count), lo, hi, verdict(lo, hi))
	}
	fmt.Fprintf(&b, "\nAcross %d paired burst queries, %d improved, %d declined, %d succeeded in both and %d failed in both. The independent units are %d streams.\n\n", count, helped, harmed, shared, neither, n)
	fmt.Fprintf(&b, "Historical and current totals each have %d opportunities per row. Newest job and older job each have %d. Pending and evicted count missing historical records. Both counts queries missing both records.\n\n", count, count/2)
	fmt.Fprint(&b, "|Load|Rate|Historical|Current|Newest job|Older job|Pending|Evicted|Both|\n|---|---|---|---|---|---|---|---|---|\n")
	for j, z := range totals {
		fmt.Fprintf(&b, "|%s|%d|%d|%d|%d|%d|%d|%d|%d|\n", loadName(j), 2<<(j%3), z.H, z.C, z.Recent, z.Old, z.Pending, z.Expired, z.Both)
	}
	fmt.Fprint(&b, "\nPeak logical bytes include queued and retained records. Traffic excludes four preloaded records per stream. No drops. Every cycle drained.\n\n|Load|Rate|Peak queue|Peak bytes|Applied|Source bytes|Evictions|Unused slots|\n|---|---|---|---|---|---|---|---|\n")
	for j, z := range totals {
		fmt.Fprintf(&b, "|%s|%d|%d|%d|%d|%d|%d|%d|\n", loadName(j), 2<<(j%3), z.PeakQueue, 16*z.PeakSlots, z.Applied, z.Applied*16, z.Evicted, z.Idle)
	}
	fmt.Fprint(&b, "\n[Every query and proof](queries.csv) · [Manifest](manifest.json)\n\n## Every observation\n\nCells link to the source trace and show historical / current successes out of 32 each. Difference counts historical gains less losses under bursts.\n\n|Seed|Steady 2|Steady 4|Steady 8|Burst 2|Burst 4|Burst 8|Difference|\n|---|---|---|---|---|---|---|---|\n", details.String())
	return b.Bytes(), nil
}
func loadName(i int) string {
	if i < 3 {
		return "steady"
	}
	return "burst"
}

func options(args []string) (mode, dir string, first, n int) {
	if len(args) == 1 {
		args = []string{"report", args[0]}
	}
	if len(args) != 2 {
		return
	}
	mode, dir, first, n = args[0], args[1], 70101, 32
	if mode == "cal-report" || mode == "cal-csv" {
		mode, first, n = mode[4:], 70001, 4
	}
	return
}
func main() {
	mode, dir, first, n := options(os.Args[1:])
	var err error
	switch mode {
	case "retention":
		var b []byte
		b, err = retention(dir)
		if err == nil {
			_, err = os.Stdout.Write(b)
		}
	case "collect":
		err = collect(dir, first, n)
	case "report", "csv":
		var b []byte
		b, err = report(dir, first, n, mode == "csv")
		if err == nil {
			_, err = os.Stdout.Write(b)
		}
	default:
		err = fmt.Errorf("use [report|csv|collect|retention|cal-report|cal-csv] DIR")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
