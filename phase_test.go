package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLabels(t *testing.T) {
	raw, err := os.ReadFile("scripts/labels.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name  string
		Kinds []string
		Want  int
	}
	if err = json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		a := setup(t)
		n := 0
		for i, k := range c.Kinds {
			e := Event{Kind: k, Comm: "sentinel-lab", NS: uint64(i + 1), PID: 8, Start: 1}
			if k == "normal" {
				e.Kind = "exec"
				e.Comm = "true"
			}
			n += len(a.Apply(e).Alerts)
		}
		t.Log(c.Name, c.Want, n)
		if n != c.Want {
			t.Error(c.Name)
		}
	}
}
func TestLineage(t *testing.T) {
	a, err := parse([]byte("- {id: child, kind: fork, knownparent: true, severity: 10, window: 1, count: 1}"))
	if err != nil {
		t.Fatal(err)
	}
	child := Event{Kind: "fork", Parent: 5, ParentStart: 3, Start: 10, PID: 6, NS: 10}
	if len(a.Apply(child).Alerts) != 0 {
		t.Fatal("unknown")
	}
	parent := Event{Kind: "exec", PID: 5, Start: 3, NS: 3}
	a.Apply(parent)
	child.PID++
	f := a.Apply(child)
	if len(f.Alerts) != 1 || f.Group != parent.Key() || f.Ancestors[0] != parent.Key() {
		t.Fatal(f)
	}
	child.NS--
	if len(a.Apply(child).Alerts) != 0 {
		t.Fatal("late")
	}
	parent.NS = 301e9
	if a.Apply(parent).Risk != 0 {
		t.Fatal("expired")
	}
	child.ParentStart++
	if len(a.Apply(child).Alerts) > 0 {
		t.Fatal("reused")
	}
}
func TestConfig(t *testing.T) {
	for _, key := range []string{"BATCH", "QUEUE"} {
		t.Setenv(key, "-1")
		if agent(context.Background(), setup(t)) == nil {
			t.Fatal(key)
		}
		t.Setenv(key, "")
	}
	t.Setenv("DATABASE_URL", "")
	if agent(context.Background(), setup(t)) == nil {
		t.Fatal("db")
	}
	for i := 1; i <= 8; i++ {
		b := sample()
		b[48] = byte(i)
		_, err := decode(b)
		if (err == nil) != (i <= 7) {
			t.Fatal(i)
		}
	}
}
func FuzzPolicy(f *testing.F) {
	f.Add([]byte("[]"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) < 1024 {
			parse(b)
		}
	})
}
func TestLabDB(t *testing.T) {
	path := t.TempDir()
	os.Chmod(path, 0700)
	t.Setenv("SPOOL_DIR", path)
	if os.Getenv("SENTINEL_TEST_DB") != "isolated" {
		t.Skip("requires disposable postgres")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	p, err := db(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	old := os.Stdin
	defer func() { os.Stdin = old }()
	os.Stdin, err = os.Open("evidence/kernel.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Stdin.Close()
	if err = replay(ctx, setup(t)); err != nil {
		t.Fatal(err)
	}
	read, admin := strings.Repeat("r", 32), strings.Repeat("a", 32)
	m := api(p, read, admin)
	request := func(method, path, token, body string, code int) string {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	request("GET", "/", "", "", 200)
	request("GET", "/v1/events", "", "", 403)
	request("GET", "/v1/no", read, "", 404)
	var cases []struct {
		ID   string
		Risk int
	}
	if json.Unmarshal([]byte(request("GET", "/v1/incidents", read, "", 200)), &cases) != nil || len(cases) != 1 || cases[0].Risk != 100 {
		t.Fatal(cases)
	}
	body := "{\"id\":\"" + cases[0].ID + "\",\"status\":\"RESOLVED\",\"note\":\"test\"}"
	for _, c := range []struct {
		token, data string
		code        int
	}{{read, body, 403}, {admin, "{}", 400}, {admin, strings.Replace(body, "RESOLVED", "BAD", 1), 400}, {admin, body, 204}, {admin, strings.Replace(body, cases[0].ID, "missing", 1), 409}} {
		request("POST", "/v1/status", c.token, c.data, c.code)
	}
	if !strings.Contains(request("GET", "/v1/history", read, "", 200), "RESOLVED") {
		t.Fatal("audit")
	}
	b, _ := json.Marshal([]Live{{Finding: Finding{Group: "unit", Alerts: []Rule{{ID: "test"}}, Risk: 55}, EventKey: "one"}})
	for range 2 {
		if _, err = p.Exec(ctx, insertLive, b); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if p.QueryRow(ctx, "select count(*) from evidence where event_key='one'").Scan(&count) != nil || count != 1 {
		t.Fatal("duplicate")
	}
	t.Setenv("BATCH", "2")
	if err := ingest(ctx, setup(t), func(_ context.Context, q chan<- Event) error {
		for i := 1; i <= 3; i++ {
			q <- Event{PID: 4, Start: 2, NS: uint64(i), Kind: "open_write", Source: "synthetic"}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(request("GET", "/v1/agents", read, "", 200), "\"Committed\": 3") {
		t.Fatal("flush not reported")
	}
	if p.QueryRow(ctx, "select count(*) from evidence where body->>'Source'='synthetic'").Scan(&count) != nil || count != 3 {
		t.Fatal("tail batch lost")
	}
	raw := request("GET", "/v1/policy", read, "", 200)
	request("POST", "/v1/policy", read, raw, 403)
	request("POST", "/v1/policy", admin, "[]", 400)
	request("POST", "/v1/policy/validate", admin, raw, 204)
	request("POST", "/v1/policy", admin, raw, 204)
	next, v, err := nextPolicy(ctx, p, 0)
	if err != nil || next == nil || v == 0 {
		t.Fatal("policy update")
	}
	if unchanged, _, err := nextPolicy(ctx, p, v); err != nil || unchanged != nil {
		t.Fatal("policy churn")
	}
	srv := httptest.NewServer(m)
	defer srv.Close()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/v1/stream", nil)
	req.Header.Set("Authorization", "Bearer "+read)
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	prefix := make([]byte, 6)
	_, err = io.ReadFull(res.Body, prefix)
	res.Body.Close()
	if err != nil || string(prefix) != "data: " {
		t.Fatal(err)
	}
}
