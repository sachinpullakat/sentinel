//go:build linux

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestBPFProof(t *testing.T) {
	if os.Getenv("SENTINEL_BPF_TEST") != "isolated" {
		t.Skip("isolated lab only")
	}
	if err := doctor(); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile("/tmp/sentinel.test", os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		t.Fatal(err)
	}
	file.Close()
	defer os.Remove("/tmp/sentinel.test")
	path := filepath.Join(t.TempDir(), "sentinel-lab")
	if err := exec.Command("gcc", "scripts/work.c", "-o", path).Run(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	q := make(chan Event, 128)
	done := make(chan error, 1)
	go func() { done <- sensor(ctx, q) }()
	own, _ := localIdentity()
	seen := map[string]bool{}
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	for len(seen) < 6 {
		select {
		case err := <-done:
			t.Fatalf("ended early %v %v", err, seen)
		case <-ctx.Done():
			t.Fatalf("missing events %v", seen)
		case e := <-q:
			if e.Cgroup == own {
				seen[e.Kind] = true
			}
		case <-tick.C:
			if err := exec.Command(path).Run(); err != nil {
				t.Fatal(err)
			}
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"exec", "exit", "open_read", "open_write", "connect_19000", "connect_19001"} {
		if !seen[k] {
			t.Fatal(k)
		}
	}
	t.Log("observed", seen)
}
