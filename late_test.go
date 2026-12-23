package main

import "testing"

func TestLateWrite(t *testing.T) {
	a := setup(t)
	a.Apply(Event{Kind: "open_read", NS: 5})
	if len(a.Apply(Event{Kind: "open_write", NS: 4}).Alerts) != 1 {
		t.Fatal("missed late write")
	}
}
