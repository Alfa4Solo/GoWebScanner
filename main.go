package main

import (
	"WebScanner/internal/fileio"
	"WebScanner/internal/scanner"
	"context"
	"fmt"
	"log"
	"time"
)

func main() {
	urls, err := fileio.ReadURLs("urls.txt")
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	scanner := scanner.NewScanner()
	results := scanner.ScanURLs(ctx, urls)

	for result := range results {
		if result.Error != nil {
			fmt.Printf("%s| ERROR:%v\n", result.URL, result.Error)
		} else {
			fmt.Printf("%s | Status: %d | Time: %v\n", result.URL, result.Status, result.Duration)
		}

	}
}
