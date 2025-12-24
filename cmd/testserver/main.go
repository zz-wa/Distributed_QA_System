package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Simulate latency
		ms := rand.Intn(100) + 10
		time.Sleep(time.Duration(ms) * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Slept for %dms", ms)
	})

	fmt.Println("Test server listening on :8080")
	http.ListenAndServe(":8080", nil)
}
