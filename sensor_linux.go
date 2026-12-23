package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/features"
	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/ringbuf"
	"log/slog"
	"os"
	"time"
)

func doctor() error {
	if _, err := os.Stat("/sys/kernel/btf/vmlinux"); err != nil {
		return err
	}
	if err := features.HaveProgramType(ebpf.RawTracepoint); err != nil {
		return err
	}
	return features.HaveMapType(ebpf.RingBuf)
}
func sensor(ctx context.Context, q chan<- Event) error {
	if err := doctor(); err != nil {
		return err
	}
	spec, err := ebpf.LoadCollectionSpec("lab.o")
	if err != nil {
		return err
	}
	c, err := ebpf.NewCollection(spec)
	if err != nil {
		return fmt.Errorf("%+v", err)
	}
	defer c.Close()
	r, err := ringbuf.NewReader(c.Maps["events"])
	if err != nil {
		return err
	}
	defer r.Close()
	var attached []link.Link
	detach := func() {
		for _, l := range attached {
			if err := l.Close(); err != nil {
				slog.Error("detach", "error", err)
			}
		}
		attached = nil
	}
	defer detach()
	for prog, name := range map[string]string{"attempts": "sys_enter", "executed": "sched_process_exec", "created": "sched_process_fork", "exited": "sched_process_exit"} {
		l, err := link.AttachRawTracepoint(link.RawTracepointOptions{Name: name, Program: c.Programs[prog]})
		if err != nil {
			return err
		}
		attached = append(attached, l)
	}
	slog.Info("attached")
	defer func() {
		var s [4]uint64
		for i := range s {
			if err := c.Maps["stats"].Lookup(uint32(i), &s[i]); err != nil {
				slog.Error(err.Error())
			}
		}
		slog.Info("observed filtered reserveFailures emitted", "counts", s, "queueDrops", drops.Load())
	}()
	draining := false
	var sampled time.Time
	for {
		if ctx.Err() != nil && !draining {
			detach()
			draining = true
			if err := r.Flush(); err != nil {
				return err
			}
		}
		if time.Since(sampled) >= time.Second || draining {
			var lost uint64
			if err := c.Maps["stats"].Lookup(uint32(2), &lost); err == nil {
				reserveFailures.Store(lost)
			}
			sampled = time.Now()
		}
		r.SetDeadline(time.Now().Add(time.Second))
		rec, err := r.Read()
		if errors.Is(err, ringbuf.ErrFlushed) {
			return nil
		}
		if errors.Is(err, os.ErrDeadlineExceeded) {
			continue
		}
		if err != nil {
			return err
		}
		e, err := decode(rec.RawSample)
		if err != nil {
			return err
		}
		decoded.Add(1)
		enqueue(q, e)
	}
}
