> [!WARNING]
> **Experimental project — under active development and testing.** This project is not production-ready. APIs, behavior, and supported features may change without notice; functionality may be incomplete or unstable. Do not rely on it for production workloads.

# go-headless

A native Go headless browser engine — built incrementally, with no dependency on Chrome, Chromium, WebKit, Node.js, or CGO.

> **Status:** Early development. The current implementation is a browser foundation (HTTP navigation + HTML5 parsing + a small DOM query API), not yet a general-purpose browser. JavaScript, CSS layout, painting, and browser automation are planned.

## Design goals

- **Pure Go:** keep the core buildable with `CGO_ENABLED=0`.
- **Own the engine:** implement browser-facing modules in this repository; use focused Go libraries only where they provide well-defined primitives.
- **Standards-led:** use WHATWG and W3C specifications as the compatibility reference.
- **Incremental compatibility:** document support honestly and test each feature.
- **Headless-first:** prioritize deterministic page loading, inspection, and raster output before any GUI.

## Current capabilities

- Create a browser instance and isolated page objects.
- Navigate to HTTP and HTTPS URLs using Go's `net/http`.
- Parse response bodies with an HTML5 parser.
- Read the document title and serialized HTML.
- Query elements by simple tag, ID, or class selectors.
- Inspect response status, final URL, and headers.

The selector API is intentionally small in this first milestone. It is **not** a complete CSS selector implementation.

## Quick start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/jilieryuyi/go-headless"
)

func main() {
    ctx := context.Background()

    browser, err := goheadless.New()
    if err != nil {
        log.Fatal(err)
    }
    defer browser.Close()

    page, err := browser.NewPage(ctx)
    if err != nil {
        log.Fatal(err)
    }

    if err := page.Navigate(ctx, "https://example.com"); err != nil {
        log.Fatal(err)
    }

    title, err := page.Title()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(title)
}
```

## Development

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

See [docs/architecture.md](docs/architecture.md) and [docs/roadmap.md](docs/roadmap.md) for the architecture and staged plan.
