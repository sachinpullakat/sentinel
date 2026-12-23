package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sys/unix"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"
)

var decoded, reserveFailures atomic.Uint64

type Attribution struct{ Container, Pod, Namespace, Node string }

func localIdentity() (uint64, Attribution) {
	var st unix.Stat_t
	if unix.Stat("/sys/fs/cgroup", &st) != nil || st.Ino <= 1 {
		return 0, Attribution{}
	}
	return st.Ino, Attribution{os.Getenv("LAB_CONTAINER"), os.Getenv("POD_NAME"), os.Getenv("POD_NAMESPACE"), os.Getenv("NODE_NAME")}
}

type Live struct {
	Finding
	EventKey    string
	DetectionNS int64
	Workload    Attribution
}
type Health struct {
	Late, Expired, Duplicates, Durable, Excluded                    uint64
	Segments                                                        int
	SpoolBytes, Quota                                               int64
	DBReady                                                         bool
	Policy                                                          int64
	RingFailures, Decoded, Dropped, Committed, Unconfirmed, Retries uint64
	Depth, Peak                                                     int
	Running                                                         bool
}

const insertLive = `
with added as (
 insert into evidence(group_id,body,event_key)
 select x->>'Group',x,x->>'EventKey' from jsonb_array_elements($1::jsonb) x
 on conflict(event_key) do nothing returning group_id,body
)
, updated as (insert into incidents(id,risk)
select group_id,max((body->>'Risk')::int) from added where jsonb_typeof(body->'Alerts')='array' group by group_id
on conflict(id) do update set risk=greatest(incidents.risk,excluded.risk)) select jsonb_array_length($1::jsonb)`

func capacity(key string, def int) (int, error) {
	s := os.Getenv(key)
	if s == "" {
		return def, nil
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < 1 || v > 8192 {
		return 0, errors.New("invalid " + key)
	}
	return v, nil
}
func agent(ctx context.Context, a *Engine) error { return ingest(ctx, a, sensor) }
func ingest(ctx context.Context, a *Engine, collect func(context.Context, chan<- Event) error) error {
	size, err := capacity("BATCH", 128)
	if err != nil {
		return err
	}
	depth, err := capacity("QUEUE", 1024)
	if err != nil {
		return err
	}
	registry, err := approved(os.Getenv("LAB_WORKLOADS"), os.Getenv("NODE_NAME"), time.Now().Unix())
	if err != nil {
		return err
	}
	pool, err := db(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()

	path := os.Getenv("SPOOL_DIR")
	if path == "" {
		path = filepath.Join("/tmp", "sentinel-spool")
	}
	quota, err := capacity("SPOOL_MIB", 64)
	if err != nil {
		return err
	}
	disk, err := openSpool(path, int64(quota)<<20)
	if err != nil {
		return err
	}
	defer disk.dir.Close()
	run := rand.Text() + "-"
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	q := make(chan Event, depth)
	done := make(chan error, 1)
	go func() { done <- collect(ctx, q); close(q) }()
	batch := make([]Live, 0, size)
	h := Health{Running: true, Quota: disk.limit}
	var latest atomic.Value
	latest.Store(h)
	updates := make(chan policyUpdate, 1)
	finish := make(chan struct{})
	result := make(chan error, 1)
	go func() { result <- deliver(pool, disk, run, &latest, updates, finish); stop() }()
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	own, metadata := localIdentity()
	ownOnly := os.Getenv("OWN_CGROUP_ONLY") == "1"
	var seq int64
	flush := func() {
		if len(batch) == 0 {
			return
		}
		b, err := json.Marshal(batch)
		if err == nil {
			err = disk.put(b)
		}
		if err != nil {
			h.Unconfirmed += uint64(len(batch))
			slog.Error("spool rejected batch", "error", err, "events", len(batch))
		} else {
			h.Durable += uint64(len(batch))
		}
		clear(batch)
		batch = batch[:0]
	}
	publish := func() {
		h.Decoded = decoded.Load()
		h.Dropped = drops.Load()
		h.RingFailures = reserveFailures.Load()
		h.Depth = len(q)
		h.Late = a.Late
		h.Expired = a.Expired
		h.Duplicates = a.Duplicates
		latest.Store(h)
	}
	for {
		select {
		case e, ok := <-q:
			if !ok {
				flush()
				h.Running = false
				publish()
				close(finish)
				return errors.Join(<-done, <-result)
			}
			workload, resolved := registry.lookup(e.Cgroup)
			if own != 0 && own == e.Cgroup {
				workload = metadata
				resolved = true
			}
			if ownOnly && !resolved {
				h.Excluded++
				continue
			}
			h.Peak = max(h.Peak, min(cap(q), len(q)+1))
			seq++
			f := a.Apply(e)
			f.Group = run + strconv.FormatInt(h.Policy, 10) + "-" + f.Group
			var now unix.Timespec
			unix.ClockGettime(unix.CLOCK_MONOTONIC, &now)

			batch = append(batch, Live{f, run + strconv.FormatInt(seq, 10), now.Nano() - int64(e.NS), workload})
			if len(batch) == size {
				flush()
			}
		case change := <-updates:
			flush()
			a = change.engine
			h.Policy = change.version
		case <-tick.C:
			flush()
			publish()
		}
	}
}

type policyUpdate struct {
	engine  *Engine
	version int64
}

func deliver(p *pgxpool.Pool, s *spool, run string, latest *atomic.Value, updates chan<- policyUpdate, finish <-chan struct{}) error {
	var committed, retries, version uint64
	var ready, initialized, closing bool
	var deadline, last time.Time
	delay := 100 * time.Millisecond
	report := func() {
		h := latest.Load().(Health)
		h.Committed = committed
		h.Retries = retries
		h.DBReady = ready
		h.Segments, h.SpoolBytes = s.stats()
		op, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if _, err := p.Exec(op, "insert into agents values($1,now(),$2) on conflict(run) do update set seen=now(),stats=excluded.stats", run, h); err != nil {
			ready = false
			h.DBReady = false
		}
		slog.Info("agent", "health", h)
		if ready && !closing {
			next, v, err := nextPolicy(op, p, int64(version))
			if err == nil && next != nil {
				select {
				case updates <- policyUpdate{next, v}:
					version = uint64(v)
				default:
				}
			}
		}
	}
	defer report()
	for {
		if !closing {
			select {
			case <-finish:
				closing = true
				finish = nil
				deadline = time.Now().Add(8 * time.Second)
			default:
			}
		}
		if closing && time.Now().After(deadline) {
			return errors.New("shutdown with pending delivery")
		}
		b, err := s.head()
		if err != nil {
			return err
		}
		if closing && b == nil {
			return nil
		}
		op, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		if !initialized {
			_, err = p.Exec(op, schema)
			initialized = err == nil
		}
		if err == nil && b != nil {
			var n int
			err = p.QueryRow(op, insertLive, b).Scan(&n)
			if err == nil {
				committed += uint64(n)
				if err = s.ack(); err != nil {
					cancel()
					return err
				}
			}
		}
		cancel()
		ready = err == nil
		if time.Since(last) >= 2*time.Second || last.IsZero() {
			report()
			last = time.Now()
		}
		if err != nil {
			retries++
			select {
			case <-time.After(delay):
			case <-finish:
			}
			delay = min(2*time.Second, delay*2)
			continue
		}
		delay = 100 * time.Millisecond
		if b == nil {
			select {
			case <-s.wake:
			case <-time.After(time.Second):
			case <-finish:
			}
		}
	}
}
