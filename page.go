package goheadless

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Page represents one top-level browsing context.
type Page struct {
	client       *http.Client
	userAgent    string
	renderConfig RenderConfig
	document     *Document
	current      *url.URL
	status       int
	headers      http.Header
}

// RenderConfig returns this page's rendering configuration by value.
func (p *Page) RenderConfig() RenderConfig {
	if p == nil {
		return RenderConfig{}
	}
	return p.renderConfig
}

// Navigate requests a URL and replaces the page's document with the parsed HTML response.
// Non-2xx HTTP responses are still parsed and exposed; callers can inspect StatusCode.
func (p *Page) Navigate(ctx context.Context, rawURL string) error {
	if p == nil || p.client == nil {
		return errors.New("goheadless: page is not initialized")
	}
	if ctx == nil {
		return errors.New("goheadless: context must not be nil")
	}

	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("goheadless: invalid navigation URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("goheadless: unsupported URL scheme %q", parsed.Scheme)
	}
	if parsed.Host == "" {
		return errors.New("goheadless: navigation URL must include a host")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return fmt.Errorf("goheadless: create navigation request: %w", err)
	}
	req.Header.Set("User-Agent", p.userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.8")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("goheadless: navigate to %s: %w", parsed.Redacted(), err)
	}
	defer resp.Body.Close()

	const maxDocumentBytes = 16 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxDocumentBytes+1))
	if err != nil {
		return fmt.Errorf("goheadless: read response body: %w", err)
	}
	if len(body) > maxDocumentBytes {
		return fmt.Errorf("goheadless: response body exceeds %d bytes", maxDocumentBytes)
	}

	doc, err := parseDocument(strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("goheadless: parse HTML document: %w", err)
	}

	p.document = doc
	p.current = resp.Request.URL
	if p.current == nil {
		p.current = parsed
	}
	p.status = resp.StatusCode
	p.headers = resp.Header.Clone()
	return nil
}

// Document returns the page's current document.
func (p *Page) Document() *Document {
	if p == nil {
		return nil
	}
	return p.document
}

// Title returns the text content of the first title element.
func (p *Page) Title() (string, error) {
	if p == nil || p.document == nil {
		return "", errors.New("goheadless: page has no document")
	}
	return p.document.Title(), nil
}

// URL returns the final URL after redirects, or an empty string before navigation.
func (p *Page) URL() string {
	if p == nil || p.current == nil {
		return ""
	}
	return p.current.String()
}

// StatusCode returns the last navigation's HTTP status code, or zero before navigation.
func (p *Page) StatusCode() int {
	if p == nil {
		return 0
	}
	return p.status
}

// ResponseHeaders returns a defensive copy of the last navigation's response headers.
func (p *Page) ResponseHeaders() http.Header {
	if p == nil || p.headers == nil {
		return make(http.Header)
	}
	return p.headers.Clone()
}

// HTML serializes the current document as HTML.
func (p *Page) HTML() (string, error) {
	if p == nil || p.document == nil {
		return "", errors.New("goheadless: page has no document")
	}
	return p.document.HTML()
}

// Layout calculates the page's initial block-flow geometry using its configured viewport.
func (p *Page) Layout() ([]*LayoutBox, error) {
	if p == nil || p.document == nil {
		return nil, errors.New("goheadless: page has no document")
	}
	return p.document.Layout(p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight)
}
