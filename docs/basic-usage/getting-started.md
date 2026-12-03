---
title: Getting started
weight: 2
---

## The template

Place an inert OG image template anywhere in your page view:

```html
<template data-og-image>
    <div class="w-full h-full bg-blue-900 text-white flex items-center justify-center">
        <h1 class="text-6xl font-bold">{{.Title}}</h1>
    </div>
</template>
```

The template is natively invisible in browsers. The package middleware automatically injects the `og:image`, `twitter:image`, and `twitter:card` meta tags into `<head>`:

```html
<meta property="og:image" content="https://yourapp.com/og-image/5d41402abc4b2a76b9719d911017c592.jpeg">
<meta name="twitter:image" content="https://yourapp.com/og-image/5d41402abc4b2a76b9719d911017c592.jpeg">
<meta name="twitter:card" content="summary_large_image">
```

The image URL contains a hash of your HTML content. When the content changes, the hash changes, so crawlers pick up the new image automatically.

When the image URL is first requested, the package generates the screenshot and serves it. The response includes `Cache-Control` headers so CDNs can cache it.

## Migrating from manual meta tags

Remove existing `og:image`, `twitter:image`, and `twitter:card` tags. The package handles these automatically. Keep your other Open Graph tags, including `og:title`, `og:description`, and `og:type`.

## Using a view

Use a Go template partial inside the inert template:

```html
<template data-og-image>{{template "og-card" .}}</template>
```

This is useful when you reuse the same layout across pages or want a complex template in its own file. You can also render an application view with `view.Render`, wrap the result with `ogimage.HTML`, and pass it to your page data.

## Using an existing image URL

If you already have an OG image, reference it directly:

```html
<template data-og-image data-og-url="https://yourapp.com/images/custom.png"></template>
```

The package skips screenshot generation and injects the given URL in the image meta tags. This is useful when you prefer a hand-crafted image from your CMS. `ogimage.ImageURL(url)` produces the same markup from Go.

## Specifying the image format

The default format is JPEG. Override it per template:

```html
<template data-og-image data-og-format="webp">
    <h1>{{.Title}}</h1>
</template>
```

Use `ogimage.HTML(content, ogimage.Options{Format: "webp"})` when building markup in Go. Pass only trusted, already-escaped HTML to `HTML`.

## Previewing your OG image

Append `?ogimage` to a page URL. This renders just the template content at the configured dimensions, using the page's full `<head>` with its CSS and fonts.

## Design tips

- Design for 1200×630 CSS pixels by default
- Make the root element fill the viewport
- Use flex or grid for layout
- Keep text large enough to read as a thumbnail
- Preview with `?ogimage` before sharing a page
