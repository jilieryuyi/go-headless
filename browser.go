package goheadless

import (
	"errors"
	"net"
	"net/http"
	"time"
)

const defaultUserAgent = "go-headless/0.1 (+https://github.com/jilieryuyi/go-headless)"

// Browser owns shared browser services such as the HTTP transport.
// Pages created by a Browser share its client and configuration.
type Browser struct {
	client    *http.Client
	userAgent string
}

// Option configures a Browser.
type Option func(*browserConfig) error

type browserConfig struct {
	client    *http.Client
	userAgent string
}

// WithHTTPClient replaces the default HTTP client.
// The caller retains responsibility for the supplied client's transport and lifecycle.
func WithHTTPClient(client *http.Client) Option {
	return func(cfg *browserConfig) error {
		if client == nil {
			return errors.New("goheadless: HTTP client must not be nil")
		}
		cfg.client = client
		return nil
	}
}

// WithUserAgent sets the User-Agent header sent during navigation.
func WithUserAgent(userAgent string) Option {
	return func(cfg *browserConfig) error {
		if userAgent == "" {
			return errors.New("goheadless: user agent must not be empty")
		}
		cfg.userAgent = userAgent
		return nil
	}
}

// New creates a Browser. The default client has a finite timeout and uses
// Go's standard HTTP transport, which is compatible with CGO_ENABLED=0.
func New(options ...Option) (*Browser, error) {
	cfg := browserConfig{
		userAgent: defaultUserAgent,
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				Proxy: http.ProxyFromEnvironment,
				DialContext: (&net.Dialer{
					Timeout:   10 * time.Second,
					KeepAlive: 30 * time.Second,
				}).DialContext,
				ForceAttemptHTTP2:     true,
				MaxIdleConns:          100,
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   10 * time.Second,
				ExpectContinueTimeout: 1 * time.Second,
			},
		},
	}

	for _, option := range options {
		if option == nil {
			return nil, errors.New("goheadless: option must not be nil")
		}
		if err := option(&cfg); err != nil {
			return nil, err
		}
	}

	return &Browser{client: cfg.client, userAgent: cfg.userAgent}, nil
}

// NewPage creates a fresh page with an empty document.
func (b *Browser) NewPage() (*Page, error) {
	if b == nil || b.client == nil {
		return nil, errors.New("goheadless: browser is not initialized")
	}
	return &Page{
		client:    b.client,
		userAgent: b.userAgent,
		document:  newDocument(),
	}, nil
}

// Close releases idle connections owned by the browser's HTTP transport.
// It is safe to call Close more than once.
func (b *Browser) Close() error {
	if b == nil || b.client == nil {
		return nil
	}
	if transport, ok := b.client.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
	return nil
}
