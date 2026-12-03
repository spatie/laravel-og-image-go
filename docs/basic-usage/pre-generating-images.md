---
title: Pre-generating images
weight: 6
---

By default, images are generated lazily on the first crawler request. Pre-generate them to avoid that initial delay and control browser load when publishing many pages.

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

Import `context` and `ogimage "github.com/spatie/laravel-og-image-go"`. This fetches the page, extracts its rendered OG template, captures the preview, and saves the image. It returns the disk's public URL or an error to the caller. Per-template formats and dimensions are honored. An optional final string argument overrides the format. Direct image URLs are returned without capture.

Only pass trusted application URLs. Page fetching and browser navigation can access private networks, so never expose this as an unrestricted URL-taking endpoint.

## Generating after publishing content

Call `GenerateForURL` from your application's own Laravel Go job after publishing a post. A job should contain serializable data such as the post URL and call `ogimage.From(ctx)` inside `Handle(context.Context) error`. Register that job through Laravel's native registrar. The PHP package has no built-in model, job or profile to replace, and this port does not add one.
