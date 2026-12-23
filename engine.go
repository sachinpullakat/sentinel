package main

import (
	"bytes"
	"errors"
	"gopkg.in/yaml.v3"
	"io"
	"os"
	"strconv"
)

func ioKind(s string) bool {
	return s == "open_read" || s == "open_write" || s == "connect_19000" || s == "connect_19001"
}

type Rule struct {
	KnownParent                       bool
	ID, Kind, Comm, After, Advice     string
	Severity, Count, Window, Suppress int
}
type Finding struct {
	Event
	Group     string
	Alerts    []Rule
	Risk      int
	Ancestors []string
}
type state struct {
	history []Event
	last    map[string]uint64
	risk    int
	water   uint64
}
type Engine struct {
	Lateness                  uint64
	Late, Expired, Duplicates uint64
	rules                     map[string][]Rule
	groups                    map[string]*state
	parents                   map[string]string
	order                     []string
}

func parse(b []byte) (*Engine, error) {
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	var rules []Rule
	if err := d.Decode(&rules); err != nil {
		return nil, err
	}
	if len(rules) == 0 || len(rules) > 64 || d.Decode(new(any)) != io.EOF {
		return nil, errors.New("invalid document")
	}
	a := &Engine{rules: map[string][]Rule{}, groups: map[string]*state{}, parents: map[string]string{}}
	a.Lateness = 5000000
	if raw := os.Getenv("LATENESS_US"); raw != "" {
		v, err := strconv.ParseUint(raw, 10, 32)
		if err != nil || v > 10000000 {
			return nil, errors.New("invalid LATENESS_US")
		}
		a.Lateness = v * 1000
	}
	seen := map[string]bool{}
	valid := func(s string) bool { return s == "fork" || s == "exec" || s == "exit" || ioKind(s) }
	for _, r := range rules {
		if r.KnownParent && r.Count != 1 || seen[r.ID] || r.ID == "" || !valid(r.Kind) || r.After != "" && !valid(r.After) || r.Count < 1 || r.Count > 64 || r.Severity < 1 || r.Severity > 100 || r.Window < 1 || r.Window > 300 || r.Suppress < 0 || r.Suppress > 300 {
			return nil, errors.New("invalid rule " + r.ID)
		}
		seen[r.ID] = true
		a.rules[r.Kind] = append(a.rules[r.Kind], r)
	}
	return a, nil
}
func (a *Engine) Apply(e Event) Finding {
	key := e.Key()
	parent := e.ParentKey()
	prefix := ""
	if e.Cgroup != 0 {
		prefix = strconv.FormatUint(e.Cgroup, 10) + ":"
		key = prefix + key
		parent = prefix + parent
	}
	if _, ok := a.parents[key]; !ok {
		if len(a.order) >= 4096 {
			delete(a.parents, a.order[0])
			delete(a.groups, a.order[0])
			a.order = a.order[1:]
		}
		a.order = append(a.order, key)
		a.parents[key] = parent
	}
	f := Finding{Event: e, Group: key}
	for p := parent; p != "" && len(f.Ancestors) < 16; p = a.parents[p] {
		f.Ancestors = append(f.Ancestors, p[len(prefix):])
	}
	if e.Kind == "fork" && a.parents[parent] != "" {
		f.Group = parent
	}
	s := a.groups[f.Group]
	if s == nil || e.NS > s.water+300e9 {
		s = &state{last: map[string]uint64{}}
		a.groups[f.Group] = s
	}
	f.Risk = s.risk
	late := e.NS < s.water
	if late {
		a.Late++
		if s.water-e.NS > a.Lateness {
			a.Expired++
			return f
		}
	}
	if e.NS != 0 {
		for i := len(s.history) - 1; i >= 0 && s.history[i].NS >= e.NS; i-- {
			v := s.history[i]
			if v == e || (e.Kind == "fork" && e.PID != 0 && v.Kind == "fork" && v.PID == e.PID && v.Start == e.Start) {
				a.Duplicates++
				return f
			}
		}
	}
	s.water = max(e.NS, s.water)
	if len(s.history) == 64 {
		s.history = s.history[1:]
	}
	s.history = append(s.history, e)
	pos := len(s.history) - 1
	for pos > 0 && s.history[pos-1].NS > e.NS {
		s.history[pos] = s.history[pos-1]
		pos--
	}
	s.history[pos] = e
	// A late prerequisite can complete a previously unmatched sequence.
	for end := pos; end < len(s.history); end++ {
		target := s.history[end]
		for _, r := range a.rules[target.Kind] {
			if end != pos && (r.KnownParent || r.After != e.Kind && !(r.Count > 1 && e.Kind == target.Kind) || target.NS-e.NS > uint64(r.Window)*1e9) {
				continue
			}
			if end != pos && r.After == e.Kind && e.NS == target.NS {
				continue
			}
			if (r.KnownParent && a.parents[parent] == "") || r.Comm != "" && r.Comm != target.Comm {
				continue
			}
			if t, ok := s.last[r.ID]; ok && (target.NS < t || (end != pos && target.NS == t) || target.NS-t < uint64(r.Suppress)*1e9) {
				continue
			}
			n := 0
			prior := r.After == ""
			for i := end; i >= 0; i-- {
				v := s.history[i]
				if target.NS-v.NS > uint64(r.Window)*1e9 {
					break
				}
				if v.Kind == r.After && v.NS < target.NS {
					prior = true
				}
				if v.Kind == r.Kind && (r.Comm == "" || v.Comm == r.Comm) {
					n++
				}
			}
			if prior && n >= r.Count {
				s.last[r.ID] = target.NS
				f.Alerts = append(f.Alerts, r)
				s.risk = min(100, s.risk+r.Severity)
			}
		}
	}
	f.Risk = s.risk
	return f
}
