package checker

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Result contains the outcome of checking one URL.
type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

// Checker checks URLs using an HTTP client.
type Checker struct {
	Client *http.Client
}

// CheckAll checks URLs with a bounded number of concurrent workers.
// Results keep the same order as the input URLs.
func (c Checker) CheckAll(ctx context.Context, urls []string, workers int) ([]Result, error) {
	if workers < 1 {
		return nil, fmt.Errorf("workers must be at least 1")
	}

	results := make([]Result, len(urls))
	jobs := make(chan int)
	var group sync.WaitGroup
	if workers > len(urls) {
		workers = len(urls)
	}

	for range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case index, ok := <-jobs:
					if !ok {
						return
					}
					results[index] = c.Check(ctx, urls[index])
				}
			}
		}()
	}

	for index := range urls {
		select {
		case <-ctx.Done():
			close(jobs)
			group.Wait()
			return results, ctx.Err()
		case jobs <- index:
		}
	}
	close(jobs)
	group.Wait()

	if err := ctx.Err(); err != nil {
		return results, err
	}
	return results, nil
}

// Check performs a GET request and records its status and duration.
func (c Checker) Check(ctx context.Context, rawURL string) Result {
	started := time.Now()
	result := Result{URL: rawURL}

	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		result.Duration = time.Since(started)
		result.Err = fmt.Errorf("invalid URL %q", rawURL)
		return result
	}

	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		result.Duration = time.Since(started)
		result.Err = err
		return result
	}

	response, err := client.Do(req)
	if err != nil {
		result.Duration = time.Since(started)
		result.Err = err
		return result
	}
	defer response.Body.Close()

	result.StatusCode = response.StatusCode
	result.Duration = time.Since(started)
	return result
}
