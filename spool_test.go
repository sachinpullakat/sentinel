package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSpoolRestart(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := openSpool(dir, 100); err == nil {
		t.Fatal("public directory")
	}
	os.Chmod(dir, 0700)
	s, err := openSpool(dir, 100)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = openSpool(dir, 100); err == nil {
		t.Fatal("double open")
	}
	for _, v := range []string{"alpha", "beta"} {
		if err = s.put([]byte(v)); err != nil {
			t.Fatal(err)
		}
	}
	if !errors.Is(s.put([]byte("more")), full) {
		t.Fatal("quota")
	}
	if n, b := s.stats(); n != 2 || b != 89 {
		t.Fatal(n, b)
	}
	s.dir.Close()
	if err = os.WriteFile(filepath.Join(dir, ".partial"), []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	s, err = openSpool(dir, 100)
	if err != nil {
		t.Fatal(err)
	}
	defer s.dir.Close()
	for _, v := range []string{"alpha", "beta"} {
		b, err := s.head()
		if err != nil || !bytes.Equal(b, []byte(v)) {
			t.Fatal(err, string(b))
		}
		if err = s.ack(); err != nil {
			t.Fatal(err)
		}
	}
	if n, b := s.stats(); n != 0 || b != 0 {
		t.Fatal("checkpoint")
	}
}
func TestDamage(t *testing.T) {
	for _, truncated := range []bool{false, true} {
		dir := filepath.Join(t.TempDir(), "private")
		s, err := openSpool(dir, 100)
		if err != nil {
			t.Fatal(err)
		}
		if err = s.put([]byte("12345")); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, s.pending[0].name)
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		b[40] ^= 1
		if truncated {
			b = b[:3]
		}
		if err = os.WriteFile(file, b, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = s.head(); err == nil {
			t.Fatal("corruption undetected")
		}
		if n, _ := s.stats(); n != 1 {
			t.Fatal("lost head")
		}
		s.dir.Close()
	}
}
func TestLateBounds(t *testing.T) {
	t.Setenv("LATENESS_US", "1")
	a := setup(t)
	e := Event{NS: 2000, PID: 2, Start: 1, Kind: "open_read"}
	a.Apply(e)
	e.Kind = "open_write"
	e.NS = 999
	if len(a.Apply(e).Alerts) != 0 || a.Expired != 1 {
		t.Fatal("expiry")
	}
	e.NS = 1000
	if len(a.Apply(e).Alerts) != 1 {
		t.Fatal("boundary")
	}
	if len(a.Apply(e).Alerts) != 0 || a.Duplicates != 1 {
		t.Fatal("duplicate")
	}
	e.Cgroup = 2
	if len(a.Apply(e).Alerts) != 1 {
		t.Fatal("isolation")
	}
	t.Setenv("LATENESS_US", "broken")
	if _, err := parse([]byte("- {id: child, kind: fork, severity: 1, count: 1, window: 1}")); err == nil {
		t.Fatal("config")
	}
}
