package main

import (
	"testing"
)

func TestExtractPageData(t *testing.T) {
	//
	//It returns a struct with fields: URL, H1, FirstParagraph, OutgoingLinks, ImageURLs
	tests := []struct {
		name      string
		inputHtml string
		pageURL   string
		expected  PageData
	}{
		{
			name:      "basic test",
			inputHtml: `<html><body><h1>Title</h1><p>First paragraph.</p><a href="https://example.com/link1">Link1</a><a href="/link2">Link2</a><img src="https://example.com/image1.jpg"/><img src="/image2.jpg"/></body></html>`,
			pageURL:   "https://example.com",
			expected: PageData{
				URL:            "https://example.com",
				H1:             "Title",
				FirstParagraph: "First paragraph.",
				OutgoingLinks:  []string{"https://example.com/link1", "https://example.com/link2"},
				ImageURLs:      []string{"https://example.com/image1.jpg", "https://example.com/image2.jpg"},
			},
		},
		{
			name:      "no h1 and p",
			inputHtml: `<html><body><a href="https://example.com/link1">Link1</a><img src="https://example.com/image1.jpg"/></body></html>`,
			pageURL:   "https://example.com",
			expected: PageData{
				URL:            "https://example.com",
				H1:             "",
				FirstParagraph: "",
				OutgoingLinks:  []string{"https://example.com/link1"},
				ImageURLs:      []string{"https://example.com/image1.jpg"},
			},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractPageData(tc.inputHtml, tc.pageURL)
			if actual.URL != tc.expected.URL ||
				actual.H1 != tc.expected.H1 ||
				actual.FirstParagraph != tc.expected.FirstParagraph ||
				len(actual.OutgoingLinks) != len(tc.expected.OutgoingLinks) ||
				len(actual.ImageURLs) != len(tc.expected.ImageURLs) {
				t.Errorf("Test %d (%s) failed: expected %+v, got %+v", i, tc.name, tc.expected, actual)
				return
			}
			for j, link := range actual.OutgoingLinks {
				if link != tc.expected.OutgoingLinks[j] {
					t.Errorf("Test %d (%s) failed at OutgoingLinks[%d]: expected %s, got %s", i, tc.name, j, tc.expected.OutgoingLinks[j], link)
				}
			}
			for j, img := range actual.ImageURLs {
				if img != tc.expected.ImageURLs[j] {
					t.Errorf("Test %d (%s) failed at ImageURLs[%d]: expected %s, got %s", i, tc.name, j, tc.expected.ImageURLs[j], img)
				}
			}
		})
	}
}
