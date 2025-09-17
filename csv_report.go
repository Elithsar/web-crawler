package main

import (
	"encoding/csv"
	"os"
	"strings"
)

func WriteCSVReport(pages map[string]PageData, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	headers := []string{"page_url", "h1", "first_paragraph", "outgoing_link_urls", "image_urls"}
	if err := writer.Write(headers); err != nil {
		return err
	}

	for _, page := range pages {
		row := []string{
			page.URL,
			page.H1,
			page.FirstParagraph,
			strings.Join(page.OutgoingLinks, ";"),
			strings.Join(page.ImageURLs, ";"),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	return nil
}
