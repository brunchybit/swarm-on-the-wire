// Paired transport analysis. All times in raw rows are nanoseconds.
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

var modes = []string{"h2", "tcp", "udp"}
var periods = []int{1, 2, 3, 5, 10, 20}

type row struct {
	Mode                                                                                         string
	Rep, Seed, Every, Workers, DelayNS, Expected, Answer, Scanned, Wasted, Decisions, AgeSamples int
	Generated, Replaced, Pending, Sent, Dropped, Received, Applied, SocketBytes                  int
	ElapsedNS, CPUNS, AgeSumNS                                                                   int64
	LatencyNS                                                                                    []int64
	line                                                                                         int
}

func valid(r row) bool {
	n := len(r.LatencyNS)
	return r.Rep >= 1 && r.Rep <= 3 && r.Seed >= 3001 && r.Seed <= 3020 && slices.Contains(periods, r.Every) && slices.Contains(modes, r.Mode) &&
		r.Workers == 4 && r.DelayNS == 1000000 && r.Answer > 0 && r.Answer == r.Expected &&
		r.Scanned >= 256 && r.Scanned <= 4*48*64 && r.Scanned%64 == 0 && r.Wasted >= 0 && r.Wasted <= r.Scanned && r.Decisions == 192 &&
		r.ElapsedNS > 0 && r.CPUNS >= 0 && r.AgeSamples >= 0 && r.AgeSamples <= r.Decisions && r.AgeSumNS >= 0 &&
		r.Generated == r.Replaced+r.Pending+r.Sent && min(r.Applied, r.Pending, r.Replaced) >= 0 &&
		r.Dropped == 0 && r.Sent >= n && n > 0 && slices.Min(r.LatencyNS) >= 0 && n >= r.Received && r.Received >= r.Applied &&
		(r.Every != 1 || r.Replaced+r.Pending == 0) &&
		((r.Mode == "h2" && r.SocketBytes >= 96*n) || (r.Mode != "h2" && r.SocketBytes == 96*r.Sent))
}

type key struct {
	mode         string
	seed, k, rep int
}
type data map[key]row

func read(dir string) (data, error) {
	d := data{}
	answers := map[int]int{}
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
			r := row{line: line}
			if err := json.Unmarshal(s.Bytes(), &r); err != nil {
				return nil, fmt.Errorf("%s:%d: %w", name, line, err)
			}
			k := key{r.Mode, r.Seed, r.Every, rep}
			if _, ok := d[k]; ok {
				return nil, fmt.Errorf("%s:%d duplicate %+v", name, line, k)
			}
			if !valid(r) || r.Rep != rep || answers[r.Seed] != 0 && answers[r.Seed] != r.Answer {
				return nil, fmt.Errorf("%s:%d invalid observation %+v", name, line, k)
			}
			d[k] = r
			answers[r.Seed] = r.Answer
		}
		if err := s.Err(); err != nil {
			return nil, err
		}
		if line != 360 {
			return nil, fmt.Errorf("%s expected 360 rows, got %d", name, line)
		}
	}
	return d, nil
}

func rank(values []int64, p int) int64 {
	a := slices.Clone(values)
	slices.Sort(a)
	return a[(len(a)*p+99)/100-1]
}
func bootstrap(values [20]float64) (float64, float64) {
	rng := rand.New(rand.NewSource(3003))
	samples := make([]float64, 10000)
	for i := range samples {
		for range values {
			samples[i] += values[rng.Intn(len(values))]
		}
		samples[i] /= 20
	}
	slices.Sort(samples)
	return samples[249], samples[9749]
}
func decision(low, high float64, missing bool) string {
	if !missing {
		if low > 10000 {
			return "supported"
		}
		if high <= 10000 {
			return "against"
		}
	}
	return "inconclusive"
}
func mean(values [20]float64) float64 {
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / 20
}

func primary(d data) string {
	var times, scans [20]float64
	missing := false
	for i := range times {
		for rep := 1; rep <= 3; rep++ {
			a, b := d[key{"h2", 3001 + i, 3, rep}], d[key{"udp", 3001 + i, 3, rep}]
			missing = missing || a.Sent != len(a.LatencyNS) || b.Sent != len(b.LatencyNS)
			times[i] += float64(rank(a.LatencyNS, 50)-rank(b.LatencyNS, 50)) / 3
			scans[i] += float64(a.Scanned-b.Scanned) / 3
		}
	}
	low, high := bootstrap(times)
	l, h := bootstrap(scans)
	return fmt.Sprintf(`# Evidence for experiment 003

[Protocol](README.md) · [Manifest](manifest.json) · 1,080 correct searches across 20 seeds

## Primary result

At interval 3 the paired HTTP/2 minus UDP difference in per-search median delivery was **%.2f µs** (95%% bootstrap interval %.2f to %.2f). Decision for a reduction above 10 µs — **%s**. Incomplete primary delivery — %t.

The paired scan difference was **%.2f values per search** (95%% interval %.2f to %.2f). Positive differences favor UDP. The secondary reference band is ±64 values.

## Delivery and work

Each row covers 60 searches. Percentiles pool decoded messages and weight chatty searches more heavily than the primary estimate. Age averages decisions with a previously received update. Scans, wasted values, wall time and process CPU are means per search.

| Rounds | Path | p50 µs | p95 µs | p99 µs | Age ms | Scans | Wasted | Wall ms | CPU ms |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|
`, mean(times)/1000, low/1000, high/1000, decision(low, high, missing), missing, mean(scans), l, h)
}

func report(d data) string {
	var out, counts, detail strings.Builder
	out.WriteString(primary(d))
	counts.WriteString(`
## Message accounting

Recipient totals over 60 searches. Read counts worker polls that consumed an update. Bytes cover sender writes after setup through the delivery window. HTTP/2 includes TLS writes. TCP and UDP socket counts exclude lower-layer headers. A dash means no age samples.

| Rounds | Path | Generated | Sent | Decoded | Missing | Read | Applied | Payload B | Socket B |
|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|
`)
	detail.WriteString("\n## Every observation\n\nEach link shows the search median in µs and values scanned. Repetitions appear in order. Raw rows include every decoded latency in ns.\n")
	for _, k := range periods {
		for _, m := range modes {
			var lat []int64
			var age, wall, cpu int64
			var n, scanned, wasted, generated, sent, read, applied, bytes int
			for seed := 3001; seed <= 3020; seed++ {
				for rep := 1; rep <= 3; rep++ {
					r := d[key{m, seed, k, rep}]
					lat = append(lat, r.LatencyNS...)
					age += r.AgeSumNS
					n += r.AgeSamples
					wall += r.ElapsedNS
					cpu += r.CPUNS
					scanned += r.Scanned
					wasted += r.Wasted
					generated += r.Generated
					sent += r.Sent
					read += r.Received
					applied += r.Applied
					bytes += r.SocketBytes
				}
			}
			ageText := "–"
			if n > 0 {
				ageText = fmt.Sprintf("%.3f", float64(age)/float64(n)/1e6)
			}
			fmt.Fprintf(&out, "| %d | %s | %.2f | %.2f | %.2f | %s | %.1f | %.1f | %.3f | %.3f |\n", k, m, float64(rank(lat, 50))/1000, float64(rank(lat, 95))/1000, float64(rank(lat, 99))/1000, ageText, float64(scanned)/60, float64(wasted)/60, float64(wall)/6e7, float64(cpu)/6e7)
			fmt.Fprintf(&counts, "| %d | %s | %d | %d | %d | %d | %d | %d | %d | %d |\n", k, m, generated, sent, len(lat), sent-len(lat), read, applied, 96*sent, bytes)
		}
		fmt.Fprintf(&detail, "\n### Interval %d\n\n| Seed | HTTP/2 | TCP | UDP |\n|---:|---|---|---|\n", k)
		for seed := 3001; seed <= 3020; seed++ {
			fmt.Fprintf(&detail, "| %d |", seed)
			for _, m := range modes {
				var links []string
				for rep := 1; rep <= 3; rep++ {
					r := d[key{m, seed, k, rep}]
					links = append(links, fmt.Sprintf("[%.2f · %d](raw/%d.jsonl#L%d)", float64(rank(r.LatencyNS, 50))/1000, r.Scanned, rep, r.line))
				}
				fmt.Fprintf(&detail, " %s |", strings.Join(links, " / "))
			}
			detail.WriteByte('\n')
		}
	}
	return out.String() + counts.String() + detail.String()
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
