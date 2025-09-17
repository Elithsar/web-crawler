package main

import (
	"net/url"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name     string
		inputUrl string
		expected string
	}{
		{name: "remove scheme", inputUrl: "https://blog.boot.dev/path", expected: "blog.boot.dev/path"},
		{name: "remove scheme", inputUrl: "http://blog.boot.dev/path/", expected: "blog.boot.dev/path"},
		{name: "remove end path", inputUrl: "https://blog.boot.dev/path/", expected: "blog.boot.dev/path"},
		{name: "remove end path", inputUrl: "http://blog.boot.dev/path", expected: "blog.boot.dev/path"},
		{name: "URL with Path", inputUrl: "https://Example.com/Path/To/Page", expected: "example.com/path/to/page"},
		{name: "URL with Query", inputUrl: "https://Example.com/Path?Query=Value", expected: "example.com/path?query=value"},
		{name: "URL with Fragment", inputUrl: "https://Example.com/Path#Section", expected: "example.com/path#section"},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputUrl)
			if err != nil {
				t.Fatalf("Test %d (%s) failed: unexpected error: %v", i, tc.name, err)
				return
			}
			if actual != tc.expected {
				t.Errorf("Test %d (%s) failed: expected %q, got %q", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetH1FromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHtml string
		expected  string
	}{
		{name: "simple h1", inputHtml: "<html><body><h1>Hello World</h1></body></html>", expected: "Hello World"},
		{name: "no h1", inputHtml: "<html><body><p>No H1 here</p></body></html>", expected: ""},
		{name: "multiple h1", inputHtml: "<html><body><h1>First H1</h1><h1>Second H1</h1></body></html>", expected: "First H1"},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getH1FromHTML(tc.inputHtml)
			if actual != tc.expected {
				t.Errorf("Test %d (%s) failed: expected %s, got %s", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHtml string
		expected  string
	}{
		{name: "simple p", inputHtml: "<html><body><p>This is a paragraph.</p></body></html>", expected: "This is a paragraph."},
		{name: "no p", inputHtml: "<html><body><h1>No paragraph here</h1></body></html>", expected: ""},
		{name: "multiple p", inputHtml: "<html><body><p>First paragraph.</p><p>Second paragraph.</p></body></html>", expected: "First paragraph."},
		{name: "focus main p", inputHtml: "<html><body><header>Header content</header><p>test</p><main><p>Main paragraph.</p></main><p>test</p><footer>Footer content</footer></body></html>", expected: "Main paragraph."},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.inputHtml)
			if actual != tc.expected {
				t.Errorf("Test %d (%s) failed: expected %s, got %s", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetURLsFromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHtml string
		baseUrl   string
		expected  []string
	}{
		{
			name:      "absolute and relative URLs",
			inputHtml: `<html><body><a href="https://example.com/absolute">Absolute</a><a href="/relative">Relative</a></body></html>`,
			baseUrl:   "https://example.com",
			expected:  []string{"https://example.com/absolute", "https://example.com/relative"},
		},
		{
			name:      "multiple links",
			inputHtml: `<html><body><a href="https://example.com/1">Link 1</a><a href="https://example.com/2">Link 2</a></body></html>`,
			baseUrl:   "https://example.com",
			expected:  []string{"https://example.com/1", "https://example.com/2"},
		},
		{
			name:      "no links",
			inputHtml: `<html><body><p>No links here</p></body></html>`,
			baseUrl:   "https://example.com",
			expected:  []string{},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			base, err := url.Parse(tc.baseUrl)
			if err != nil {
				t.Fatalf("Test %d (%s) failed: invalid baseUrl: %v", i, tc.name, err)
				return
			}
			actual, err := getURLsFromHTML(tc.inputHtml, base)
			if len(actual) != len(tc.expected) {
				t.Errorf("Test %d (%s) failed: expected %d URLs, got %d", i, tc.name, len(tc.expected), len(actual))
				return
			}
			for j, url := range actual {
				if url != tc.expected[j] {
					t.Errorf("Test %d (%s) failed at URL %d: expected %s, got %s", i, tc.name, j, tc.expected[j], url)
				}
			}
		})
	}
}

func TestGetImagesFromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHtml string
		baseUrl   string
		expected  []string
	}{
		{
			name:      "absolute and relative image URLs",
			inputHtml: `<html><body><img src="https://example.com/image1.jpg"/><img src="/image2.png"/></body></html>`,
			baseUrl:   "https://example.com",
			expected:  []string{"https://example.com/image1.jpg", "https://example.com/image2.png"},
		},
		{
			name:      "multiple images",
			inputHtml: `<html><body><img src="https://example.com/img1.jpg"/><img src="https://example.com/img2.jpg"/></body></html>`,
			baseUrl:   "https://example.com",
			expected:  []string{"https://example.com/img1.jpg", "https://example.com/img2.jpg"},
		},
		{
			name:      "no images",
			inputHtml: `<html><body><p>No images here</p></body></html>`,
			baseUrl:   "https://example.com",
			expected:  []string{},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			base, err := url.Parse(tc.baseUrl)
			if err != nil {
				t.Fatalf("Test %d (%s) failed: invalid baseUrl: %v", i, tc.name, err)
				return
			}
			actual, err := getImagesFromHTML(tc.inputHtml, base)
			if tc.name == "invalid link" {
				if err == nil {
					t.Errorf("Test %d (%s) failed: expected error for invalid link, got nil", i, tc.name)
				}
				return
			} else if err != nil {
				t.Errorf("Test %d (%s) failed: unexpected error: %v", i, tc.name, err)
				return
			}
			if len(actual) != len(tc.expected) {
				t.Errorf("Test %d (%s) failed: expected %d URLs, got %d", i, tc.name, len(tc.expected), len(actual))
				return
			}
			for j, url := range actual {
				if url != tc.expected[j] {
					t.Errorf("Test %d (%s) failed at URL %d: expected %s, got %s", i, tc.name, j, tc.expected[j], url)
				}
			}
		})
	}
}
