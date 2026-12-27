---
title: Installation & setup
weight: 3
---

## Upgrading to v0.1.6

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

You can install the package with Go modules:

```sh
go get github.com/spatie/laravel-og-image-go@v0.1.6
```

Register it explicitly in `bootstrap/app.go`:

```go
import (
    ogimage "github.com/spatie/laravel-og-image-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ogimage.New()},
    }
}
```

The package adds middleware to the `web` group automatically. It handles meta tags, fallback images, and preview rendering. The `/og-image/{filename}` endpoint is a bare route without sessions or CSRF middleware. Do not add the page middleware to the image endpoint.

## Configuring the screenshot driver

### Browsershot (default)

Install Node.js, Puppeteer and Chrome/Chromium as described in [Browsershot Go](https://github.com/spatie/browsershot-go). The default driver needs no additional configuration when these are available.

For browser-specific options, configure a fresh Browsershot builder for each capture:

```go
import "github.com/spatie/browsershot-go"

ogimage.New(func(c *ogimage.Config) {
    c.Driver = ogimage.BrowsershotDriver{
        Configure: func(b *browsershot.Browsershot) {
            b.SetChromePath("/usr/bin/chromium").WaitUntilNetworkIdle()
        },
    }
})
```

The callback lets you customize the underlying Browsershot instance after the screenshot options are applied.

### Cloudflare

If you don't want to install a browser on your server, use Cloudflare's Browser Rendering API:

```go
ogimage.New(func(c *ogimage.Config) {
    c.Driver = ogimage.CloudflareDriver{
        APIToken: os.Getenv("CLOUDFLARE_API_TOKEN"),
        AccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
    }
})
```

Store credentials in your deployment environment, not source code. The token must have permission to call Browser Rendering for the configured account.

### Takumi

If you don't want to install Chrome or use Cloudflare, you can use Takumi's native renderer:

```go
ogimage.New(func(c *ogimage.Config) {
    c.Driver = ogimage.TakumiDriver{BinaryPath: "/usr/local/bin/takumi"}
})
```

Install the Takumi CLI separately. It supports only part of CSS and does not run JavaScript or load network assets. See [using Takumi](advanced-usage/using-takumi.md) for installation, fonts, safe local assets and limitations.

## Configuring the package

Pass configuration callbacks to `New`. They run after environment defaults and before validation. No config file publishing or package discovery is needed in a compiled Go application.

| Setting | Environment | Default |
| --- | --- | --- |
| `BaseURL` | Laravel's `APP_URL` | Application URL |
| `Disk` | `OG_IMAGE_DISK` | `public` |
| `Path` | `OG_IMAGE_PATH` | `og-images` |
| `Width` | `OG_IMAGE_WIDTH` | `1200` |
| `Height` | `OG_IMAGE_HEIGHT` | `630` |
| `Format` | `OG_IMAGE_FORMAT` | `jpeg` |
| `Quality` | `OG_IMAGE_QUALITY` | `0`, driver's default |
| `PreviewParameter` | `OG_IMAGE_PREVIEW_PARAMETER` | `ogimage` |
| `MaxAge` | `OG_IMAGE_MAX_AGE`, seconds | `24 * time.Hour` |
| `MetadataTTL` | `OG_IMAGE_METADATA_TTL`, seconds | `30 * 24 * time.Hour` |
| `LockTimeout` | `OG_IMAGE_LOCK_TIMEOUT`, seconds | `time.Minute` |

Set `RemoteDisk` when a custom disk should redirect to its public URL. Laravel's S3 and Cloud disks are detected automatically.
