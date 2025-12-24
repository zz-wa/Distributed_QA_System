package report

import (
	"fmt"
	"goprobe/internal/stats"
	"os"
	"text/tabwriter"
	"time"
)

// PrintConsole outputs the summary to stdout
func PrintConsole(s stats.Summary) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	
	fmt.Println("\n--- Test Summary ---")
	fmt.Fprintf(w, "Total Requests:\t%d\n", s.TotalRequests)
	fmt.Fprintf(w, "Success:\t%d\n", s.Success)
	fmt.Fprintf(w, "Failures:\t%d\n", s.Failures)
	fmt.Fprintf(w, "Total Data:\t%d bytes\n", s.TotalBytes)
	fmt.Fprintf(w, "Duration:\t%v\n", s.Duration)
	fmt.Fprintf(w, "Requests/Sec:\t%.2f\n", s.RPS)
	w.Flush()

	fmt.Println("\n--- Latency Distribution ---")
	fmt.Fprintf(w, "Min:\t%v\n", s.Min)
	fmt.Fprintf(w, "Mean:\t%v\n", s.Mean)
	fmt.Fprintf(w, "P50:\t%v\n", s.P50)
	fmt.Fprintf(w, "P90:\t%v\n", s.P90)
	fmt.Fprintf(w, "P95:\t%v\n", s.P95)
	fmt.Fprintf(w, "P99:\t%v\n", s.P99)
	fmt.Fprintf(w, "Max:\t%v\n", s.Max)
	w.Flush()
	fmt.Println("------------------------")
}
