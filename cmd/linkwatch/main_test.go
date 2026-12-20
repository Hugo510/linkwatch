package main

import (
	"os"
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
