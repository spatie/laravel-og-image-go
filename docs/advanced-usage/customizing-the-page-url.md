---
title: Customizing the page URL
weight: 3
---

When the package caches which URL to screenshot, it uses the page URL without query parameters. This means `/posts?page=2` and `/posts?page=3` both resolve to `/posts`. Go uses the configured application origin for this URL.

For most pages, this is the right behavior. If your image content varies based on query parameters, you can customize how the URL is resolved.

## Changing the URL resolution

In your package configuration, register a callback that receives the current request and returns the URL to use:

```go
c.ResolveURL = func(r *web.Request) (string, error) {
    u, err := url.Parse("https://yourapp.com" + r.URL.RequestURI())
    if err != nil {
        return "", err
    }
    query := u.Query()
    query.Del("ogimage")
    u.RawQuery = query.Encode()
    return u.String(), nil
}
```

This includes query parameters in the cached URL, except for the preview parameter. You can also selectively include only the parameters that affect your OG image. Return an absolute HTTP or HTTPS URL without credentials.
