package main

import "testing"

func TestGetH1FromHTMLBasic(t *testing.T) {
	input := "<html><body><h1>Test Title</h1></body></html>"
	expected := "Test Title"

	actual := getH1FromHTML(input)
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetH1FromHTMLMultiple(t *testing.T) {
	input := "<h1>First</h1><h1>Second</h1>"
	expected := "First"

	actual := getH1FromHTML(input)
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetH1FromHTMLMissing(t *testing.T) {
	input := "<html><body><p>No heading here</p></body></html>"
	expected := ""

	actual := getH1FromHTML(input)
	if actual != expected {
		t.Errorf("expected empty string, got %q", actual)
	}
}

func TestGetFirstParagraphFromHTMLFallback(t *testing.T) {
	input := `<html><body>
		<p>First paragraph.</p>
		<p>Second paragraph.</p>
	</body></html>`

	expected := "First paragraph."

	actual := getFirstParagraphFromHTML(input)
	if actual != expected {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetFirstParagraphFromHTMLMissing(t *testing.T) {
	input := "<html><body><div>No paragraphs</div></body></html>"
	expected := ""

	actual := getFirstParagraphFromHTML(input)
	if actual != expected {
		t.Errorf("expected empty string, got %q", actual)
	}
}
