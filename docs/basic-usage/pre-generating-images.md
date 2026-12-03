---
title: Pre-generating images
weight: 6
---

By default, OG images are generated lazily on the first request from a crawler. This triggers a Chrome screenshot, which takes a few seconds. If many pages go live at once, multiple screenshots can put load on your server.

To avoid this, you can pre-generate images ahead of time.

## Using the console command

```sh
laravel og-image:generate https://yourapp.com/page1 https://yourapp.com/page2
```

The command continues after individual failures and exits unsuccessfully if any URL fails. In production, use your compiled application's binary with the same command name.

## Using GenerateForURL

```go
func generatePreview(ctx context.Context) (string, error) {
    return ogimage.From(ctx).GenerateForURL(ctx, "https://yourapp.com/blog/my-post")
}
```

Import `context` and `ogimage "github.com/spatie/laravel-og-image-go"`. This fetches the page, extracts its OG template, takes a screenshot, and saves it to disk. It returns the public image URL or an error.

Only pass trusted application URLs. Page fetching and browser navigation can access private networks, so never expose this as an unrestricted URL-taking endpoint.

## Generating after publishing content

A common pattern is to dispatch a queued job after saving content, so the image is ready before a crawler requests it. Call `GenerateForURL` inside your job's `Handle(context.Context) error` method and register the job with Laravel Go.
