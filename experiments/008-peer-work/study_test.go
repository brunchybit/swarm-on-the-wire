package main

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestGate(t *testing.T) {
	p := packet{100, "A", "123"}
	for _, x := range []struct {
		raw  string
		want bool
	}{
		{wire(p), true}, {wire(packet{99, "A", "123"}), false}, {wire(packet{100, "B", "123"}), false}, {wire(packet{100, "A", "1234"}), false}, {"", false}, {"bad", false},
	} {
		if usable(x.raw, 100, "A") != x.want {
			t.Fatal(x)
		}
	}
	if timely(0, 1) || timely(2, 1) || !timely(1, 1) {
		t.Fatal("poll")
	}
}
func TestPolicy(t *testing.T) {
	q := taskFor(0)
	if !strings.Contains(prompt(q.Shared, q.Key), "A=") {
		t.Fatal(q)
	}
	fake := func(p string) call {
		a := "LOOKUP"
		if p == prompt(q.Shared, q.Key) {
			a = q.Shared[q.Key[0]-'A']
		}
		return call{Prompt: p, Text: a}
	}
	if a := resolve(q, "", fake); len(a) != 1 || !correct(a[0], q.Shared, q.Key) {
		t.Fatal(a)
	}
	a := resolve(q, wire(packet{0, q.Key, "100"}), fake)
	if len(a) != 2 || !correct(a[1], q.Shared, q.Key) {
		t.Fatal(a)
	}
	if correct(call{Text: "wrong"}, q.Shared, q.Key) {
		t.Fatal("wrong")
	}
}
func TestPaths(t *testing.T) {
	for _, mode := range []string{"h2", "udp"} {
		l, e := connect(mode)
		if e != nil {
			t.Fatal(e)
		}
		start := time.Now()
		if e = l.send(start, "hello"); e != nil {
			t.Fatal(e)
		}
		msg, at := l.poll(start)
		l.close()
		if msg != "hello" || l.log.Arrived <= 0 || l.log.Arrived > at || l.log.Sent > l.log.Arrived {
			t.Fatal(l.log)
		}
	}
}
func TestStats(t *testing.T) {
	var d [24]float64
	for i := range d {
		d[i] = 21
	}
	lo, hi := interval(d)
	if math.Abs(lo-21) > 1e-9 || hi != 21 || decision(lo, hi, -5, 0, 20) != "supported" || decision(20, 20, 0, 0, 20) != "against" || decision(22, 23, -9, 0, 20) != "unresolved" {
		t.Fatal(lo, hi)
	}
}

func TestCheck(t *testing.T) {
	q := taskFor(1)
	p := packet{q.ID, q.Key, q.Shared[q.Key[0]-'A']}
	msg := wire(p)
	if !validWire(delivery{Sent: 1, Arrived: 2, Payload: msg, Received: msg, Protocol: "UDP"}, "udp", msg, 1) {
		t.Fatal("udp")
	}
	if validWire(delivery{Sent: 1, Arrived: 2, Payload: msg, Received: msg, Protocol: "HTTP/2.0"}, "h2", msg, 1) {
		t.Fatal("cold path")
	}
	a := call{Prompt: hint(q.Key, msg), Text: p.Text, Start: 20, End: 21, In: 22, Out: 4, Stop: "eos"}
	if !validFinal(q, msg, []call{a}, 19) || validFinal(q, "", []call{a}, 19) || validFinal(q, msg, []call{a}, 24) {
		t.Fatal("context")
	}
	if checkTrial(q, trial{Mode: "udp", Inbox: msg, Poll: 10, Wire: delivery{Sent: 5, Arrived: 12}}) == nil {
		t.Fatal("late")
	}
	if _, err := report(t.TempDir(), true); err == nil {
		t.Fatal("incomplete")
	}
}
func TestOrder(t *testing.T) {
	orders := map[[3]string]int{}
	for _, p := range plan(false) {
		orders[p.Order]++
	}
	if len(orders) != 6 {
		t.Fatal(orders)
	}
	for _, n := range orders {
		if n != 8 {
			t.Fatal(orders)
		}
	}
}
