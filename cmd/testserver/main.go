package main

import (
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	port := flag.Int("p", 8080, "Port to listen on")
	flag.Parse()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Simulate latency
		ms := rand.Intn(100) + 10
		time.Sleep(time.Duration(ms) * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Slept for %dms", ms)
	})

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("Test server listening on %s\n", addr)
	http.ListenAndServe(addr, nil)
}
