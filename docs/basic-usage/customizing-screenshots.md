---
title: Customizing screenshots
weight: 3
---

You can customize how OG images are generated in the configuration callback passed to `ogimage.New`.

## Size

By default, images are generated at 1200×630 CSS pixels with a device scale factor of 2, resulting in 2400×1260 pixel images. You can change the global default:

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

Per-template dimensions take priority over the global configuration. The content hash includes these dimensions, so the same HTML at different sizes produces different images.

## Format

The default format is JPEG. Set `c.Format = "png"` or `c.Format = "webp"` to change it. Templates can override this with `data-og-format`.

## Quality

You can set the image quality for JPEG and WebP with `c.Quality = 80`. Zero uses the screenshot driver's default quality.

## Disk

By default, images are stored on the `public` disk in the `og-images` directory. Set `c.Disk = "s3"` and `c.Path = "og-images"` to change them.

## Combining options

Set multiple fields in the same configuration callback to combine these options.

## Cloudflare

Set `c.Driver = ogimage.CloudflareDriver{APIToken: token, AccountID: account}`. See [installation and setup](../installation-setup.md).

## Configuring the screenshot builder

For control over the screenshot process, use `ConfigureScreenshot`. The callback receives the screenshot options after the URL, size, format and quality have been set:

```go
c.ConfigureScreenshot = func(s *ogimage.Screenshot) {
    s.Scale = 1
    s.WaitUntil = "networkidle0"
    s.Delay = 300 * time.Millisecond
}
```

These options are passed to built-in and custom drivers. Takumi supports scale but rejects browser wait conditions and delays. See [using Takumi](../advanced-usage/using-takumi.md). For browser-specific options such as Chrome's path, configure the Browsershot driver directly.

## Common options

### Scale

Controls the device pixel ratio. The default is 2. Set it to 1 for smaller files.

### WaitUntil

Determines when the page is considered loaded. The default browser driver supports `load`, `domcontentloaded`, `networkidle0`, and `networkidle2`.

### Delay

Additional time to wait after the page loads. Use a Go duration, for example `300 * time.Millisecond`, when fonts or animations need more time.
