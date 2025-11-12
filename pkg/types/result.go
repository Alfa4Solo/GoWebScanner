package types

import "time"

type Result struct {
	URL      string
	Status   int
	Error    error
	Duration time.Duration
}
