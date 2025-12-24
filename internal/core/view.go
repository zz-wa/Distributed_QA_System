package core

// TaskSummaryView combines Task and Result for the dashboard
type TaskSummaryView struct {
	ID          string  `json:"id"`
	URL         string  `json:"url"`
	Concurrency int     `json:"concurrency"`
	Status      string  `json:"status"`
	RPS         float64 `json:"rps,omitempty"`
	P99         string  `json:"p99,omitempty"`
}
