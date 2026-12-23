package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

var drops atomic.Uint64

func enqueue(q chan<- Event, e Event) {
	select {
	case q <- e:
	default:
		drops.Add(1)
	}
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if len(os.Args) > 1 && os.Args[1] == "doctor" {
		if err := doctor(); err != nil {
			log.Fatal(err)
		}
		log.Print("BTF raw_tp ringbuf supported")
		return
	}
	b, err := os.ReadFile("rules.yaml")
	if err != nil {
		log.Fatal(err)
	}
	a, err := parse(b)
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "check":
			client := http.Client{Timeout: 2 * time.Second}
			res, err := client.Get("http://127.0.0.1:8080/")
			if err != nil {
				log.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != 200 {
				log.Fatal("API unavailable")
			}
			return
		case "agent":
			if err := agent(ctx, a); err != nil {
				log.Fatal(err)
			}
			return
		case "validate":
			log.Print("valid")
			return
		case "serve":
			if err := serve(ctx); err != nil {
				log.Fatal(err)
			}
			return
		case "replay":
			if err := replay(ctx, a); err != nil {
				log.Fatal(err)
			}
			return
		default:
			log.Fatal("expected doctor, validate, serve or replay")
		}
	}
	q := make(chan Event, 1024)
	done := make(chan error, 1)
	go func() { done <- sensor(ctx, q); close(q) }()
	for e := range q {
		if err := json.NewEncoder(os.Stdout).Encode(a.Apply(e)); err != nil {
			cancel()
		}
	}
	if err := <-done; err != nil {
		log.Fatal(err)
	}
}
