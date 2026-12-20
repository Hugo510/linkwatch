package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/Hugo510/linkwatch/internal/checker"
)

func main() {
	timeout := flag.Duration("timeout", 5*time.Second, "maximum time allowed per request")
	workers := flag.Int("workers", 4, "maximum number of concurrent requests")
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: linkwatch [--timeout=5s] URL [URL ...]")
		os.Exit(2)
	}

	client := &http.Client{Timeout: *timeout}
	urlChecker := checker.Checker{Client: client}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	results, err := urlChecker.CheckAll(ctx, flag.Args(), *workers)
	if err != nil && ctx.Err() != context.Canceled {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if ctx.Err() == context.Canceled {
		fmt.Fprintln(os.Stderr, "interrupted")
		os.Exit(130)
	}

	hadError := false
	for _, result := range results {
		if result.Err != nil {
			fmt.Printf("FAIL  %s (%v)\n", result.URL, result.Err)
			hadError = true
			continue
		}

		state := "OK"
		if result.StatusCode >= http.StatusBadRequest {
			state = "FAIL"
			hadError = true
		}
		fmt.Printf("%-5s %d %s (%s)\n", state, result.StatusCode, result.URL, result.Duration.Round(time.Millisecond))
	}

	if hadError {
		os.Exit(1)
	}
}
