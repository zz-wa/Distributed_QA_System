package main

import (
	"flag"
	"fmt"
	"goprobe/internal/api"
	"goprobe/internal/dispatcher"
	"log"
	"net/http"
)

func main() {
	port := flag.Int("p", 8080, "Port to listen on")
	flag.Parse()

	dispatch := dispatcher.New()
	server := api.NewServer(dispatch)

	http.HandleFunc("/api/v1/task", server.HandleTask)
	http.HandleFunc("/api/v1/register", server.HandleRegister)
	http.HandleFunc("/api/v1/result", server.HandleResult)

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("Master Node starting on %s...\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
