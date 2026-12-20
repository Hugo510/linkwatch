package crawler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestDiscoverReturnsUniqueSameHostLinks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`
			<html><body>
				<a href="/about">About</a>
				<a href="/about#top">Duplicate</a>
				<a href="https://external.example/docs">External</a>
				<a href="mailto:hello@example.com">Email</a>
			</body></html>
		`))
	}))
	defer server.Close()

	links, err := (Crawler{}).Discover(context.Background(), server.URL+"/home")
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}

	want := []string{server.URL + "/about", server.URL + "/home"}
	if !reflect.DeepEqual(links, want) {
		t.Fatalf("Discover() = %#v, want %#v", links, want)
	}
}

func TestDiscoverRejectsNonHTTPURL(t *testing.T) {
	_, err := (Crawler{}).Discover(context.Background(), "ftp://example.com")
	if err == nil {
		t.Fatal("Discover() error = nil, want an error")
	}
}
