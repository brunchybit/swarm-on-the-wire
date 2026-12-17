package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestReplaySelection(t *testing.T) {
	for _, tc := range []struct {
		index int
		want  string
	}{{4, "slot 2 assigned to A and D"}, {19, "idle observed"}, {1, "VALID"}} {
		var out bytes.Buffer
		var stamps []int64
		v := viewer{out: &out, request: tc.index}
		err := v.replay("published/raw", func(ns int64) { stamps = append(stamps, ns) })
		if err != nil || !strings.Contains(out.String(), tc.want) || strings.Count(out.String(), "Request ") != 1 || len(stamps) < 5 || stamps[0] <= 0 || stamps[len(stamps)-1] <= stamps[0] {
			t.Fatal(err, stamps, out.String())
		}
	}
}
func TestPlaybackOptions(t *testing.T) {
	for _, pair := range [][2]string{{"25", "1"}, {"-1", "1"}, {"a", "0"}, {"", "NaN"}, {"", "-1"}, {"", "Inf"}} {
		if _, err := options(pair[0], pair[1]); err == nil {
			t.Fatal(pair)
		}
	}
	v, err := options("0", "0.25")
	if err != nil || v.request != 0 || v.speed != 0.25 {
		t.Fatal(err, v)
	}
}
func TestLiveChunk(t *testing.T) {
	var out bytes.Buffer
	v := viewer{out: &out}
	var r row
	err := readStream(strings.NewReader("data: {\"content\":\"[1\"}\n"), time.Now(), &r, false, v.chunk)
	if err == nil || !strings.Contains(out.String(), "[1") {
		t.Fatal("must show partial stream before termination", err, out.String())
	}
}
func TestReplaySummary(t *testing.T) {
	var out bytes.Buffer
	v := viewer{out: &out, request: -1}
	if err := v.replay("published/raw", func(int64) {}); err != nil || !strings.Contains(out.String(), "12/18") || !strings.Contains(out.String(), "6 close requests") {
		t.Fatal(err, out.String())
	}
	if err := v.replay(t.TempDir(), func(int64) {}); err == nil {
		t.Fatal("accepted missing recording")
	}
}
