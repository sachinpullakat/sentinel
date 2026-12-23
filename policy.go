package main

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"net/http"
	"os"
)

func nextPolicy(ctx context.Context, p *pgxpool.Pool, current int64) (*Engine, int64, error) {
	var v int64
	var b string
	err := p.QueryRow(ctx, "select version,policy from policies where version>$1 order by version desc limit 1", current).Scan(&v, &b)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, current, nil
	}
	if err != nil {
		return nil, current, err
	}
	a, err := parse([]byte(b))
	return a, v, err
}
func policyAPI(ctx context.Context, p *pgxpool.Pool, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case "GET":
		var policy string
		err := p.QueryRow(ctx, "select policy from policies order by version desc limit 1").Scan(&policy)
		if errors.Is(err, pgx.ErrNoRows) {
			var b []byte
			b, err = os.ReadFile("rules.yaml")
			policy = string(b)
		}
		if err != nil {
			http.Error(w, "policy unavailable", 503)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, policy)
	case "POST":
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16384))
		if err != nil {
			http.Error(w, "policy too large", 413)
			return
		}
		if _, err = parse(raw); err != nil {
			http.Error(w, "invalid rules", 400)
			return
		}
		if r.URL.Path == "/v1/policy" {
			if _, err = p.Exec(ctx, "insert into policies(policy) values($1)", string(raw)); err != nil {
				http.Error(w, "update failed", 503)
				return
			}
		}
		w.WriteHeader(204)
	default:
		http.Error(w, "unsupported", 405)
	}
}
