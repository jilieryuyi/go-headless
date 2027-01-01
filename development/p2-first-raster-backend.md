# P2 first raster backend: rectangles and PNG

The first raster backend paints background and solid-border rectangles into an RGBA canvas, clips commands to the viewport, composites alpha in display-list order, and encodes PNG with the standard library. `Page.ScreenshotPNG` exposes the first screenshot API for text-free display lists. Text commands, non-solid border styles, and unsupported color syntaxes return explicit errors rather than being silently ignored.

Tests cover pixel output, clipping, paint order, alpha compositing, PNG decoding, and unsupported text/color handling. Tests have not been run in this editing session; local validation remains pending.

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```
