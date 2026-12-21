package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadURLsSkipsBlankLinesAndComments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "urls.txt")
	content := "https://example.com\n\n# internal links\n  https://go.dev  \n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	urls, err := loadURLs(path, []string{"https://github.com"})
	if err != nil {
		t.Fatalf("loadURLs() error = %v", err)
	}

	want := []string{"https://github.com", "https://example.com", "https://go.dev"}
	if !reflect.DeepEqual(urls, want) {
		t.Fatalf("loadURLs() = %#v, want %#v", urls, want)
	}
}

func TestValidFormat(t *testing.T) {
	for _, format := range []string{"text", "json", "csv"} {
		if !validFormat(format) {
			t.Errorf("validFormat(%q) = false, want true", format)
		}
	}
	if validFormat("yaml") {
		t.Error("validFormat(\"yaml\") = true, want false")
	}
}

func TestCLIIntegrationCrawlsLocalPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = w.Write([]byte(`<a href="/health">health</a>`))
	}))
	defer server.Close()

	command := exec.Command("go", "run", ".", "--crawl", server.URL, "--format=json", "--workers=2")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("CLI error = %v\noutput:\n%s", err, output)
	}

	var results []struct {
		URL string `json:"url"`
		OK  bool   `json:"ok"`
	}
	if err := json.Unmarshal(output, &results); err != nil {
		t.Fatalf("parse CLI JSON: %v\noutput:\n%s", err, output)
	}
	if len(results) != 2 {
		t.Fatalf("CLI returned %d results, want 2", len(results))
	}
	for _, result := range results {
		if !result.OK {
			t.Errorf("CLI result for %s is not OK", result.URL)
		}
	}
}
