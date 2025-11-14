package types

import "time"

type Stats struct {
	Total     int
	Success   int
	Failed    int
	TotalTime time.Duration
}
