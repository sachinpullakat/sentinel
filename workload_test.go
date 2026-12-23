package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestInventory(t *testing.T) {
	now := time.Now().Unix()
	good := binding{99, now + 180, Attribution{"runtimeid", "p", "ns", "node-a"}}
	other := good
	other.Node = "node-b"
	bad := good
	bad.Pod = ""
	expired := good
	expired.Expires = now - 1
	for _, tc := range []struct {
		rows           []binding
		valid, matched bool
	}{
		{[]binding{good, other}, true, true}, {[]binding{other}, true, false}, {[]binding{expired}, true, false}, {[]binding{good, good}, false, false}, {[]binding{bad}, false, false},
	} {
		b, _ := json.Marshal(tc.rows)
		m, err := approved(string(b), "node-a", now)
		if (err == nil) != tc.valid {
			t.Fatal(tc, err)
		}
		a, ok := m.lookup(99)
		if ok != tc.matched || ok && a != good.Attribution {
			t.Fatal(tc)
		}
	}
}
