package main

import (
	"net/url"
	"path"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func normalizeURL(inputUrl string) (string, error) {
	parsedUrl, err := url.Parse(inputUrl)
	if err != nil {
		return "", err
	}

	// Remove scheme
	parsedUrl.Scheme = ""

	// Normalize host to lowercase
	parsedUrl.Host = strings.ToLower(parsedUrl.Host)

	// Normalize path to lowercase and remove trailing slash
	parsedUrl.Path = strings.ToLower(strings.TrimRight(parsedUrl.Path, "/"))

	// Normalize query to lowercase
	parsedUrl.RawQuery = strings.ToLower(parsedUrl.RawQuery)

	// Normalize fragment to lowercase
	parsedUrl.Fragment = strings.ToLower(parsedUrl.Fragment)

	// Reconstruct the URL without the scheme
	normalizedUrl := path.Join(parsedUrl.Host, parsedUrl.Path)
	if parsedUrl.RawQuery != "" {
		normalizedUrl += "?" + parsedUrl.RawQuery
	}
	if parsedUrl.Fragment != "" {
		normalizedUrl += "#" + parsedUrl.Fragment
	}

	return normalizedUrl, nil
}

func getH1FromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	h1 := doc.Find("h1").First()
	return strings.TrimSpace(h1.Text())
}

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	main := doc.Find("main").First()
	if main.Length() > 0 {
		p := main.Find("p").First()
		return strings.TrimSpace(p.Text())
	}
	p := doc.Find("p").First()
	return strings.TrimSpace(p.Text())
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}

	var urls []string
	var parseErr error
	doc.Find("a[href]").EachWithBreak(func(i int, s *goquery.Selection) bool {
		href, exists := s.Attr("href")
		if !exists {
			return true
		}
		u, err := baseURL.Parse(href)
		if err != nil {
			parseErr = err
			return false // break on first error
		}
		urls = append(urls, u.String())
		return true
	})
	if parseErr != nil {
		return nil, parseErr
	}
	return urls, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}

	var images []string
	var parseErr error
	doc.Find("img[src]").EachWithBreak(func(i int, s *goquery.Selection) bool {
		src, exists := s.Attr("src")
		if !exists {
			return true
		}
		u, err := baseURL.Parse(src)
		if err != nil {
			parseErr = err
			return false // break on first error
		}
		images = append(images, u.String())
		return true
	})
	if parseErr != nil {
		return nil, parseErr
	}
	return images, nil
}
