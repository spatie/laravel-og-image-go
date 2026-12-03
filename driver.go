package ogimage

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/spatie/browsershot-go"
	"go.laravel.com/httpclient"
)

// Screenshot contains the resolved options after ConfigureScreenshot runs.
type Screenshot struct {
	URL           string
	Width, Height int
	Format        string
	Quality       int
	Scale         float64
	WaitUntil     string
	Delay         time.Duration
}

func (s Screenshot) validate() error {
	if err := httpURL(s.URL); err != nil {
		return err
	}
	if err := (Options{Width: s.Width, Height: s.Height, Format: s.Format}).validate(); err != nil {
		return err
	}
	if s.Width == 0 || s.Format == "" || s.Quality < 0 || s.Quality > 100 || s.Scale <= 0 || s.Scale > 4 || s.Delay < 0 {
		return fmt.Errorf("ogimage: invalid screenshot options")
	}
	return nil
}

// Driver takes a screenshot and returns encoded image bytes. Implementations must
// honor context cancellation and be safe for concurrent calls.
type Driver interface {
	Capture(context.Context, Screenshot) ([]byte, error)
}

// DriverFunc adapts a function to a custom screenshot driver.
type DriverFunc func(context.Context, Screenshot) ([]byte, error)

func (f DriverFunc) Capture(ctx context.Context, s Screenshot) ([]byte, error) { return f(ctx, s) }

// BrowsershotDriver captures the live page preview with Node, Puppeteer and Chrome.
// Configure receives a fresh builder for each capture, after shared options apply.
type BrowsershotDriver struct {
	Configure func(*browsershot.Browsershot)
}

func (d BrowsershotDriver) Capture(ctx context.Context, s Screenshot) ([]byte, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	format := s.Format
	if format == "jpg" {
		format = "jpeg"
	}
	page := browsershot.URL(s.URL).WindowSize(s.Width, s.Height).NewHeadless().
		SetOption("viewport.deviceScaleFactor", s.Scale).SetScreenshotType(format)
	if s.Quality != 0 && format != "png" {
		page.SetScreenshotType(format, s.Quality)
	}
	if s.WaitUntil != "" {
		page.SetOption("waitUntil", s.WaitUntil)
	}
	if s.Delay > 0 {
		page.Delay(s.Delay)
	}
	if d.Configure != nil {
		d.Configure(page)
	}
	return page.Screenshot(ctx)
}

// CloudflareDriver uses Cloudflare Browser Rendering without a local Chrome installation.
type CloudflareDriver struct {
	APIToken  string
	AccountID string
}

func (d CloudflareDriver) Capture(ctx context.Context, s Screenshot) ([]byte, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	if d.AccountID == "" || d.APIToken == "" {
		return nil, fmt.Errorf("ogimage: Cloudflare account and API token are required")
	}
	format := s.Format
	if format == "jpg" {
		format = "jpeg"
	}
	options := map[string]any{"type": format, "fullPage": false}
	if s.Quality != 0 && format != "png" {
		options["quality"] = s.Quality
	}
	gotoOptions := map[string]any{}
	if s.WaitUntil != "" {
		gotoOptions["waitUntil"] = s.WaitUntil
	}
	body := map[string]any{
		"url": s.URL, "viewport": map[string]any{"width": s.Width, "height": s.Height, "deviceScaleFactor": s.Scale},
		"screenshotOptions": options, "gotoOptions": gotoOptions,
	}
	if s.Delay > 0 {
		body["waitForTimeout"] = s.Delay.Milliseconds()
	}
	response, err := httpclient.Token(d.APIToken).
		JSON(body).EnsureSuccessful().Post(ctx, "https://api.cloudflare.com/client/v4/accounts/"+url.PathEscape(d.AccountID)+"/browser-rendering/screenshot")
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}
