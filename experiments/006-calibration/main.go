package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const endpoint = "http://127.0.0.1:18606"

var tasks = []string{"12 23 34 14", "134 2 14 13", "23 13 24 34", "24 14 13 23", "123 134 234 124", "34 23 12 2"}

func solutions(task string) (out [][4]int) {
	allowed := strings.Fields(task)
	var a [4]int
	var visit func(int, int)
	visit = func(i, mask int) {
		if i == 4 {
			out = append(out, a)
			return
		}
		for slot := 1; slot <= 4; slot++ {
			if mask&(1<<slot) == 0 && strings.Contains(allowed[i], fmt.Sprint(slot)) {
				a[i] = slot
				visit(i+1, mask|(1<<slot))
			}
		}
	}
	visit(0, 0)
	return
}
func valid(task, answer string) bool {
	var a []int
	return json.Unmarshal([]byte(answer), &a) == nil && len(a) == 4 && slices.Contains(solutions(task), [4]int(a))
}

type event struct {
	NS   int64
	Text string
}
type poll struct {
	NS   int64
	Busy bool
}
type row struct {
	Index, Task  int
	Kind, Prompt string
	Events       []event
	Closed       bool
	EndNS        int64
	Final        json.RawMessage
	Polls        []poll
	Error        string
}

func design(i int) row {
	task, kind := 0, "warmup"
	if i > 0 && i <= 18 {
		task = ((i - 1) + (i-1)/6) % 6
		kind = "complete"
	}
	if i > 18 {
		task = i - 19
		kind = "probe"
	}
	rules := strings.Fields(tasks[task])
	p := "<|im_start|>user\nAssign meetings A, B, C, D to distinct time slots 1, 2, 3, 4. Each must use one of its allowed slots.\n"
	for j, s := range rules {
		p += fmt.Sprintf("%c: %s\n", 'A'+j, strings.Join(strings.Split(s, ""), ", "))
	}
	p += "Return only a JSON array of four integers in A, B, C, D order. No explanation.<|im_end|>\n<|im_start|>assistant\n"
	return row{Index: i, Task: task, Kind: kind, Prompt: p}
}

type chunk struct {
	Content string
	Stop    bool
	Timings struct {
		Predicted int `json:"predicted_n"`
		Prompt    int `json:"prompt_n"`
	}
}

func readStream(in io.Reader, start time.Time, r *row, probe bool, show func(event)) error {
	s := bufio.NewScanner(in)
	for s.Scan() {
		at := time.Since(start).Nanoseconds()
		line, ok := strings.CutPrefix(s.Text(), "data:")
		if !ok {
			continue
		}
		var c chunk
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			return err
		}
		if c.Content != "" {
			r.Events = append(r.Events, event{at, c.Content})
			if show != nil {
				show(r.Events[len(r.Events)-1])
			}
		}
		if c.Stop {
			r.Final = json.RawMessage(line)
			return nil
		}
		if probe && len(r.Events) == 4 {
			r.Closed = true
			return nil
		}
	}
	if s.Err() != nil {
		return s.Err()
	}
	return io.ErrUnexpectedEOF
}

func idle(ctx context.Context, start time.Time, r *row) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for {
		req, err := http.NewRequestWithContext(ctx, "GET", endpoint+"/slots", nil)
		if err != nil {
			return err
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		var slots []struct {
			Busy *bool `json:"is_processing"`
		}
		err = json.NewDecoder(res.Body).Decode(&slots)
		res.Body.Close()
		if err != nil || res.StatusCode != 200 || len(slots) != 1 || slots[0].Busy == nil {
			return fmt.Errorf("invalid slots response %d: %v", res.StatusCode, err)
		}
		busy := *slots[0].Busy
		r.Polls = append(r.Polls, poll{time.Since(start).Nanoseconds(), busy})
		if !busy {
			return nil
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func execute(r *row, show func(event)) error {
	data, err := json.Marshal(map[string]any{"prompt": r.Prompt, "stream": true, "cache_prompt": false, "temperature": 0, "seed": 6006, "n_predict": 128, "stop": []string{"<|im_end|>"}})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint+"/completion", bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	start := time.Now()
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return fmt.Errorf("completion HTTP %d", res.StatusCode)
	}
	err = readStream(res.Body, start, r, r.Kind == "probe", show)
	r.EndNS = time.Since(start).Nanoseconds()
	res.Body.Close()
	if err != nil {
		return err
	}
	if r.Closed {
		return idle(ctx, start, r)
	}
	return nil
}

func collect(dir string) error {
	f, err := os.OpenFile(filepath.Join(dir, "requests.jsonl"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	for i := range 25 {
		r := design(i)
		err := execute(&r, nil)
		if err != nil {
			r.Error = err.Error()
		}
		if e := json.NewEncoder(f).Encode(r); e != nil {
			return e
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func ms(n int64) string { return fmt.Sprintf("%.2f", float64(n)/1e6) }
func stats(a []int64) string {
	if len(a) == 0 {
		return "unavailable"
	}
	slices.Sort(a)
	return ms(a[(len(a)-1)/2]) + " / " + ms(a[(9*len(a)-1)/10])
}
func report(dir string) ([]byte, error) {
	f, err := os.Open(filepath.Join(dir, "requests.jsonl"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var first, end, gaps, delays []int64
	var score [6]int
	var records, out bytes.Buffer
	correct := 0
	s := bufio.NewScanner(f)
	for i := range 25 {
		var r row
		want := design(i)
		if !s.Scan() || json.Unmarshal(s.Bytes(), &r) != nil || r.Index != i || r.Kind != want.Kind || r.Task != want.Task || r.Prompt != want.Prompt || r.Error != "" || r.EndNS <= 0 {
			return nil, fmt.Errorf("invalid or missing request %d", i)
		}
		var text strings.Builder
		var prev int64
		for _, e := range r.Events {
			if e.NS < prev || e.NS > r.EndNS || e.Text == "" {
				return nil, fmt.Errorf("bad event %d", i)
			}
			prev = e.NS
			text.WriteString(e.Text)
		}
		initial, tokens, delay, result := "—", "unknown", "—", "invalid"
		if len(r.Events) > 0 {
			initial = ms(r.Events[0].NS)
		}
		if r.Closed {
			if r.Kind != "probe" || len(r.Events) != 4 || len(r.Polls) == 0 || string(r.Final) != "null" {
				return nil, fmt.Errorf("invalid close %d", i)
			}
			prev = r.EndNS
			for j, p := range r.Polls {
				if p.NS < prev || p.Busy != (j < len(r.Polls)-1) {
					return nil, fmt.Errorf("invalid poll %d", i)
				}
				prev = p.NS
			}
			delays = append(delays, prev-r.EndNS)
			delay = ms(prev - r.EndNS)
			result = "close requested"
		} else {
			var c chunk
			if json.Unmarshal(r.Final, &c) != nil || !c.Stop || len(r.Polls) != 0 {
				return nil, fmt.Errorf("missing termination %d", i)
			}
			if c.Timings.Predicted > 0 {
				tokens = fmt.Sprintf("%d / %d", c.Timings.Prompt, c.Timings.Predicted)
			}
			if valid(tasks[r.Task], text.String()) {
				result = "valid"
			}
			if r.Kind == "complete" {
				if result == "valid" {
					correct++
					score[r.Task]++
				}
				if len(r.Events) > 0 {
					first = append(first, r.Events[0].NS)
					gaps = append(gaps, r.EndNS-r.Events[0].NS)
				}
				end = append(end, r.EndNS)
			}
		}
		fmt.Fprintf(&records, "| [%d](raw/requests.jsonl#L%d) | %s | %d | %s | %s | %s | %s | %s |\n", i, i+1, r.Kind, r.Task+1, initial, ms(r.EndNS), tokens, delay, result)
	}
	if s.Scan() || s.Err() != nil {
		return nil, fmt.Errorf("extra row or read failure")
	}
	fmt.Fprintln(&out, "# 006 calibration evidence\n\n[Protocol](README.md) · [Environment](manifest.json) · [Raw requests](raw/requests.jsonl)")
	fmt.Fprintf(&out, "\nValid schedules **%d/18**. Six tasks repeated three times. First text observed in %d/18. Times are median / p90 in milliseconds.\n\n", correct, len(first))
	fmt.Fprintf(&out, "| Client measurement | Median / p90 ms |\n|---|---:|\n| First visible text | %s |\n| Stream completion | %s |\n| First text to completion | %s |\n| Close request to first idle observation (%d/6 probes) | %s |\n", stats(first), stats(end), stats(gaps), len(delays), stats(delays))
	fmt.Fprintln(&out, "\n| Task | Allowed slots A B C D | Solutions | Valid / 3 |\n|---|---|---:|---:|")
	for i, n := range score {
		fmt.Fprintf(&out, "| %d | %s | %d | %d |\n", i+1, tasks[i], len(solutions(tasks[i])), n)
	}
	fmt.Fprintln(&out, "\nIdle includes polling and stream teardown. It cannot prove how much work the backend discarded. Warm-up and probes are excluded from validity totals.\n\n## Every observation\n\nEnd is stream completion or the request to close. Token counts are server-reported prompt / generated.\n\n| Request | Kind | Task | First ms | End ms | Tokens | Idle delay ms | Result |\n|---|---|---:|---:|---:|---|---:|---|")
	out.Write(records.Bytes())
	return out.Bytes(), nil
}
func main() {
	if len(os.Args) > 1 && (os.Args[1] == "observe" || os.Args[1] == "replay") {
		if err := view(os.Args[1]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "collect" {
		if err := collect(os.Args[2]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) != 2 {
		log.Fatal("expected [collect] raw-directory")
	}
	b, err := report(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	if _, err = os.Stdout.Write(b); err != nil {
		log.Fatal(err)
	}
}
