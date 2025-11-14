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
	stats := fileio.ProcessResults(results)
	fmt.Printf("Total Attemts count: %d, Failed Connections: %d,Succesed: %d\n", stats.Total, stats.Failed, stats.Success)
}
