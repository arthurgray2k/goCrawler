package parser

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	htmlContent := `
<!DOCTYPE html>
<html>
<head>
	<title>Test Page &amp; Title</title>
	<meta name="description" content="This is a test description.">
	<meta name="viewport" content="width=device-width">
</head>
<body>
	<h1>Welcome</h1>
	<a href="https://example.com/page1">Page 1</a>
	<a href="/page2">Page 2</a>
	<a href="mailto:test@example.com">Email</a>
</body>
</html>
`

	r := strings.NewReader(htmlContent)
	data, err := Parse(r)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if data.Title != "Test Page & Title" {
		t.Errorf("Expected title 'Test Page & Title', got '%s'", data.Title)
	}

	if data.Description != "This is a test description." {
		t.Errorf("Expected description 'This is a test description.', got '%s'", data.Description)
	}

	expectedLinks := []string{
		"https://example.com/page1",
		"/page2",
		"mailto:test@example.com",
	}

	if len(data.Links) != len(expectedLinks) {
		t.Fatalf("Expected %d links, got %d", len(expectedLinks), len(data.Links))
	}

	for i, link := range data.Links {
		if link != expectedLinks[i] {
			t.Errorf("Expected link %d to be '%s', got '%s'", i, expectedLinks[i], link)
		}
	}
}

func TestParseEmpty(t *testing.T) {
	htmlContent := `<html><head></head><body></body></html>`
	r := strings.NewReader(htmlContent)
	data, err := Parse(r)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if data.Title != "" {
		t.Errorf("Expected empty title, got '%s'", data.Title)
	}
	if data.Description != "" {
		t.Errorf("Expected empty description, got '%s'", data.Description)
	}
	if len(data.Links) != 0 {
		t.Errorf("Expected 0 links, got %d", len(data.Links))
	}
}
