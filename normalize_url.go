package main

import (
	"net/url"
	"strings"
)

func normalizeURL(rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	host := parsed.Host;
	path := strings.TrimSuffix(parsed.Path,"/")

	return host + path, nil
	
}