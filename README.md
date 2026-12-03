# Generate OG images for your Laravel Go app

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-og-image-go?style=flat-square)](https://github.com/spatie/laravel-og-image-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-og-image-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-og-image-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-og-image-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-og-image-go)

Define Open Graph images as HTML in your Laravel Go views. The package generates screenshots, serves them through a dedicated route, and caches them on disk. Templates inherit your page's existing CSS, fonts and assets.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-og-image-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-og-image-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-og-image-go@v0.1.1
```

Install the package explicitly in `bootstrap/app.go`:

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

The default driver uses [Browsershot Go](https://github.com/spatie/browsershot-go) and requires Node.js, Puppeteer and Chrome/Chromium. You can use Cloudflare Browser Rendering or a custom driver instead.

## Usage

```html
<template data-og-image>
    <div class="w-full h-full bg-blue-900 text-white flex items-center justify-center">
        <h1 class="text-6xl font-bold">{{.Title}}</h1>
    </div>
</template>
```

The web middleware injects `og:image`, `twitter:image`, and `twitter:card` tags into the page's `<head>`. The image is generated on its first request at 1200×630 CSS pixels with 2× scale. Later requests serve the stored file. Append `?ogimage` to preview a page's image.

Configure dimensions, format, quality, storage, fallbacks, screenshot options, URL resolution and action replacements through `ogimage.New(func(c *ogimage.Config) { ... })`. Use `ogimage.From(ctx).GenerateForURL(ctx, pageURL)` or `laravel og-image:generate <urls>` to pre-generate trusted page URLs. Use `laravel og-image:clear` to remove generated images.

The default URL resolver uses the configured application origin, preserves escaped path segments such as `%2F`, and drops query parameters. Supply `Config.ResolveURL` when image content depends on the query string.

See the [documentation](https://spatie.be/docs/laravel-og-image-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-og-image-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
