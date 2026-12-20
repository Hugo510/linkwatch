package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckReturnsStatusCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	result := (Checker{}).Check(context.Background(), server.URL)

	if result.Err != nil {
		t.Fatalf("Check() error = %v", result.Err)
	}
	if result.StatusCode != http.StatusNoContent {
		t.Fatalf("Check() status = %d, want %d", result.StatusCode, http.StatusNoContent)
	}
}

func TestCheckRejectsInvalidURL(t *testing.T) {
	result := (Checker{}).Check(context.Background(), "not-a-url")

	if result.Err == nil {
		t.Fatal("Check() error = nil, want an error")
	}
}

func TestCheckAllPreservesInputOrder(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			time.Sleep(20 * time.Millisecond)
		}
		if r.URL.Path == "/missing" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	urls := []string{server.URL + "/slow", server.URL + "/missing", server.URL + "/ok"}
	results, err := (Checker{}).CheckAll(context.Background(), urls, 2)

	if err != nil {
		t.Fatalf("CheckAll() error = %v", err)
	}
	if len(results) != len(urls) {
		t.Fatalf("CheckAll() returned %d results, want %d", len(results), len(urls))
	}
	for index, result := range results {
		if result.URL != urls[index] {
			t.Errorf("result[%d].URL = %q, want %q", index, result.URL, urls[index])
		}
	}
	if results[1].StatusCode != http.StatusNotFound {
		t.Errorf("result[1].StatusCode = %d, want %d", results[1].StatusCode, http.StatusNotFound)
	}
}

func TestCheckAllRejectsInvalidWorkerCount(t *testing.T) {
	_, err := (Checker{}).CheckAll(context.Background(), []string{"https://example.com"}, 0)

	if err == nil {
		t.Fatal("CheckAll() error = nil, want an error")
	}
}
