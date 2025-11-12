package scanner

import (
	"WebScanner/pkg/types"
	"context"
	"net/http"
	"sync"
	"time"
)

type Scanner struct {
	MaxConcurrent int
	Timeout       time.Duration
	Client        *http.Client
}

func NewScanner() *Scanner {
	return &Scanner{
		MaxConcurrent: 10,
		Timeout:       10 * time.Second,
		Client: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxConnsPerHost:     10,
				IdleConnTimeout:     90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second,
				DisableKeepAlives:   false,
				ForceAttemptHTTP2:   true,
			}},
	}
}

func (s *Scanner) ScanURLs(ctx context.Context, urls []string) <-chan types.Result {
	results := make(chan types.Result, len(urls))
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, s.MaxConcurrent)
	for _, url := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			result := s.checkURL(ctx, u)
			results <- result
		}(url)
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func (s *Scanner) checkURL(ctx context.Context, url string) types.Result {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "WebScanner/1.0")
	start := time.Now()
	resp, err := s.Client.Do(req)
	duration := time.Since(start)
	if err != nil {
		return types.Result{URL: url, Status: 0, Error: err, Duration: 0}
	}
	defer resp.Body.Close()
	return types.Result{URL: url, Status: resp.StatusCode, Error: nil, Duration: duration}
}
