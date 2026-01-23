package converter

import (
	"context"
	"encoding/base64"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/css"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/chromedp"
)

// Element represents an HTML element with its computed styles
type Element struct {
	Tag         string
	Text        string
	Href        string            // for <a> tags
	Src         string            // for <img> tags
	Styles      map[string]string // computed CSS styles
	BoundingBox struct {
		X      float64
		Y      float64
		Width  float64
		Height float64
	}
	Children []*Element
	Row      int // for table cells
	Col      int // for table cells
	RowSpan  int
	ColSpan  int
}

// CheckChromeInstalled verifies Chrome is available
func CheckChromeInstalled() error {
	// chromedp will find Chrome automatically, but we can do a quick check
	paths := []string{
		"google-chrome",
		"google-chrome-stable",
		"chromium",
		"chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	}

	for _, path := range paths {
		if _, err := exec.LookPath(path); err == nil {
			return nil
		}
	}

	// Let chromedp try anyway - it has its own detection
	return nil
}

// ExtractElements renders HTML in Chrome and extracts elements with computed styles
func ExtractElements(html string) ([]*Element, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create Chrome context - this will fail if Chrome isn't installed
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx,
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
	)
	defer allocCancel()

	ctx, cancel = chromedp.NewContext(allocCtx)
	defer cancel()

	dataURL := "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(html))

	var elements []*Element

	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURL),
		chromedp.WaitReady("body"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			node, err := dom.GetDocument().WithDepth(-1).Do(ctx)
			if err != nil {
				return err
			}
			elements = flattenNode(ctx, node, 0, 0)
			return nil
		}),
	)

	if err != nil {
		if strings.Contains(err.Error(), "executable file not found") ||
			strings.Contains(err.Error(), "cannot find Chrome") {
			return nil, fmt.Errorf("Chrome not found. Please install Chrome or Chromium: %w", err)
		}
		return nil, fmt.Errorf("chrome extraction failed: %w", err)
	}

	return elements, nil
}

func flattenNode(ctx context.Context, node *cdp.Node, tableRow, tableCol int) []*Element {
	var elements []*Element

	if node == nil {
		return elements
	}

	// Handle document node by processing its children
	if node.NodeType == 9 { // DOCUMENT_NODE
		for _, child := range node.Children {
			elements = append(elements, flattenNode(ctx, child, tableRow, tableCol)...)
		}
		return elements
	}

	if node.NodeType != 1 { // Not an element
		return elements
	}

	el := &Element{
		Tag:     node.LocalName,
		Styles:  make(map[string]string),
		Row:     tableRow,
		Col:     tableCol,
		RowSpan: 1,
		ColSpan: 1,
	}

	// Get attributes
	for i := 0; i < len(node.Attributes); i += 2 {
		name := node.Attributes[i]
		value := node.Attributes[i+1]
		switch name {
		case "href":
			el.Href = value
		case "src":
			el.Src = value
		case "rowspan":
			fmt.Sscanf(value, "%d", &el.RowSpan)
		case "colspan":
			fmt.Sscanf(value, "%d", &el.ColSpan)
		}
	}

	// Get text content (direct text, not from children)
	for _, child := range node.Children {
		if child.NodeType == 3 { // TEXT_NODE
			text := strings.TrimSpace(child.NodeValue)
			if text != "" {
				el.Text = text
			}
		}
	}

	// Get computed styles
	if node.NodeID != 0 {
		styles, err := css.GetComputedStyleForNode(node.NodeID).Do(ctx)
		if err == nil {
			for _, s := range styles {
				el.Styles[s.Name] = s.Value
			}
		}
	}

	elements = append(elements, el)

	// Process children with table awareness
	currentRow := tableRow
	currentCol := tableCol

	for _, child := range node.Children {
		if child.NodeType != 1 {
			continue
		}

		childRow := currentRow
		childCol := currentCol

		switch child.LocalName {
		case "tr":
			childCol = 0
		case "td", "th":
			// Will be handled in recursion
		}

		childElements := flattenNode(ctx, child, childRow, childCol)
		elements = append(elements, childElements...)

		// Advance position for next sibling
		switch child.LocalName {
		case "tr":
			currentRow++
		case "td", "th":
			currentCol++
		}
	}

	return elements
}
