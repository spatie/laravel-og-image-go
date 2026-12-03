---
title: Defining fallback images
weight: 4
---

When a page has no OG template, no image meta tags are generated. Register a fallback to provide one automatically:

## Registering a fallback

In your package configuration, register a callback that receives the current request and returns the rendered card HTML:

```go
c.Fallback = func(r *web.Request) (string, error) {
    rendered, err := view.Render(r, "og-image.fallback", map[string]any{
        "Title": "My application",
    })
    return string(rendered), err
}
```

The callback receives the full request, so you can use route parameters and other request data. The view should contain just the card HTML, without a document layout. The screenshot inherits the page's `<head>`, including fonts and CSS.

## Skipping the fallback for specific pages

Return an empty string and nil error to skip a page:

```go
c.Fallback = func(r *web.Request) (string, error) {
    if strings.HasPrefix(r.URL.Path, "/admin") {
        return "", nil
    }
    return "<h1>My application</h1>", nil
}
```

## How it works

When a page has no OG template and a fallback is registered, the middleware calls your callback and inserts its HTML in a hidden template. From that point on, it uses the same screenshot and caching process as an explicit template. Pages with their own template are never affected.
