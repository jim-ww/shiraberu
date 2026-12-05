package shiraberu

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"github.com/PuerkitoBio/goquery"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/strikethrough"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"

	"github.com/jim-ww/shiraberu/providers"
)

// FetchURLAsMarkdown fetches the given URL and converts its main content into
// GitHub-flavored markdown, dropping navigation, sidebars and page headers and footers.
func FetchURLAsMarkdown(ctx context.Context, client *providers.HTTPClient, url string) (string, error) {
	header := http.Header{
		"User-Agent": []string{"Mozilla/5.0 (compatible; shiraberu/1.0)"},
	}

	body, err := client.Do(ctx, http.MethodGet, url, header, nil)
	if err != nil {
		return "", fmt.Errorf("fetch url: %w", err)
	}

	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			table.NewTablePlugin(),
			strikethrough.NewStrikethroughPlugin(),
		),
	)

	content, err := mainContent(body)
	if err != nil {
		return "", fmt.Errorf("parse html: %w", err)
	}

	markdown, err := conv.ConvertString(content, converter.WithDomain(url))
	if err != nil {
		return "", fmt.Errorf("convert html to markdown: %w", err)
	}

	return markdown, nil
}

// mainContent returns the HTML of the page's main element without navigation
// and sidebars, or the body without those and page headers and footers.
func mainContent(page []byte) (string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(page))
	if err != nil {
		return "", err
	}
	sel := doc.Find("main, [role=main], article").First()
	if sel.Length() == 0 {
		sel = doc.Find("body")
		// headers and footers inside main content usually hold its title and byline
		sel.Find("header, footer, [role=banner], [role=contentinfo]").Remove()
	}
	sel.Find("nav, aside, [role=navigation]").Remove()
	return goquery.OuterHtml(sel)
}
