---
title: Customizing the page URL
weight: 3
---

The package caches the page URL without query parameters by default. `/posts?page=2` and `/posts?page=3` both resolve to `/posts`. The configured application origin is used instead of trusting the incoming Host header. Escaped paths are preserved, including `%2F` inside a path segment and escaped characters in the application's base path.

If image content varies by query string, customize the resolver:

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

You can retain only selected query parameters or use an internal origin reachable by Chrome. Returned URLs must be absolute HTTP(S) URLs without credentials. The preview parameter is added while preserving the resolved query parameters.
