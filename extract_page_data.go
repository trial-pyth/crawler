package main

import (
	"log"
	"net/url"
)

type PageData struct {
	URL            string
	H1             string
	FirstParagraph string
	OutgoingLinks  []string
	ImageURLs      []string
}

func extractPageData(html, pageURL string) PageData {
	baseURL, err := url.Parse(pageURL)
	if err != nil {
		log.Println("Couldnt extract site URL", err)
		return PageData{}
	}

	h1 := getH1FromHTML(html) 
	firstParagraph := getFirstParagraphFromHTML(html)
	outgoingLinks ,err := getURLsFromHTML(html, baseURL)
	if err != nil {
		log.Println("Error extracting outgoing links: ", err)
		return PageData{}
	}
	imageURLs, err := getImagesFromHTML(html, baseURL)
	if err != nil {
		log.Println("Error extracting image URLs: ", err)
		return PageData{}
	}
	
	return PageData{
		URL: baseURL.String(),
		H1: h1,
		FirstParagraph: firstParagraph,
		OutgoingLinks: outgoingLinks,
		ImageURLs: imageURLs,
	}
}
