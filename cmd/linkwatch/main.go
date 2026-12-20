package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/Hugo510/linkwatch/internal/checker"
	"github.com/Hugo510/linkwatch/internal/crawler"
)

func main() {
	timeout := flag.Duration("timeout", 5*time.Second, "maximum time allowed per request")
	workers := flag.Int("workers", 4, "maximum number of concurrent requests")
	inputPath := flag.String("input", "", "file with one URL per line")
	format := flag.String("format", "text", "output format: text, json, or csv")
	crawlURL := flag.String("crawl", "", "HTML page from which to discover same-host links")
	flag.Parse()

	urls, err := loadURLs(*inputPath, flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if len(urls) == 0 && *crawlURL == "" {
		fmt.Fprintln(os.Stderr, "usage: linkwatch [--input=urls.txt] URL [URL ...]")
		os.Exit(2)
	}
	if !validFormat(*format) {
		fmt.Fprintln(os.Stderr, "format must be one of: text, json, csv")
		os.Exit(2)
	}

	client := &http.Client{Timeout: *timeout}
	urlChecker := checker.Checker{Client: client}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *crawlURL != "" {
		discovered, discoverErr := (crawler.Crawler{Client: client}).Discover(ctx, *crawlURL)
		if discoverErr != nil {
			fmt.Fprintln(os.Stderr, discoverErr)
			os.Exit(2)
		}
		urls = append(urls, discovered...)
	}

	results, err := urlChecker.CheckAll(ctx, urls, *workers)
	if err != nil && ctx.Err() != context.Canceled {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if ctx.Err() == context.Canceled {
		fmt.Fprintln(os.Stderr, "interrupted")
		os.Exit(130)
	}

	if err := writeResults(os.Stdout, results, *format); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if hasFailures(results) {
		os.Exit(1)
	}
}

func loadURLs(inputPath string, arguments []string) ([]string, error) {
	urls := append([]string(nil), arguments...)
	if inputPath == "" {
		return urls, nil
	}

	file, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("open input file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read input file: %w", err)
	}
	return urls, nil
}

func validFormat(format string) bool {
	return format == "text" || format == "json" || format == "csv"
}

func hasFailures(results []checker.Result) bool {
	for _, result := range results {
		if result.Err != nil || result.StatusCode >= http.StatusBadRequest {
			return true
		}
	}
	return false
}

func writeResults(output *os.File, results []checker.Result, format string) error {
	switch format {
	case "text":
		for _, result := range results {
			if result.Err != nil {
				fmt.Fprintf(output, "FAIL  %s (%v)\n", result.URL, result.Err)
				continue
			}
			state := "OK"
			if result.StatusCode >= http.StatusBadRequest {
				state = "FAIL"
			}
			fmt.Fprintf(output, "%-5s %d %s (%s)\n", state, result.StatusCode, result.URL, result.Duration.Round(time.Millisecond))
		}
		return nil
	case "json":
		return json.NewEncoder(output).Encode(serializableResults(results))
	case "csv":
		writer := csv.NewWriter(output)
		if err := writer.Write([]string{"url", "status_code", "duration_ms", "ok", "error"}); err != nil {
			return err
		}
		for _, result := range results {
			errorMessage := ""
			if result.Err != nil {
				errorMessage = result.Err.Error()
			}
			if err := writer.Write([]string{
				result.URL,
				fmt.Sprintf("%d", result.StatusCode),
				fmt.Sprintf("%d", result.Duration.Milliseconds()),
				fmt.Sprintf("%t", result.Err == nil && result.StatusCode < http.StatusBadRequest),
				errorMessage,
			}); err != nil {
				return err
			}
		}
		writer.Flush()
		return writer.Error()
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

type outputResult struct {
	URL        string `json:"url"`
	StatusCode int    `json:"status_code"`
	DurationMS int64  `json:"duration_ms"`
	OK         bool   `json:"ok"`
	Error      string `json:"error,omitempty"`
}

func serializableResults(results []checker.Result) []outputResult {
	output := make([]outputResult, 0, len(results))
	for _, result := range results {
		item := outputResult{
			URL:        result.URL,
			StatusCode: result.StatusCode,
			DurationMS: result.Duration.Milliseconds(),
			OK:         result.Err == nil && result.StatusCode < http.StatusBadRequest,
		}
		if result.Err != nil {
			item.Error = result.Err.Error()
		}
		output = append(output, item)
	}
	return output
}
