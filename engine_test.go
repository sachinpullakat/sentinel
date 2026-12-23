package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

func setup(t testing.TB) *Engine {
	b, _ := os.ReadFile("rules.yaml")
	a, err := parse(b)
	if err != nil {
		t.Fatal(err)
	}
	return a
}
func TestRecorded(t *testing.T) {
	a := setup(t)
	file, err := os.Open("evidence/kernel.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	d := json.NewDecoder(file)
	group := ""
	for i, want := range []string{"launch", "", "burst", "lifecycle"} {
		var e Event
		if err := d.Decode(&e); err != nil {
			t.Fatal(err)
		}
		f := a.Apply(e)
		if i == 0 {
			group = f.Group
		}
		got := ""
		if len(f.Alerts) > 0 {
			got = f.Alerts[0].ID
		}
		t.Log(i, e.Kind, want, got, f.Risk)
		if got != want || group != f.Group || i == 3 && f.Risk != 100 {
			t.Fatal(f)
		}
	}
}
func TestControls(t *testing.T) {
	for _, c := range []struct {
		name   string
		events []Event
		want   int
	}{
		{"ordinary", []Event{{Kind: "exec", Comm: "true"}}, 0},
		{"single", []Event{{Kind: "fork", Comm: "sentinel-lab"}}, 0},
		{"launch", []Event{{Kind: "exec", Comm: "sentinel-lab"}}, 1},
		{"burst", []Event{{Kind: "fork", Comm: "sentinel-lab"}, {Kind: "fork", Comm: "sentinel-lab"}, {Kind: "fork", Comm: "sentinel-lab"}}, 1},
		{"expired", []Event{{Kind: "fork", Comm: "sentinel-lab"}, {Kind: "fork", Comm: "sentinel-lab", NS: 6e9}}, 0},
		{"sequence", []Event{{Kind: "exec"}, {Kind: "exit", NS: 1}}, 1},
	} {
		a := setup(t)
		n := 0
		for _, e := range c.events {
			n += len(a.Apply(e).Alerts)
		}
		t.Log(c.name, c.want, n)
		if n != c.want {
			t.Error(c.name)
		}
	}
}
func TestReuse(t *testing.T) {
	a := setup(t)
	e := Event{PID: 2, Start: 1, Kind: "exec", Comm: "sentinel-lab"}
	a.Apply(e)
	e.Start++
	e.Kind = "exit"
	if a.Apply(e).Risk != 0 {
		t.Fatal("reuse")
	}
	for i := range 5000 {
		e.Start = uint64(i)
		a.Apply(e)
	}
	if len(a.groups) > 4096 {
		t.Fatal("bound")
	}
}
func TestInvalid(t *testing.T) {
	for _, s := range []string{"[]", "- id: x", "- bad: 1"} {
		if _, err := parse([]byte(s)); err == nil {
			t.Fatal(s)
		}
	}
}
func sample() []byte {
	b := make([]byte, 72)
	b[8] = 1
	b[32] = 2
	b[48] = 1
	b[52] = 1
	copy(b[56:], "sentinel-lab")
	return b
}
func FuzzDecode(f *testing.F) {
	f.Add(sample())
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = decode(b) })
}
func TestDecode(t *testing.T) {
	b := sample()
	e, err := decode(b)
	if err != nil || e.PID != 2 || e.Kind != "exec" {
		t.Fatal(e)
	}
	b[52] = 2
	if _, err := decode(b); err == nil {
		t.Fatal("version")
	}
}
func TestQueue(t *testing.T) {
	q := make(chan Event, 1)
	before := drops.Load()
	enqueue(q, Event{PID: 1})
	enqueue(q, Event{})
	if drops.Load() != before+1 || (<-q).PID != 1 {
		t.Fatal("overflow")
	}
}
func TestAuth(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	token := strings.Repeat("a", 32)
	if authorized(r, token) {
		t.Fatal("missing")
	}
	r.Header.Set("Authorization", "Bearer "+token)
	if !authorized(r, token) {
		t.Fatal("valid")
	}
}
func BenchmarkDecode(b *testing.B) {
	v := sample()
	for b.Loop() {
		decode(v)
	}
}
func BenchmarkApply(b *testing.B) {
	a := setup(b)
	e, _ := decode(sample())
	for b.Loop() {
		e.NS += 1e9
		a.Apply(e)
	}
}
func TestLatency(t *testing.T) {
	a := setup(t)
	e, _ := decode(sample())
	v := make([]int, 10000)
	for i := range v {
		e.NS += 1e9
		s := time.Now()
		a.Apply(e)
		v[i] = int(time.Since(s))
	}
	sort.Ints(v)
	t.Log("ns p50 p95 p99", v[4999], v[9499], v[9899])
}
