package crawler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"golang.org/x/net/html"
)

const defaultMaxBodyBytes = 5 << 20

// Crawler discovers same-host HTTP links from an HTML page.
type Crawler struct {
	Client       *http.Client
	MaxBodyBytes int64
}

// Discover fetches rootURL and returns the root plus its unique same-host links.
func (c Crawler) Discover(ctx context.Context, rootURL string) ([]string, error) {
	root, err := url.ParseRequestURI(rootURL)
	if err != nil || root.Scheme == "" || root.Host == "" {
		return nil, fmt.Errorf("invalid crawl URL %q", rootURL)
	}
	if root.Scheme != "http" && root.Scheme != "https" {
		return nil, fmt.Errorf("crawl URL must use http or https")
	}

	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, root.String(), nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("crawl root returned HTTP %d", response.StatusCode)
	}

	maxBodyBytes := c.MaxBodyBytes
	if maxBodyBytes <= 0 {
		maxBodyBytes = defaultMaxBodyBytes
	}
	document, err := html.Parse(io.LimitReader(response.Body, maxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("parse HTML: %w", err)
	}

	links := map[string]struct{}{root.String(): {}}
	collectLinks(document, root, links)
	result := make([]string, 0, len(links))
	for link := range links {
		result = append(result, link)
	}
	sort.Strings(result)
	return result, nil
}

func collectLinks(node *html.Node, root *url.URL, links map[string]struct{}) {
	if node.Type == html.ElementNode && strings.EqualFold(node.Data, "a") {
		for _, attribute := range node.Attr {
			if attribute.Key != "href" {
				continue
			}
			if link, ok := normalizeLink(root, attribute.Val); ok {
				links[link] = struct{}{}
			}
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		collectLinks(child, root, links)
	}
}

func normalizeLink(root *url.URL, rawLink string) (string, bool) {
	link, err := url.Parse(strings.TrimSpace(rawLink))
	if err != nil || link.IsAbs() && link.Scheme != "http" && link.Scheme != "https" {
		return "", false
	}
	resolved := root.ResolveReference(link)
	if (resolved.Scheme != "http" && resolved.Scheme != "https") || resolved.Host != root.Host {
		return "", false
	}
	resolved.Fragment = ""
	return resolved.String(), true
}
