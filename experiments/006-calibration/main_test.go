package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSchedules(t *testing.T) {
	for _, s := range []string{"[1,2,3,4]", " [2,1,3,4]\n"} {
		if !valid("12 12 3 4", s) {
			t.Error(s)
		}
	}
	for _, s := range []string{"[1,1,3,4]", "[1,2,4,3]", "[1,2,3,4,5]", "[1,2,3]", "[1,2,3,4] extra", "[1,2,3,0]"} {
		if valid("12 12 3 4", s) {
			t.Error(s)
		}
	}
	for _, task := range tasks {
		if len(solutions(task)) == 0 {
			t.Errorf("unsolvable %s", task)
		}
	}
}

func TestStream(t *testing.T) {
	const event = "data: {\"content\":\"abc\",\"stop\":false}\n\n"
	var r row
	if err := readStream(strings.NewReader(event), time.Now(), &r, false, nil); err == nil {
		t.Fatal("truncated stream")
	}
	r = row{}
	if err := readStream(strings.NewReader(strings.Repeat(event, 6)), time.Now(), &r, true, nil); err != nil || !r.Closed || len(r.Events) != 4 {
		t.Fatal(err, r)
	}
	r = row{}
	if err := readStream(strings.NewReader(event+"data: {\"stop\":true,\"content\":\"\",\"timings\":{\"predicted_n\":2}}\n"), time.Now(), &r, false, nil); err != nil || r.Closed || len(r.Events) != 1 {
		t.Fatal(err, r)
	}
}
func TestReport(t *testing.T) {
	if _, err := report(t.TempDir()); err == nil {
		t.Fatal("missing data")
	}
	want, err := os.ReadFile("published/evidence.md")
	if os.IsNotExist(err) {
		t.Skip("before collection")
	}
	got, e := report("published/raw")
	if err != nil || e != nil || !bytes.Equal(want, got) {
		t.Fatal(err, e, "report mismatch")
	}
}
