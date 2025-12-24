package main

import (
	"context"
	"flag"
	"fmt"
	"goprobe/internal/load"
	"goprobe/internal/report"
	"goprobe/internal/stats"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Parse CLI flags
	url := flag.String("u", "", "Target URL")
	concurrency := flag.Int("c", 10, "Concurrency level")
	duration := flag.Duration("z", 10*time.Second, "Test duration (e.g. 10s, 1m)")
	method := flag.String("m", "GET", "HTTP Method")
	flag.Parse()

	if *url == "" {
		fmt.Println("Error: URL is required")
		flag.Usage()
		os.Exit(1)
	}

	fmt.Printf("Starting load test on %s with %d workers for %v...\n", *url, *concurrency, *duration)

	// Context for cancellation logic
	ctx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()

	// Capture interrupt signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nStopping early...")
		cancel()
	}()

	// Initialize components
	runner := load.NewRunner()
	collector := stats.NewCollector()

	task := load.Task{
		URL:         *url,
		Method:      *method,
		Concurrency: *concurrency,
		Duration:    *duration,
	}

	// Execution Loop
	startTime := time.Now()
	results := runner.Run(ctx, task)

	// Collect results
	for res := range results {
		collector.Add(res)
	}
	realDuration := time.Since(startTime)

	// Report
	summary := collector.Calculate(realDuration)
	report.PrintConsole(summary)
}
