---
title: Troubleshooting
weight: 7
---

## Chrome/Chromium not found

The default driver needs Node.js, Puppeteer and Chrome/Chromium. Check the [Browsershot Go installation instructions](https://github.com/spatie/browsershot-go) and configure its Chrome path if the binary is not in a standard location.

## Blank or broken screenshots

The screenshot preserves the original `<head>`. Keep stylesheets and font links there, and check that Chrome can reach their URLs. Relative asset paths resolve against the actual preview page URL.

Wait for loading to finish if needed:

```go
c.ConfigureScreenshot = func(s *ogimage.Screenshot) {
    s.WaitUntil = "networkidle0"
    s.Delay = 500 * time.Millisecond
}
```

## Timeout issues

`LockTimeout` defaults to a minute. Set it longer than the maximum screenshot duration, otherwise another process could acquire the expired lock while Chrome is still running. Use request and driver timeouts to bound browser work.

## Cache invalidation

Changing template HTML changes its hash. Changing CSS or global settings does not. Use `laravel og-image:clear` after those changes. Clearing Laravel's application cache also removes the URL mapping. The next page visit restores it.

If generation returns 404 after clearing storage, metadata may have expired. Visit the original page first. Increase `MetadataTTL` for rarely visited pages.

## Debugging with ?ogimage

Append `?ogimage` to a page URL to inspect exactly what Chrome sees. Check the dimensions, styles and fonts. For pages outside the web route group, explicitly attach `ogimage.Render{}` or call `Service.Prepare` from your own response pipeline.

## Security

Only render trusted application templates and fetch trusted URLs. HTML helpers do not sanitize markup. Previews and browser fetches can reach private services. This package is not an SSRF sandbox or an authorization boundary. Never put private content in a publicly reachable OG image.
