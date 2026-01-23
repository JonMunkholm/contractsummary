package converter

import (
	"context"
	"encoding/base64"
	"fmt"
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

// ExtractElements renders HTML in Chrome and extracts elements with computed styles
func ExtractElements(html string) ([]*Element, error) {
	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create Chrome instance
	ctx, cancel = chromedp.NewContext(ctx)
	defer cancel()

	// Encode HTML as data URL
	dataURL := "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte(html))

	var elements []*Element

	err := chromedp.Run(ctx,
		chromedp.Navigate(dataURL),
		chromedp.ActionFunc(func(ctx context.Context) error {
			// Get document root
			node, err := dom.GetDocument().Do(ctx)
			if err != nil {
				return err
			}

			// Extract elements recursively
			elements, err = extractNode(ctx, node.NodeID)
			return err
		}),
	)

	if err != nil {
		return nil, fmt.Errorf("chrome extraction failed: %w", err)
	}

	return elements, nil
}

func extractNode(ctx context.Context, nodeID cdp.NodeID) ([]*Element, error) {
	var elements []*Element

	// Get node details
	node, err := dom.DescribeNode().WithNodeID(nodeID).WithDepth(1).Do(ctx)
	if err != nil {
		return nil, err
	}

	// Only process element nodes
	if node.NodeType == 1 { // ELEMENT_NODE
		el := &Element{
			Tag:     node.LocalName,
			Styles:  make(map[string]string),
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

		// Get text content for leaf nodes
		if len(node.Children) == 1 && node.Children[0].NodeType == 3 { // TEXT_NODE
			el.Text = strings.TrimSpace(node.Children[0].NodeValue)
		}

		// Get computed styles
		styles, err := css.GetComputedStyleForNode(nodeID).Do(ctx)
		if err == nil {
			for _, s := range styles {
				el.Styles[s.Name] = s.Value
			}
		}

		elements = append(elements, el)

		// Process children
		for _, child := range node.Children {
			if child.NodeType == 1 { // ELEMENT_NODE
				childElements, err := extractNode(ctx, child.NodeID)
				if err != nil {
					continue // Skip problematic nodes
				}
				elements = append(elements, childElements...)
			}
		}
	}

	return elements, nil
}
