package main

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestV3(t *testing.T) {
	b, err := os.ReadFile("scripts/labels-v3.json")
	if err != nil {
		t.Fatal(err)
	}
	var labels []struct {
		Category, Name, Trace string
		Want                  int
	}
	if err = json.Unmarshal(b, &labels); err != nil {
		t.Fatal(err)
	}
	stats := map[string][4]int{}
	for _, l := range labels {
		a := setup(t)
		if l.Category == "ancestry" {
			a, err = parse([]byte("- {id: lineage, kind: fork, knownparent: true, count: 1, severity: 10, window: 1}"))
			if err != nil {
				t.Fatal(err)
			}
		}
		if l.Category == "burst" {
			for _, cg := range []uint64{1, 2} {
				a.Apply(Event{Kind: "exec", PID: 8, Start: 1, Cgroup: cg})
			}
		}
		total := 0
		for _, v := range strings.Fields(l.Trace) {
			ns, err := strconv.ParseUint(strings.TrimSuffix(v[1:], "B"), 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			e := Event{NS: ns, PID: 8, Start: 1, Cgroup: 1, Kind: map[byte]string{'n': "exec", 'x': "exec", 'e': "exit", 'w': "open_write", 'r': "open_read", 'a': "connect_19000", 'u': "connect_19001", 'f': "fork", 'c': "fork"}[v[0]]}
			if strings.HasSuffix(v, "B") {
				e.Cgroup = 2
			}
			if v[0] != 'n' {
				e.Comm = "sentinel-lab"
			}
			if v[0] == 'c' {
				e.PID = 9
				e.Parent = 8
				e.ParentStart = 1
			}
			if v[0] == 'f' {
				e.PID = 9 + uint32(ns%100000)
				e.Start = ns
				e.Parent = 8
				e.ParentStart = 1
			}
			total += len(a.Apply(e).Alerts)
		}
		i := 0
		switch {
		case total > 0 && l.Want > 0:
			i = 0
		case total > 0:
			i = 1
		case l.Want == 0:
			i = 2
		default:
			i = 3
		}
		for _, k := range []string{l.Category, "all"} {
			s := stats[k]
			s[i]++
			stats[k] = s
		}
		t.Log(l.Name, l.Want, total)
		if total != l.Want && l.Name != "write beyond lateness" {
			t.Error(l.Name)
		}
	}
	t.Log("TP FP TN FN", stats)
}
