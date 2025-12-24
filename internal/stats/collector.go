package stats

import (
	"goprobe/internal/load"
	"math"
	"sort"
	"time"
)

// Summary holds the final report of the load test
type Summary struct {
	TotalRequests int64
	Success       int64
	Failures      int64
	TotalBytes    int64
	Duration      time.Duration
	RPS           float64
	
	// Latency percentiles
	P50  time.Duration
	P90  time.Duration
	P95  time.Duration
	P99  time.Duration
	Max  time.Duration
	Min  time.Duration
	Mean time.Duration
}

// Collector aggregates results from the workers
type Collector struct {
	results []load.Result
}

// NewCollector creates a new statistics collector
func NewCollector() *Collector {
	return &Collector{
		results: make([]load.Result, 0),
	}
}

// Add appends a new result to the collector
func (c *Collector) Add(r load.Result) {
	c.results = append(c.results, r)
}

// Calculate computes the final summary from collected results
func (c *Collector) Calculate(totalDuration time.Duration) Summary {
	if len(c.results) == 0 {
		return Summary{}
	}

	var totalSuccess, totalFailures, totalBytes int64
	var totalDurationSum time.Duration
	var latencies []time.Duration
	var minLatency, maxLatency time.Duration = -1, 0

	for _, r := range c.results {
		if r.Error != nil || r.StatusCode >= 400 {
			totalFailures++
		} else {
			totalSuccess++
		}
		totalBytes += r.Bytes
		totalDurationSum += r.Duration
		latencies = append(latencies, r.Duration)
		
		if r.Duration > maxLatency {
			maxLatency = r.Duration
		}
		if minLatency == -1 || r.Duration < minLatency {
			minLatency = r.Duration
		}
	}

	// Calculate RPS
	rps := float64(len(c.results)) / totalDuration.Seconds()

	// Calculate Percentiles
	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	s := Summary{
		TotalRequests: int64(len(c.results)),
		Success:       totalSuccess,
		Failures:      totalFailures,
		TotalBytes:    totalBytes,
		Duration:      totalDuration,
		RPS:           rps,
		Min:           minLatency,
		Max:           maxLatency,
		Mean:          time.Duration(int64(totalDurationSum) / int64(len(c.results))),
	}

	if len(latencies) > 0 {
		s.P50 = latencies[int(math.Ceil(float64(len(latencies))*0.50))-1]
		s.P90 = latencies[int(math.Ceil(float64(len(latencies))*0.90))-1]
		s.P95 = latencies[int(math.Ceil(float64(len(latencies))*0.95))-1]
		s.P99 = latencies[int(math.Ceil(float64(len(latencies))*0.99))-1]
	}

	return s
}
