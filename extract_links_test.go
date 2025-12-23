package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetURLsFromHTMLAbsolute(t *testing.T) {
	inputBody := `<html><body>
		<a href="https://blog.boot.dev">Boot.dev</a>
	</body></html>`

	baseURL, _ := url.Parse("https://blog.boot.dev")
	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpecter eror :%v", err)
	}

	expected := []string{"https://blog.boot.dev"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLRelative(t *testing.T) {
	inputBody := `<html><body>
		<a href="/path">Path</a>
	</body></html>`

	baseURL, _ := url.Parse("https://blog.boot.dev")

	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://blog.boot.dev/path"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetURLsFromHTMLMultiple(t *testing.T) {
	inputBody := `<html><body>
		<a href="/one">One</a>
		<a href="https://example.com/two">Two</a>
	</body></html>`

	baseURL, _ := url.Parse("https://blog.boot.dev")

	actual, err := getURLsFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{
		"https://blog.boot.dev/one",
		"https://example.com/two",
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

/* ---------------- IMAGES ---------------- */

func TestGetImagesFromHTMLRelative(t *testing.T) {
	inputBody := `<html><body>
		<img src="/logo.png" alt="Logo">
	</body></html>`

	baseURL, _ := url.Parse("https://blog.boot.dev")

	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://blog.boot.dev/logo.png"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLAbsolute(t *testing.T) {
	inputBody := `<html><body>
		<img src="https://cdn.boot.dev/logo.png">
	</body></html>`

	baseURL, _ := url.Parse("https://blog.boot.dev")

	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"https://cdn.boot.dev/logo.png"}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %v, got %v", expected, actual)
	}
}

func TestGetImagesFromHTMLMissingSrc(t *testing.T) {
	inputBody := `<html><body>
		<img alt="No src">
	</body></html>`

	baseURL, _ := url.Parse("https://blog.boot.dev")

	actual, err := getImagesFromHTML(inputBody, baseURL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(actual) != 0 {
		t.Errorf("expected empty slice, got %v", actual)
	}
}