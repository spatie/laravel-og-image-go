---
title: Using a custom screenshot driver
weight: 4
---

By default, the package uses [Browsershot Go](https://github.com/spatie/browsershot-go) to take screenshots. You can also use Cloudflare Browser Rendering or [Takumi](using-takumi.md). If none fits your needs, you can create your own screenshot driver.

## Creating a driver

A custom driver must implement this interface:

```go
type Driver interface {
    Capture(context.Context, ogimage.Screenshot) ([]byte, error)
}
```

`Screenshot` gives you the preview URL, dimensions, format, quality, scale, wait condition and delay. Return encoded image bytes or an error. Drivers must support concurrent calls and context cancellation.

## Registering the driver

```go
ogimage.New(func(c *ogimage.Config) {
    c.Driver = myDriver
})
```

You can also use `ogimage.DriverFunc` to adapt a function.
