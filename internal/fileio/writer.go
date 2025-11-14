package fileio

import (
	"WebScanner/pkg/types"
	"fmt"
)

func ProcessResults(results <-chan types.Result) types.Stats {
	stats := types.Stats{}

	for result := range results {
		stats.Total++
		if result.Error != nil {
			stats.Failed++
			fmt.Printf("%s | Status: %d | Error: %v\n", result.URL, result.Status, result.Error)
		} else {
			stats.Success++
			fmt.Printf("%s | Status: %d | Duration: %v\n", result.URL, result.Status, result.Duration)
		}
	}

	return stats
}
