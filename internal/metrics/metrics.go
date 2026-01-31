package metrics

import (
	"sync/atomic"
)

var (
	ActiveRequests int64
	TotalRequests  int64
	TotalErrors    int64
	BytesStreamed  int64
)

func IncActive()           { atomic.AddInt64(&ActiveRequests, 1) }
func DecActive()           { atomic.AddInt64(&ActiveRequests, -1) }
func IncTotal()            { atomic.AddInt64(&TotalRequests, 1) }
func IncErrors()           { atomic.AddInt64(&TotalErrors, 1) }
func AddBytes(n int64)     { atomic.AddInt64(&BytesStreamed, n) }

type Stats struct {
	ActiveRequests int64 `json:"active_requests"`
	TotalRequests  int64 `json:"total_requests"`
	TotalErrors    int64 `json:"total_errors"`
	BytesStreamed  int64 `json:"bytes_streamed"`
}

func Snapshot() Stats {
	return Stats{
		ActiveRequests: atomic.LoadInt64(&ActiveRequests),
		TotalRequests:  atomic.LoadInt64(&TotalRequests),
		TotalErrors:    atomic.LoadInt64(&TotalErrors),
		BytesStreamed:  atomic.LoadInt64(&BytesStreamed),
	}
}
