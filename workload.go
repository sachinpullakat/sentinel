package main

import (
	"encoding/json"
	"errors"
	"time"
)

// Administrator-issued lab inventory. Never infer pod identity from process names.
type binding struct {
	Cgroup  uint64
	Expires int64
	Attribution
}
type inventory map[uint64]binding

func approved(raw, node string, now int64) (inventory, error) {
	if raw == "" {
		return nil, nil
	}
	var rows []binding
	invalid := errors.New("invalid lab inventory")
	if node == "" || len(raw) > 65536 || json.Unmarshal([]byte(raw), &rows) != nil || len(rows) > 128 {
		return nil, invalid
	}
	result := inventory{}
	for _, r := range rows {
		if r.Node == "" || r.Pod == "" || r.Namespace == "" || r.Container == "" || r.Cgroup <= 1 || r.Expires > now+3600 {
			return nil, invalid
		}
		if r.Node != node || r.Expires <= now {
			continue
		}
		if _, exists := result[r.Cgroup]; exists {
			return nil, invalid
		}
		result[r.Cgroup] = r
	}
	return result, nil
}
func (i inventory) lookup(id uint64) (Attribution, bool) {
	r, ok := i[id]
	if !ok || r.Expires <= time.Now().Unix() {
		return Attribution{}, false
	}
	return r.Attribution, true
}
