package main

import (
	"net/url"
)

type PageData struct {
	URL            string
	H1             string
	FirstParagraph string
	OutgoingLinks  []string
	ImageURLs      []string
}

func extractPageData(html, pageUrlStr string) PageData {
	baseUrl, err := url.Parse(pageUrlStr)
	if err != nil {
		return PageData{}
	}

	h1 := getH1FromHTML(html)
	firstParagraph := getFirstParagraphFromHTML(html)
	outgoingLinks, _ := getURLsFromHTML(html, baseUrl)
	imageURLs, _ := getImagesFromHTML(html, baseUrl)

	return PageData{
		URL:            pageUrlStr,
		H1:             h1,
		FirstParagraph: firstParagraph,
		OutgoingLinks:  outgoingLinks,
		ImageURLs:      imageURLs,
	}
}
