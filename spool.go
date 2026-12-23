package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

var full = errors.New("spool capacity reached")

const maxSegment = 32 << 20

type segment struct {
	name string
	size int64
}
type spool struct {
	mu          sync.Mutex
	dir         *os.File
	pending     []segment
	used, limit int64
	next        uint64
	wake        chan struct{}
}

func openSpool(path string, limit int64) (*spool, error) {
	if err := os.MkdirAll(path, 0700); err != nil {
		return nil, err
	}
	var st unix.Stat_t
	if unix.Lstat(path, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFDIR || st.Mode&077 != 0 || int(st.Uid) != os.Geteuid() {
		return nil, errors.New("require private owned spool directory")
	}
	d, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	s := &spool{dir: d, limit: limit, wake: make(chan struct{}, 1)}
	ok := false
	defer func() {
		if !ok {
			d.Close()
		}
	}()
	if err = unix.Flock(int(d.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == ".partial" {
			if err = os.Remove(filepath.Join(path, name)); err != nil {
				return nil, err
			}
			continue
		}
		if !strings.HasSuffix(name, ".wal") {
			continue
		}
		id, err := strconv.ParseUint(strings.TrimSuffix(name, ".wal"), 10, 64)
		info, e := entry.Info()
		if err != nil || e != nil || len(name) != 24 || !info.Mode().IsRegular() || info.Mode().Perm()&077 != 0 || info.Size() > maxSegment || id == ^uint64(0) {
			return nil, errors.New("invalid spool entry")
		}
		s.next = max(s.next, id+1)
		s.pending = append(s.pending, segment{name, info.Size()})
		s.used += info.Size()
	}
	ok = true
	return s, nil
}
func (s *spool) put(payload []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	size := int64(len(payload) + 40)
	if size > maxSegment || s.used+size > s.limit || len(s.pending) >= 16384 {
		return full
	}
	tmp := filepath.Join(s.dir.Name(), ".partial")
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	digest := sha256.Sum256(payload)
	header := binary.LittleEndian.AppendUint64(nil, uint64(len(payload)))
	if _, err = f.Write(append(header, digest[:]...)); err == nil {
		_, err = f.Write(payload)
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	name := fmt.Sprintf("%020d.wal", s.next)
	s.next++
	if err = os.Rename(tmp, filepath.Join(s.dir.Name(), name)); err != nil {
		return err
	}
	if err = s.dir.Sync(); err != nil {
		return err
	}
	s.pending = append(s.pending, segment{name, size})
	s.used += size
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return nil
}
func (s *spool) stats() (int, int64) { s.mu.Lock(); defer s.mu.Unlock(); return len(s.pending), s.used }
func (s *spool) head() ([]byte, error) {
	s.mu.Lock()
	if len(s.pending) == 0 {
		s.mu.Unlock()
		return nil, nil
	}
	seg := s.pending[0]
	s.mu.Unlock()
	f, err := os.Open(filepath.Join(s.dir.Name(), seg.name))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxSegment+1))
	if err != nil || int64(len(b)) != seg.size || len(b) < 40 || binary.LittleEndian.Uint64(b) != uint64(len(b)-40) {
		return nil, errors.New("truncated spool segment")
	}
	digest := sha256.Sum256(b[40:])
	if !bytes.Equal(b[8:40], digest[:]) {
		return nil, errors.New("corrupt spool segment")
	}
	return b[40:], nil
}

// Only the single PostgreSQL writer removes a committed head.
func (s *spool) ack() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	first := s.pending[0]
	if err := os.Remove(filepath.Join(s.dir.Name(), first.name)); err != nil {
		return err
	}
	s.pending = s.pending[1:]
	s.used -= first.size
	return s.dir.Sync()
}
