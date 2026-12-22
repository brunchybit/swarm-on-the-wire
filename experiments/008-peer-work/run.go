package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type trial struct {
	Mode       string
	A, Private call
	Wire       delivery
	Poll       int64
	Inbox      string
	Final      []call
}
type probe struct {
	Mode string
	Wire delivery
}
type fixture struct {
	Kind, Input string
	Final       []call
}
type bundle struct {
	Plan     schedule
	Task     task
	Live     []trial
	Replay   []probe
	Fixtures []fixture
}

func live(t task, mode string) (trial, error) {
	r := trial{Mode: mode}
	l, err := connect(mode)
	if err != nil {
		return r, err
	}
	defer l.close()
	pa, pb := prompt(t.Shared, t.Key), prompt(t.Private, t.Keys)
	done := make(chan error, 1)
	start := time.Now()
	go func() {
		r.A = infer(start, 18608, pa)
		if mode == "none" || r.A.Error != "" {
			done <- nil
			return
		}
		done <- l.send(start, wire(packet{t.ID, t.Key, r.A.Text}))
	}()
	ask := func(p string) call { return infer(start, 18609, p) }
	r.Private = ask(pb)
	r.Inbox, r.Poll = l.poll(start)
	if r.Private.Error == "" {
		r.Final = resolve(t, r.Inbox, ask)
	}
	err = <-done
	l.mu.Lock()
	r.Wire = l.log
	l.mu.Unlock()
	if err != nil {
		return r, err
	}
	for _, c := range append([]call{r.A, r.Private}, r.Final...) {
		if c.Error != "" {
			return r, fmt.Errorf("model: %s", c.Error)
		}
	}
	return r, nil
}
func probeOrder(i int) []string {
	if i%2 == 0 {
		return []string{"h2", "udp"}
	}
	return []string{"udp", "h2"}
}
func fixtures(t task) []fixture {
	good := packet{t.ID, t.Key, t.Shared[t.Key[0]-'A']}
	wrong := good
	wrong.Text = "111"
	if wrong.Text == good.Text {
		wrong.Text = "222"
	}
	other := good
	other.Key = "Z"
	return []fixture{{Kind: "absent"}, {Kind: "correct", Input: wire(good)}, {Kind: "wrong", Input: wire(wrong)}, {Kind: "irrelevant", Input: wire(other)}}
}
func filename(i int) string { return fmt.Sprintf("%03d.json", i) }
func save(dir, name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name), append(data, '\n'), 0644)
}
func collect(dir string, cal bool) error {
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		return fmt.Errorf("need empty raw directory")
	}
	var warm []call
	for _, p := range []int{18608, 18609} {
		c := infer(time.Now(), p, wrap("Return only 123."))
		warm = append(warm, c)
		if err = save(dir, "warm.json", warm); err != nil {
			return err
		}
		if c.Error != "" {
			return fmt.Errorf("warmup: %s", c.Error)
		}
	}
	plans := plan(cal)
	for i, p := range plans {
		b := bundle{Plan: p, Task: taskFor(p.ID)}
		var payload string
		persist := func(e error) error {
			if w := save(dir, filename(i), b); w != nil {
				return w
			}
			return e
		}
		for _, m := range p.Order {
			r, e := live(b.Task, m)
			b.Live = append(b.Live, r)
			if err = persist(e); err != nil {
				return err
			}
			if m == "h2" {
				payload = r.Wire.Payload
			}
		}
		for _, m := range probeOrder(i) {
			l, e := connect(m)
			if e != nil {
				return e
			}
			e = l.send(time.Now(), payload)
			l.close()
			b.Replay = append(b.Replay, probe{m, l.log})
			if err = persist(e); err != nil {
				return err
			}
		}
		if cal {
			for _, f := range fixtures(b.Task) {
				start := time.Now()
				f.Final = resolve(b.Task, f.Input, func(p string) call { return infer(start, 18609, p) })
				b.Fixtures = append(b.Fixtures, f)
				for _, a := range f.Final {
					if a.Error != "" {
						return persist(fmt.Errorf("fixture: %s", a.Error))
					}
				}
			}
		}
		if e := persist(nil); e != nil {
			return e
		}
		fmt.Printf("Completed bundle %d/%d\n", i+1, len(plans))
	}
	return nil
}
func validateCall(c call, p string, min int64) bool {
	return c.Start >= min && c.End > c.Start && c.Prompt == p && c.In > 0 && c.Out > 0 && c.Out <= 32 && c.Cache == 0 && c.Error == "" && (c.Stop == "eos" || c.Stop == "word" || c.Stop == "limit")
}
func validFinal(t task, msg string, c []call, poll int64) bool {
	if len(c) == 0 {
		return false
	}
	if usable(msg, t.ID, t.Key) {
		if !validateCall(c[0], hint(t.Key, msg), poll) {
			return false
		}
		if strings.TrimSpace(c[0].Text) != "LOOKUP" {
			return len(c) == 1
		}
		poll = c[0].End
		c = c[1:]
	}
	return len(c) == 1 && validateCall(c[0], prompt(t.Shared, t.Key), poll)
}
func validWire(w delivery, mode, payload string, min int64) bool {
	if mode == "none" {
		return w == (delivery{})
	}
	if w.Payload != payload || w.Sent < min {
		return false
	}
	if mode == "h2" && (!w.Reused || w.Protocol != "HTTP/2.0") {
		return false
	}
	if mode == "udp" && (w.Reused || w.Protocol != "UDP") {
		return false
	}
	if w.Arrived == 0 {
		return mode == "udp" && w.Received == ""
	}
	return w.Arrived >= w.Sent && w.Received == payload
}
