package main

import (
	"os"
	"testing"
)

func TestReport(t *testing.T) {
	rows, err := read("raw")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("evidence.md")
	if err != nil {
		t.Fatal(err)
	}
	got, err := render(rows)
	if err != nil || got != string(want) {
		t.Fatalf("evidence differs from archived data: %v", err)
	}
}

func TestRejectBadData(t *testing.T) {
	rows, err := read("raw")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]row{rows[1:], append(rows, rows[0])} {
		if _, err := render(bad); err == nil {
			t.Fatal("accepted missing or duplicate row")
		}
	}
	for _, change := range []func(*row){
		func(r *row) { r.Answer = -1 },
		func(r *row) { r.Workers++ },
		func(r *row) { r.Scanned++ },
		func(r *row) { r.Sent++ },
	} {
		copyRows := append([]row(nil), rows...)
		change(&copyRows[0])
		if _, err := render(copyRows); err == nil {
			t.Fatal("accepted invalid data")
		}
	}
}

func TestSummary(t *testing.T) {
	s := compare([]int{300, 600, 900}, []int{150, 600, 930})
	if s.total != 1680 || s.saved != 100.0*120/1800 || s.fewer != 1 || s.equal != 1 || s.more != 1 {
		t.Fatal(s)
	}
}

func TestReplicationReports(t *testing.T) {
	for _, dir := range []string{"replication", "replication-2", "published"} {
		rows, err := read(dir + "/raw")
		if err != nil {
			t.Fatal(err)
		}
		got, err := render(rows)
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(dir + "/evidence.md")
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Fatalf("%s report differs from raw data", dir)
		}
	}
}
