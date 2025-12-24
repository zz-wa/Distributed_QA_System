package main

import (
	"flag"
	"fmt"
	"goprobe/internal/api"
	"goprobe/internal/dispatcher"
	"goprobe/internal/middleware"
	"goprobe/internal/storage"
	"log"
	"net/http"
)

func main() {
	port := flag.Int("p", 8080, "Port to listen on")
	flag.Parse()

	db := storage.New()
	dispatch := dispatcher.New(db)
	server := api.NewServer(dispatch, db)

	http.HandleFunc("/api/v1/task", middleware.Auth(server.HandleTask))
	http.HandleFunc("/api/v1/register", middleware.Auth(server.HandleRegister))
	http.HandleFunc("/api/v1/result", middleware.Auth(server.HandleResult))

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("Master Node starting on %s...\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
