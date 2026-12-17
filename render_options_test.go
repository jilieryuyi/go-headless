package goheadless

import "testing"

func TestDefaultRenderConfig(t *testing.T) {
	browser, err := New()
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	got := page.RenderConfig()
	if got.ViewportWidth != 2560 || got.ViewportHeight != 1440 {
		t.Fatalf("default viewport = %dx%d, want 2560x1440", got.ViewportWidth, got.ViewportHeight)
	}
	if got.OutputFormat != FormatJPEG { t.Fatalf("default format = %q, want jpeg", got.OutputFormat) }
	if got.JPEGQuality != 90 { t.Fatalf("default JPEG quality = %d, want 90", got.JPEGQuality) }
}

func TestRenderOptions(t *testing.T) {
	browser, err := New(WithViewport(1920, 1080), WithOutputFormat(FormatPNG), WithJPEGQuality(75))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	got := page.RenderConfig()
	if got.ViewportWidth != 1920 || got.ViewportHeight != 1080 || got.OutputFormat != FormatPNG || got.JPEGQuality != 75 {
		t.Fatalf("unexpected render config: %+v", got)
	}
}

func TestRenderOptionsRejectInvalidValues(t *testing.T) {
	cases := []struct{name string; option Option}{
		{"zero viewport", WithViewport(0, 1080)},
		{"negative viewport", WithViewport(1920, -1)},
		{"excessive viewport", WithViewport(100000, 100000)},
		{"unknown format", WithOutputFormat("webp")},
		{"low JPEG quality", WithJPEGQuality(0)},
		{"high JPEG quality", WithJPEGQuality(101)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := New(tc.option); err == nil { t.Fatal("expected invalid option error") }
		})
	}
}

func TestRenderOptionsAreCopiedToPage(t *testing.T) {
	browser, err := New(WithViewport(1280, 720))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	config := page.RenderConfig()
	config.ViewportWidth = 1
	if page.RenderConfig().ViewportWidth != 1280 { t.Fatal("page render config was not returned by value") }
}
