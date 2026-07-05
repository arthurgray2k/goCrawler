package parser

import (
	"html"
	"io"
	"strings"

	nethtml "golang.org/x/net/html"
)

// PageData contains the metadata and links extracted from an HTML page.
type PageData struct {
	Title       string
	Description string
	Links       []string
}

// Parse extracts the title, meta description, and outgoing links from an HTML document.
// It minimizes allocations by using a Tokenizer instead of building a full DOM tree.
func Parse(r io.Reader) (PageData, error) {
	var data PageData
	z := nethtml.NewTokenizer(r)

	inTitle := false

	for {
		tt := z.Next()

		switch tt {
		case nethtml.ErrorToken:
			err := z.Err()
			if err == io.EOF {
				// Clean up title whitespace and unescape entities
				data.Title = strings.TrimSpace(html.UnescapeString(data.Title))
				return data, nil
			}
			return data, err

		case nethtml.StartTagToken, nethtml.SelfClosingTagToken:
			t := z.Token()

			switch t.Data {
			case "a":
				for _, a := range t.Attr {
					if a.Key == "href" {
						data.Links = append(data.Links, a.Val)
						break
					}
				}
			case "title":
				if tt == nethtml.StartTagToken {
					inTitle = true
				}
			case "meta":
				var isDesc bool
				var descContent string
				for _, a := range t.Attr {
					if a.Key == "name" && strings.EqualFold(a.Val, "description") {
						isDesc = true
					}
					if a.Key == "content" {
						descContent = a.Val
					}
				}
				if isDesc && descContent != "" {
					data.Description = strings.TrimSpace(html.UnescapeString(descContent))
				}
			}

		case nethtml.TextToken:
			if inTitle {
				data.Title += z.Token().Data
			}

		case nethtml.EndTagToken:
			t := z.Token()
			if t.Data == "title" {
				inTitle = false
			}
		}
	}
}
