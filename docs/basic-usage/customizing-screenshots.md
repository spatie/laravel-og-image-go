---
title: Customizing screenshots
weight: 3
---

Customize screenshots in the callback passed to `ogimage.New`.

## Size

Images default to 1200×630 CSS pixels at 2× scale, producing 2400×1260 pixels:

```go
ogimage.New(func(c *ogimage.Config) {
    c.Width = 1200
    c.Height = 630
})
```

Override both dimensions per template:

```html
<template data-og-image data-og-width="800" data-og-height="400">
    <h1>{{.Title}}</h1>
</template>
```

Per-template dimensions take priority and are included in the content hash. Both must be present and positive. Dimensions are limited to 8192 CSS pixels per side.

## Format

Set `c.Format = "webp"` to change the default. Supported formats are `jpeg`, `jpg`, `png`, and `webp`. Templates may use `data-og-format` to override it.

## Quality

Set `c.Quality = 80` for JPEG or WebP. Zero uses the driver's default quality. PNG ignores quality.

## Disk

Set `c.Disk = "s3"` and `c.Path = "og-images"` to change storage. The disk must exist in your Laravel configuration.

## Cloudflare

Set `c.Driver = ogimage.CloudflareDriver{APIToken: token, AccountID: account}`. See [installation and setup](../installation-setup.md).

## Configuring the screenshot

The callback runs after the URL, dimensions, format, quality, and default scale are resolved. It applies to the built-in and custom drivers:

```go
c.ConfigureScreenshot = func(s *ogimage.Screenshot) {
    s.Scale = 1
    s.WaitUntil = "networkidle0"
    s.Delay = 300 * time.Millisecond
}
```

`WaitUntil` supports `load`, `domcontentloaded`, `networkidle0`, and `networkidle2` with the default browser driver. Keep the format consistent with the requested filename. For browser-specific options such as Chrome's path, configure the Browsershot driver directly.
