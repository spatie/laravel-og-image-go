---
title: Customizing actions
weight: 6
---

The package uses action callbacks for its core operations. Replace them in `Config.Actions` to customize the behavior. Go callbacks replace PHP action inheritance.

## Available actions

### Generate

`func(*web.Request, *ogimage.Service, string) *web.Response` handles image endpoint requests. It receives a validated filename. The default checks storage, generates under a cache lock, and serves the image or redirects to remote storage.

Call `s.DefaultResponse(r, filename)` to retain the default pipeline. `s.Generate(ctx, filename)` performs generation without serving, and `s.Metadata(ctx, hash)` exposes cached page data. A custom `Driver` replaces capture independently of the HTTP response.

### InjectFallback

`func(*web.Request, *ogimage.Service, string) (string, error)` receives the page HTML when it has no OG template. Return modified HTML or the original string to skip injection. Call `s.DefaultInjectFallback(r, html)` for the configured fallback's normal behavior.

### RenderScreenshot

`func(context.Context, *ogimage.Service, string) (string, error)` receives the original HTML for a preview request. Return the screenshot document. Call `s.DefaultRenderScreenshot(ctx, html)` to keep the default head extraction and view rendering.

## Overriding an action

For example, decorate the default image response:

```go
c.Actions.Generate = func(r *web.Request, s *ogimage.Service, filename string) *web.Response {
    return s.DefaultResponse(r, filename).WithHeader("X-Image-Source", "my-app")
}
```

Callbacks run concurrently and should not mutate shared configuration. Errors from generation preserve their original cause for `errors.Is` and `errors.As`.
