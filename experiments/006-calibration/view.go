package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type viewer struct {
	out                     io.Writer
	request                 int
	speed                   float64
	correct, scored, closed int
	started                 bool
}

func options(request, speed string) (viewer, error) {
	v := viewer{out: os.Stdout, request: -1, speed: 1}
	if request != "" {
		n, err := strconv.Atoi(request)
		if err != nil || n < 0 || n > 24 {
			return v, fmt.Errorf("REQUEST must be a recorded index from 0 to 24")
		}
		v.request = n
	}
	if speed != "" {
		x, err := strconv.ParseFloat(speed, 64)
		if err != nil || math.IsNaN(x) || math.IsInf(x, 0) || x < 0 {
			return v, fmt.Errorf("SPEED must be finite and nonnegative")
		}
		v.speed = x
	}
	return v, nil
}

func (v *viewer) begin(r row) {
	v.started = false
	fmt.Fprintf(v.out, "\n── Request %02d  ·  %s  ·  task %d ──\n", r.Index, r.Kind, r.Task+1)
	prompt := strings.TrimPrefix(r.Prompt, "<|im_start|>user\n")
	prompt, _, _ = strings.Cut(prompt, "<|im_end|>")
	fmt.Fprintln(v.out, prompt)
}
func (v *viewer) chunk(e event) {
	if !v.started {
		fmt.Fprintf(v.out, "  +%s ms  First text   ", ms(e.NS))
		v.started = true
	}
	// Escape terminal controls, including those from user-supplied archives.
	q := strconv.Quote(e.Text)
	fmt.Fprint(v.out, q[1:len(q)-1])
}

func verdict(task, answer string) string {
	if valid(task, answer) {
		return "VALID"
	}
	var slots []int
	if json.Unmarshal([]byte(answer), &slots) != nil || len(slots) != 4 {
		return "INVALID · expected four JSON integers"
	}
	allowed := strings.Fields(task)
	seen := map[int]int{}
	for i, n := range slots {
		if n < 1 || n > 4 || !strings.Contains(allowed[i], strconv.Itoa(n)) {
			return fmt.Sprintf("INVALID · slot %d unavailable for %c", n, 'A'+i)
		}
		if other, ok := seen[n]; ok {
			return fmt.Sprintf("INVALID · slot %d assigned to %c and %c", n, 'A'+other, 'A'+i)
		}
		seen[n] = i
	}
	return "INVALID"
}

func (v *viewer) finish(r row, at func(int64)) {
	at(r.EndNS)
	if v.started {
		fmt.Fprintln(v.out)
	}
	if r.Closed {
		v.closed++
		fmt.Fprintf(v.out, "  +%s ms  Close requested · partial output, unscored\n", ms(r.EndNS))
		last := r.Polls[len(r.Polls)-1].NS
		at(last)
		fmt.Fprintf(v.out, "  +%s ms  Slot idle observed · %s ms after close request\n", ms(last), ms(last-r.EndNS))
		return
	}
	var b strings.Builder
	for _, e := range r.Events {
		b.WriteString(e.Text)
	}
	result := verdict(tasks[r.Task], b.String())
	if r.Kind == "complete" {
		v.scored++
		if result == "VALID" {
			v.correct++
		}
	} else {
		result += " · unscored"
	}
	fmt.Fprintf(v.out, "  +%s ms  %s\n", ms(r.EndNS), result)
}

func (v *viewer) summary() {
	if v.request < 0 {
		fmt.Fprintf(v.out, "\n%d/%d valid schedules  ·  %d close requests  ·  warm-up and probes unscored\n", v.correct, v.scored, v.closed)
	}
}

// Replay relative to the start of each request. Gaps between requests were not recorded.
func (v *viewer) replay(dir string, at func(int64)) error {
	if _, err := report(dir); err != nil {
		return err
	}
	f, err := os.Open(filepath.Join(dir, "requests.jsonl"))
	if err != nil {
		return err
	}
	defer f.Close()
	d := json.NewDecoder(f)
	for i := range 25 {
		var r row
		if err := d.Decode(&r); err != nil {
			return err
		}
		if v.request >= 0 && v.request != i {
			continue
		}
		v.begin(r)
		start := time.Now()
		wait := at
		if wait == nil {
			wait = func(ns int64) {
				if v.speed > 0 {
					time.Sleep(time.Duration(float64(ns)/v.speed) - time.Since(start))
				}
			}
		}
		for _, e := range r.Events {
			wait(e.NS)
			v.chunk(e)
		}
		v.finish(r, wait)
	}
	v.summary()
	return nil
}

func view(mode string) error {
	v, err := options(os.Getenv("REQUEST"), os.Getenv("SPEED"))
	if err != nil {
		return err
	}
	if mode == "replay" {
		dir := os.Getenv("RAW")
		fmt.Fprintf(v.out, "REPLAY  ·  %s  ·  %gx (0 = instant)  ·  original timestamps\n", dir, v.speed)
		return v.replay(dir, nil)
	}
	fmt.Fprintln(v.out, "LIVE  ·  Qwen3-4B-Instruct-2507  ·  demonstration only, timings include display overhead")
	for i := range 25 {
		if v.request >= 0 && v.request != i {
			continue
		}
		r := design(i)
		v.begin(r)
		if err := execute(&r, v.chunk); err != nil {
			return fmt.Errorf("request %d: %w", i, err)
		}
		v.finish(r, func(int64) {})
	}
	v.summary()
	return nil
}
