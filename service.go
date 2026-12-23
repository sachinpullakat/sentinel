package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"net/http"
	"os"
	"time"
)

//go:embed schema.sql
var schema string

//go:embed index.html
var page string

func db(ctx context.Context) (*pgxpool.Pool, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, errors.New("DATABASE_URL required")
	}
	return pgxpool.New(ctx, url)
}
func replay(ctx context.Context, a *Engine) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	p, err := db(ctx)
	if err != nil {
		return err
	}
	defer p.Close()
	if _, err = p.Exec(ctx, schema); err != nil {
		return err
	}
	tx, err := p.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	run := fmt.Sprintf("%x-", rand.Text())
	d := json.NewDecoder(os.Stdin)
	for i := 0; i <= 10000; i++ {
		var e Event
		err = d.Decode(&e)
		if err == io.EOF {
			return tx.Commit(ctx)
		}
		if err != nil || e.Source != "kernel" || e.Comm != "sentinel-lab" || e.PID == 0 || e.Start == 0 || (e.Kind != "fork" && e.Kind != "exec" && e.Kind != "exit" && !ioKind(e.Kind)) {
			return errors.New("invalid capture")
		}
		e.Source = "recorded"
		f := a.Apply(e)
		f.Group = run + f.Group
		if _, err = tx.Exec(ctx, "insert into evidence(group_id,body) values($1,$2)", f.Group, f); err != nil {
			return err
		}
		if len(f.Alerts) > 0 {
			if _, err = tx.Exec(ctx, "insert into incidents(id,risk) values($1,$2) on conflict(id) do update set risk=excluded.risk", f.Group, f.Risk); err != nil {
				return err
			}
		}
	}
	return errors.New("capture too large")
}
func authorized(r *http.Request, token string) bool {
	return len(token) >= 32 && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) == 1
}
func serve(ctx context.Context) error {
	p, err := db(ctx)
	if err != nil {
		return err
	}
	defer p.Close()
	reader, admin := os.Getenv("READ_TOKEN"), os.Getenv("ADMIN_TOKEN")
	if len(reader) < 32 || reader == admin {
		return errors.New("configure distinct tokens")
	}
	m := api(p, reader, admin)
	s := http.Server{Addr: "127.0.0.1:8080", Handler: m, ReadTimeout: 5 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 15 * time.Second}
	go func() { <-ctx.Done(); s.Close() }()
	err = s.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
func api(p *pgxpool.Pool, reader, admin string) http.Handler {
	slots := make(chan struct{}, 32)
	m := http.NewServeMux()
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, page)
	})
	m.HandleFunc("/v1/", func(w http.ResponseWriter, r *http.Request) {
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "busy", 429)
			return
		}
		if !authorized(r, admin) && !(r.Method == "GET" && authorized(r, reader)) {
			http.Error(w, "denied", 403)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/v1/stream" {
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-store")
			tick := time.NewTicker(time.Second)
			defer tick.Stop()
			for i := 0; i < 5; i++ {
				op, cancel := context.WithTimeout(r.Context(), time.Second)
				var data []byte
				err := p.QueryRow(op, "select coalesce(json_agg(t),'[]') from (select body from evidence where event_key is not null and body->>'Source'='kernel' order by id desc limit 200) t").Scan(&data)
				cancel()
				if err != nil {
					return
				}
				if _, err = fmt.Fprintf(w, "data: %s\\n\\n", data); err != nil {
					return
				}
				if err = http.NewResponseController(w).Flush(); err != nil {
					return
				}
				select {
				case <-r.Context().Done():
					return
				case <-tick.C:
				}
			}
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if r.URL.Path == "/v1/policy" || r.URL.Path == "/v1/policy/validate" {
			policyAPI(ctx, p, w, r)
			return
		}
		if r.Method == "POST" && r.URL.Path == "/v1/status" {
			var v struct{ ID, Status, Note string }
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&v) != nil || v.Note == "" {
				http.Error(w, "invalid", 400)
				return
			}
			switch v.Status {
			case "ACKNOWLEDGED", "INVESTIGATING", "RESOLVED", "DISMISSED", "OPEN":
			default:
				http.Error(w, "invalid", 400)
				return
			}
			tag, err := p.Exec(ctx, "with u as (update incidents set status=$2 where id=$1 returning id) insert into audit(incident,status,note) select id,$2,$3 from u", v.ID, v.Status, v.Note)
			if err != nil || tag.RowsAffected() != 1 {
				http.Error(w, "update failed", 409)
				return
			}
			w.WriteHeader(204)
			return
		}
		sql := map[string]string{"/v1/agents": "select run,seen,stats,seen>now()-interval '6 seconds' and (stats->>'Running')::bool as active from agents order by seen desc limit 50", "/v1/events": "select body from evidence order by id desc limit 200", "/v1/incidents": "select * from incidents order by risk desc limit 200", "/v1/history": "select * from audit order by id desc limit 200"}[r.URL.Path]
		if sql == "" || r.Method != "GET" {
			http.NotFound(w, r)
			return
		}
		var b []byte
		if err := p.QueryRow(ctx, "select coalesce(json_agg(t),'[]') from ("+sql+") t").Scan(&b); err != nil {
			http.Error(w, "database unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(b)
	})
	return m
}
