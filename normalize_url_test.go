package main

import "testing"

func TestNormalizeURL (t *testing.T) {
	tests := []struct{
		input string
		expected string
	}{
		{
			input:    "https://blog.boot.dev/path/",
			expected: "blog.boot.dev/path",
		},
		{
			input:    "https://blog.boot.dev/path",
			expected: "blog.boot.dev/path",
		},
		{
			input:    "http://blog.boot.dev/path/",
			expected: "blog.boot.dev/path",
		},
		{
			input:    "http://blog.boot.dev/path",
			expected: "blog.boot.dev/path",
		},
	}

	for i, test := range tests {
		actual, err := normalizeURL(test.input)
		if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, test.input, err)
				return
			}
		if actual != test.expected {
			t.Errorf("normalizeURL(%q) = %q; want %q", test.input, actual, test.expected)
		}
	}
}