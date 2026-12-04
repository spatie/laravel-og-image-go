---
title: Introduction
weight: 1
---

This package makes it easy to generate Open Graph images for your Laravel Go application. Define your OG image HTML inline in your views, and the package automatically generates screenshot images, serves them via a dedicated route, and caches them on disk.

Here's a quick example using a regular HTML template:

```html
<template data-og-image>
    <div class="w-full h-full bg-blue-900 text-white flex items-center justify-center">
        <h1 class="text-6xl font-bold">{{.Title}}</h1>
    </div>
</template>
```

The `<template>` tag is natively invisible in browsers. The package middleware injects the `og:image`, `twitter:image`, and `twitter:card` meta tags into your page's `<head>`. The screenshot is taken at 1200×630 pixels with a device scale factor of 2, producing a 2400×1260 image.

Because the OG image template lives on the actual page, the browser drivers inherit your page's existing CSS, fonts, and assets. No separate CSS configuration needed. The optional [Takumi driver](advanced-usage/using-takumi.md) renders without Chrome, but requires inline or explicitly supplied local assets and supports only part of CSS, without JavaScript.

The inline-template approach is inspired by [OG Kit](https://ogkit.dev) by [Peter Suhm](https://x.com/petersuhm). If you don't want to self-host screenshot generation, OG Kit is a hosted alternative.

Start with [requirements](requirements.md) and [installation and setup](installation-setup.md).
