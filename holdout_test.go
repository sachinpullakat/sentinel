package main

import (
	"encoding/json"
	"os"
	"testing"
)

// Measure misses separately from conformance tests. Late records are a known limitation.
func TestHoldout(t *testing.T) {
	b, err := os.ReadFile("scripts/holdout.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name  string
		Kinds []string
		Times []uint64
		Want  int
	}
	if err = json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	tp, fp, tn, fn := 0, 0, 0, 0
	for _, c := range cases {
		if len(c.Kinds) != len(c.Times) {
			t.Fatal(c.Name)
		}
		a := setup(t)
		n := 0
		for i, k := range c.Kinds {
			e := Event{Kind: k, Comm: "sentinel-lab", PID: 2, Start: 1, NS: c.Times[i]}
			if k == "normal" {
				e.Kind = "exec"
				e.Comm = "true"
			}
			n += len(a.Apply(e).Alerts)
		}
		switch {
		case n > 0 && c.Want > 0:
			tp++
		case n > 0:
			fp++
		case c.Want > 0:
			fn++
		default:
			tn++
		}
		t.Log(c.Name, "expected", c.Want, "observed", n)
		if n != c.Want {
			t.Errorf("regression %s", c.Name)
		}
	}
	t.Log("tp fp tn fn", tp, fp, tn, fn)
	if tp+tn == 0 {
		t.Fatal("no correct classifications")
	}
}
