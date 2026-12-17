// Rebuild experiment 005 from four validated rows per seed.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"slices"

	"swarm-on-the-wire/internal/selective"
)

func decision(lo, hi float64) string {
	if lo > 10 {
		return "supported"
	}
	if hi <= 10 {
		return "against"
	}
	return "inconclusive"
}
func interval(x [100]float64) (float64, float64) {
	rng := rand.New(rand.NewSource(5005))
	draws := make([]float64, 10000)
	for i := range draws {
		for range x {
			draws[i] += x[rng.Intn(len(x))]
		}
		draws[i] /= 100
	}
	slices.Sort(draws)
	return draws[249], draws[9749]
}

func readRows(dir string, seed int64) ([4]selective.Row, error) {
	var rows [4]selective.Row
	path := filepath.Join(dir, fmt.Sprintf("%d.jsonl", seed))
	data, err := os.ReadFile(path)
	if err != nil {
		return rows, err
	}
	lines := bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n"))
	if len(lines) != 4 {
		return rows, fmt.Errorf("%s expected four rows", path)
	}
	for i, line := range lines {
		d := json.NewDecoder(bytes.NewReader(line))
		d.DisallowUnknownFields()
		if err := d.Decode(&rows[i]); err != nil {
			return rows, err
		}
		if d.Decode(new(any)) != io.EOF || rows[i].Seed != seed {
			return rows, fmt.Errorf("%s invalid row %d", path, i+1)
		}
	}
	return rows, selective.Validate(rows)
}

type totals struct{ reports, updates, fields, checks, up, down, scans int }
type comparison struct {
	size               int
	effects            [100]float64
	wins, ties, losses int
	sum                float64
}

func (c *comparison) add(i int, a, b selective.Row) {
	base := a.Up + c.size*a.Updates
	difference := base - (b.Up + c.size*b.Updates)
	c.effects[i] = 100 * float64(difference) / float64(base)
	c.sum += c.effects[i]
	switch {
	case difference > 0:
		c.wins++
	case difference == 0:
		c.ties++
	default:
		c.losses++
	}
}

func report(dir string) ([]byte, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	if len(files) != 100 {
		return nil, fmt.Errorf("expected 100 seed files, found %d", len(files))
	}
	var totalsByMode [4]totals
	costs := []comparison{{size: 96}, {size: 4}, {size: 16}, {size: 32}}
	var details, out bytes.Buffer
	fmt.Fprintln(&details, "## Every observation\n\nEach cell links to one search. Counts show values scanned / reports / updates / feedback fields / extra bound checks / combined bytes at 96 bytes per update.\n\n| Seed | Local | Broadcast | Informed | Targeted | Saved |\n|---:|---|---|---|---|---:|")
	for i := range 100 {
		seed := int64(5001 + i)
		rows, err := readRows(dir, seed)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&details, "| %d |", seed)
		for k, r := range rows {
			t := &totalsByMode[k]
			t.reports += r.Reports
			t.updates += r.Updates
			t.fields += r.Fields
			t.checks += r.Checks
			t.up += r.Up
			t.down += r.Down
			t.scans += r.Scanned
			fmt.Fprintf(&details, " [%d / %d / %d / %d / %d / %d](raw/%d.jsonl#L%d) |", r.Scanned, r.Reports, r.Updates, r.Fields, r.Checks, r.Up+r.Down, seed, k+1)
		}
		for j := range costs {
			costs[j].add(i, rows[2], rows[3])
		}
		fmt.Fprintf(&details, " %.2f%% |\n", costs[0].effects[i])
	}
	primary := costs[0]
	lo, hi := interval(primary.effects)
	fmt.Fprintln(&out, "# Evidence for experiment 005\n\n[Protocol](README.md) · [Manifest](manifest.json) · [All rows](#every-observation)\n\n400 correct searches. Broadcast, informed and targeted scanned identical ordered blocks per worker on every seed.")
	fmt.Fprintf(&out, "\nTargeted saved **%.2f%%** of modeled application bytes relative to informed at 96 bytes per update (paired 95%% bootstrap interval %.2f%% to %.2f%%). Prediction above 10%% — **%s**.\n", primary.sum/100, lo, hi, decision(lo, hi))
	fmt.Fprintln(&out, "\n## Totals over 100 searches per policy\n\nUp includes reports and feedback. Down counts recipient updates. Checks count extra local bound comparisons.\n\n| Policy | Values scanned | Reports | Updates | Fields | Checks | Up B | Down B | Combined B |\n|---|---:|---:|---:|---:|---:|---:|---:|---:|")
	for i, t := range totalsByMode {
		fmt.Fprintf(&out, "| %s | %d | %d | %d | %d | %d | %d | %d | %d |\n", selective.Modes[i], t.scans, t.reports, t.updates, t.fields, t.checks, t.up, t.down, t.up+t.down)
	}
	fmt.Fprintln(&out, "\n## Payload sensitivity\n\nSavings average the percentages for individual seeds. Positive values favor targeting. Compact formats are descriptive.\n\n| Update B | Mean saved | Fewer bytes | Tied | More bytes |\n|---:|---:|---:|---:|---:|")
	for _, c := range costs {
		fmt.Fprintf(&out, "| %d | %.2f%% | %d | %d | %d |\n", c.size, c.sum/100, c.wins, c.ties, c.losses)
	}
	a, b := totalsByMode[2], totalsByMode[3]
	avoided := a.updates - b.updates
	if a.reports != b.reports {
		return nil, fmt.Errorf("mismatched report totals")
	}
	if avoided > 0 {
		fmt.Fprintf(&out, "\nPooled break-even size is %d feedback bytes / %d updates avoided = **%.2f bytes per update**. This uses totals across seeds.\n", 4*b.fields, avoided, float64(4*b.fields)/float64(avoided))
	} else {
		fmt.Fprintln(&out, "\nNo finite break-even size because targeting avoided no updates.")
	}
	fmt.Fprintf(&out, "\nSeparate feedback would add %d messages to targeted, for %d total versus %d informed. Framing, timing and CPU cost are outside this model.\n\n", b.fields, b.reports+b.updates+b.fields, a.reports+a.updates)
	out.Write(details.Bytes())
	return out.Bytes(), nil
}

func main() {
	if len(os.Args) != 2 {
		log.Fatal("expected a raw directory")
	}
	data, err := report(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	if _, err = os.Stdout.Write(data); err != nil {
		log.Fatal(err)
	}
}
