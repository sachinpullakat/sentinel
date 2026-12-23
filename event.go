package main

import (
	"encoding/binary"
	"errors"
	"strconv"
)

type Event struct {
	NS, Start, ParentStart, Cgroup uint64
	PID, Parent, UID, GID          uint32
	Kind, Comm, Source             string
}

func (e Event) Key() string       { return identity(e.PID, e.Start) }
func (e Event) ParentKey() string { return identity(e.Parent, e.ParentStart) }
func decode(b []byte) (Event, error) {
	u := binary.LittleEndian
	if len(b) != 72 || u.Uint32(b[52:]) != 1 || string(b[56:69]) != "sentinel-lab\x00" {
		return Event{}, errors.New("bad ABI")
	}
	k := u.Uint32(b[48:])
	if k < 1 || k > 7 || u.Uint32(b[32:]) == 0 || u.Uint64(b[8:]) == 0 {
		return Event{}, errors.New("bad identity or kind")
	}
	return Event{u.Uint64(b), u.Uint64(b[8:]), u.Uint64(b[16:]), u.Uint64(b[24:]), u.Uint32(b[32:]), u.Uint32(b[36:]), u.Uint32(b[40:]), u.Uint32(b[44:]), []string{"", "exec", "fork", "exit", "open_read", "open_write", "connect_19000", "connect_19001"}[k], "sentinel-lab", "kernel"}, nil
}

func identity(pid uint32, start uint64) string {
	var buf [32]byte
	b := strconv.AppendUint(buf[:0], uint64(pid), 10)
	return string(strconv.AppendUint(append(b, 47), start, 10))
}
