package main

import (
	"encoding/csv"
	"os"
	"strings"
)

func writeCSVReport(pages map[string]PageData, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}

	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()
	err = writer.Write([]string{"page_url", "h1", "first_paragraph", "outgoing_link_urls", "image_urls"})
	if err != nil {
		return err
	}

	for _, data := range pages {
		err := writer.Write([]string{
			data.URL, data.H1, data.FirstParagraph, strings.Join(data.OutgoingLinks, ";"), strings.Join(data.ImageURLs, ";"),
		})

		if err != nil {
			return err
		}
	}

	return nil

}
