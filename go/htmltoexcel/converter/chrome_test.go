package converter

import (
	"testing"
)

func TestChromeCanRenderHTML(t *testing.T) {
	html := `<html><body><p id="test">Hello World</p></body></html>`

	elements, err := ExtractElements(html)
	if err != nil {
		t.Fatalf("ExtractElements failed: %v", err)
	}

	if len(elements) == 0 {
		t.Fatal("Expected at least one element")
	}

	// Find the paragraph
	var found bool
	for _, el := range elements {
		if el.Tag == "p" && el.Text == "Hello World" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected to find <p> with 'Hello World'")
	}
}
