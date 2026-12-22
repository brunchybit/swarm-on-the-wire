package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

type directory [16]string
type task struct {
	ID              int
	Shared, Private directory
	Key, Keys       string
}

func taskFor(id int) task {
	rng := rand.New(rand.NewSource(int64(88000 + id)))
	makeDir := func(n int) (d directory, k string) {
		p := rng.Perm(900)
		for i := range d {
			d[i] = fmt.Sprint(100 + p[i])
		}
		for _, v := range rng.Perm(16)[:n] {
			k += string(rune('A' + v))
		}
		return
	}
	t := task{ID: id}
	t.Shared, t.Key = makeDir(1)
	t.Private, t.Keys = makeDir(1 + 2*(id%2))
	return t
}

type schedule struct {
	Pass, ID int
	Order    [3]string
}

func plan(cal bool) []schedule {
	if cal {
		var out []schedule
		for i := range 4 {
			out = append(out, schedule{0, i, [3]string{"none", "h2", "udp"}})
		}
		return out
	}
	rng := rand.New(rand.NewSource(88002))
	var out []schedule
	for pass := 1; pass <= 2; pass++ {
		ids := make([]int, 24)
		for i := range ids {
			ids[i] = 100 + i
		}
		rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
		var pools [2][][3]string
		for i := range pools {
			base := [][3]string{{"h2", "none", "udp"}, {"h2", "udp", "none"}, {"none", "h2", "udp"}, {"none", "udp", "h2"}, {"udp", "h2", "none"}, {"udp", "none", "h2"}}
			pool := append(base, base...)
			rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
			pools[i] = pool
		}
		for _, id := range ids {
			g := id % 2
			out = append(out, schedule{pass, id, pools[g][0]})
			pools[g] = pools[g][1:]
		}
	}
	return out
}

func wrap(s string) string { return "<|im_start|>user\n" + s + "<|im_end|>\n<|im_start|>assistant\n" }
func prompt(d directory, keys string) string {
	var b strings.Builder
	b.WriteString("Read this directory. Each letter maps to one three-digit code.\n")
	for i, v := range d {
		fmt.Fprintf(&b, "%c=%s\n", 'A'+i, v)
	}
	fmt.Fprintf(&b, "Look up %s. Return only the code(s) in that order, separated by single spaces if more than one. No explanation.", strings.Join(strings.Split(keys, ""), ", "))
	return wrap(b.String())
}

type packet struct {
	ID        int
	Key, Text string
}

func wire(p packet) string { b, _ := json.Marshal(p); return string(b) }
func usable(msg string, id int, key string) bool {
	var p packet
	if json.Unmarshal([]byte(msg), &p) != nil || p.ID != id || p.Key != key {
		return false
	}
	s := strings.TrimSpace(p.Text)
	return len(s) == 3 && strings.Trim(s, "0123456789") == ""
}
func hint(key, msg string) string {
	return wrap("Peer directory result: " + msg + "\nReturn only the three-digit code for " + key + ". If unusable return LOOKUP.")
}

type call struct {
	Prompt, Text, Stop, Error string
	Start, End                int64
	In, Out, Cache            int
}

func correct(a call, d directory, keys string) bool {
	if a.Error != "" || a.Stop == "limit" {
		return false
	}
	values := strings.Fields(a.Text)
	if len(values) != len(keys) {
		return false
	}
	for i, v := range values {
		if v != d[keys[i]-'A'] {
			return false
		}
	}
	return true
}
func resolve(t task, msg string, ask func(string) call) []call {
	var calls []call
	if usable(msg, t.ID, t.Key) {
		a := ask(hint(t.Key, msg))
		calls = append(calls, a)
		if a.Error != "" || strings.TrimSpace(a.Text) != "LOOKUP" {
			return calls
		}
	}
	return append(calls, ask(prompt(t.Shared, t.Key)))
}

var client = http.Client{Timeout: 30 * time.Second}

func since(start time.Time) int64 { return time.Since(start).Nanoseconds() }
func infer(start time.Time, port int, prompt string) (c call) {
	c.Prompt = prompt
	data, _ := json.Marshal(map[string]any{"prompt": prompt, "temperature": 0, "seed": 6006, "cache_prompt": false, "stream": false, "n_predict": 32, "stop": []string{"<|im_end|>"}})
	c.Start = since(start)
	defer func() { c.End = since(start) }()
	res, err := client.Post(fmt.Sprintf("http://127.0.0.1:%d/completion", port), "application/json", strings.NewReader(string(data)))
	if err != nil {
		c.Error = err.Error()
		return
	}
	defer res.Body.Close()
	var response struct {
		Content string
		Stop    string `json:"stop_type"`
		Timings struct {
			In    int `json:"prompt_n"`
			Out   int `json:"predicted_n"`
			Cache int `json:"cache_n"`
		}
	}
	raw, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != 200 || json.Unmarshal(raw, &response) != nil {
		c.Error = fmt.Sprintf("HTTP %d %v: %s", res.StatusCode, err, raw)
		return
	}
	c.Text, c.Stop = response.Content, response.Stop
	c.In, c.Out, c.Cache = response.Timings.In, response.Timings.Out, response.Timings.Cache
	if c.In <= 0 || c.Out <= 0 || c.Cache != 0 || c.Stop == "" {
		c.Error = "invalid server accounting"
	}
	return
}
