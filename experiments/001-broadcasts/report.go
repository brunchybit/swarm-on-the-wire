// Regenerate the paired comparisons for experiment 001.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	first       = 42
	seeds       = 20
	repetitions = 3
)

var modes = []string{"none", "fifo", "latest", "udp"}

type row struct {
	rep, line                                                      int
	Mode                                                           string
	Zero                                                           bool
	Seed, Workers, DelayNS, Answer, Expected, Scanned, Wasted      int
	Generated, Replaced, Sent, Pending, Dropped, Received, Applied int
	UDPLoss                                                        float64
}

func read(dir string) ([]row, error) {
	var rows []row
	for rep := 1; rep <= repetitions; rep++ {
		path := filepath.Join(dir, fmt.Sprintf("%d.jsonl", rep))
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for line := 1; scanner.Scan(); line++ {
			r := row{rep: rep, line: line, Answer: -1, Expected: -1}
			if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
				return nil, fmt.Errorf("%s:%d: %w", path, line, err)
			}
			rows = append(rows, r)
		}
		if err := scanner.Err(); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

type input struct {
	seed int
	zero bool
}
type key struct {
	input
	mode string
	rep  int
}

func validate(rows []row) (map[key]row, error) {
	data := make(map[key]row)
	answers := make(map[input]int)
	for _, r := range rows {
		k := key{input{r.Seed, r.Zero}, r.Mode, r.rep}
		loc := fmt.Sprintf("%d.jsonl:%d", r.rep, r.line)
		if _, ok := data[k]; ok {
			return nil, fmt.Errorf("%s duplicate %+v", loc, k)
		}
		if r.Seed < first || r.Seed >= first+seeds || !slices.Contains(modes, r.Mode) || r.rep < 1 || r.rep > repetitions || r.Workers != 4 || r.DelayNS != 1000000 || r.UDPLoss != 0.25 {
			return nil, fmt.Errorf("%s unexpected condition %+v", loc, k)
		}
		expected, seen := answers[k.input]
		if r.Answer != r.Expected || r.Expected < 0 || (r.Expected == 0) != r.Zero || (seen && expected != r.Expected) {
			return nil, fmt.Errorf("%s answer %d, expected %d, input %+v", loc, r.Answer, r.Expected, k)
		}
		if r.Scanned <= 0 || r.Scanned > 4*48*64 || r.Scanned%64 != 0 || r.Wasted < 0 || r.Wasted > r.Scanned ||
			min(r.Applied, r.Dropped, r.Pending, r.Replaced) < 0 || r.Generated != r.Sent+r.Pending+r.Replaced ||
			r.Applied > r.Received || r.Received > r.Sent-r.Dropped || (r.Mode == "none" && r.Generated != 0) {
			return nil, fmt.Errorf("%s inconsistent counters", loc)
		}
		answers[k.input] = r.Expected
		data[k] = r
	}
	if len(data) != seeds*2*len(modes)*repetitions {
		return nil, fmt.Errorf("incomplete experiment with %d rows", len(data))
	}
	return data, nil
}

type stats struct {
	total, fewer, equal, more int
	saved                     float64
}

// Pair sums over repetitions for each seed before counting wins and ties.
func compare(control, policy []int) stats {
	var s stats
	base := 0
	for i, n := range policy {
		base += control[i]
		s.total += n
		switch {
		case n < control[i]:
			s.fewer++
		case n == control[i]:
			s.equal++
		default:
			s.more++
		}
	}
	s.saved = 100 * float64(base-s.total) / float64(base)
	return s
}

func render(rows []row) (string, error) {
	data, err := validate(rows)
	if err != nil {
		return "", err
	}
	var out, detail strings.Builder
	fmt.Fprintf(&out, `# Evidence for experiment 001

[Protocol and verification](README.md) · [Raw run 1](raw/1.jsonl) · [Run 2](raw/2.jsonl) · [Run 3](raw/3.jsonl)

All %d recorded answers match the runner’s exhaustive scan. Each condition uses 20 seeds repeated three times. The repetitions share inputs and do not count as independent seeds.

## Values scanned

Savings use the total for the reference policy in the same input group. The final three columns compare sums across repetitions for each seed. Fewer scans indicate less search work.

| Zero present | Policy | Reference | Total | Mean | Saved | Fewer | Equal | More |
|---|---|---|---:|---:|---:|---:|---:|---:|
`, len(rows))
	detail.WriteString(`
## Every observation

Each cell lists Scanned for runs 1, 2 and 3. Each number links to its JSON line on GitHub. Negative savings above mean more values scanned than the reference.
`)
	for _, zero := range []bool{false, true} {
		label, title := "No", "Without zero"
		if zero {
			label, title = "Yes", "With zero"
		}
		fmt.Fprintf(&detail, "\n### %s\n\n| Seed | none | fifo | latest | udp |\n|---:|---:|---:|---:|---:|\n", title)
		counts := make(map[string][]int)
		for seed := first; seed < first+seeds; seed++ {
			fmt.Fprintf(&detail, "| %d |", seed)
			for _, m := range modes {
				total := 0
				var links []string
				for rep := 1; rep <= repetitions; rep++ {
					r := data[key{input{seed, zero}, m, rep}]
					total += r.Scanned
					links = append(links, fmt.Sprintf("[%d](raw/%d.jsonl#L%d)", r.Scanned, rep, r.line))
				}
				counts[m] = append(counts[m], total)
				fmt.Fprintf(&detail, " %s |", strings.Join(links, " / "))
			}
			detail.WriteByte('\n')
		}
		for _, pair := range [][2]string{{"none", "none"}, {"fifo", "none"}, {"latest", "none"}, {"udp", "none"}, {"latest", "fifo"}, {"udp", "latest"}} {
			m, ref := pair[0], pair[1]
			s := compare(counts[ref], counts[m])
			fmt.Fprintf(&out, "| %s | %s | %s | %d | %.1f | %.1f%% | %d | %d | %d |\n", label, m, ref, s.total, float64(s.total)/(seeds*repetitions), s.saved, s.fewer, s.equal, s.more)
		}
	}
	return out.String() + detail.String(), nil
}

func main() {
	dir := "raw"
	if len(os.Args) == 2 {
		dir = os.Args[1]
	} else if len(os.Args) > 2 {
		log.Fatal("usage: go run . [raw-directory]")
	}
	rows, err := read(dir)
	if err != nil {
		log.Fatal(err)
	}
	text, err := render(rows)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(text)
}
