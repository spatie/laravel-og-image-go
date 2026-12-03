---
title: Using a custom screenshot driver
weight: 4
---

By default, the package uses Browsershot Go. Cloudflare Browser Rendering is also supported. If neither fits your needs, implement the driver interface:

```go
type Driver interface {
    Capture(context.Context, ogimage.Screenshot) ([]byte, error)
}
```

`Screenshot` contains the preview URL, width, height, format, quality, scale, wait condition, and delay after the package's configuration callback runs. Return encoded image bytes, not base64 or a filesystem path. Honor cancellation and support concurrent calls. The package owns storage and generation locking.

## Registering the driver

```go
ogimage.New(func(c *ogimage.Config) {
    c.Driver = myDriver
})
```

Use `ogimage.DriverFunc` to adapt a function. Drivers can retain their own extra options. Configure those before registration instead of mutating a shared driver during a request.
