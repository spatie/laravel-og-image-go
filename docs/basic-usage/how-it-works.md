---
title: How it works
weight: 1
---

When you share a link on social media, platforms like Twitter, Facebook, and LinkedIn display a preview image. These are called Open Graph images. This package lets you define that image as HTML in your views and screenshots it to generate the image file.

## The big picture

There are three stages to understand:

1. Your page renders a hidden HTML template, and the middleware injects meta tags into `<head>`
2. A crawler fetches the image, and the package generates a screenshot
3. Subsequent requests serve the image directly from disk

Let's walk through each stage.

## Stage 1: Your page renders for the first time

Your view renders a hidden `<template data-og-image>`. The web middleware hashes its exact inner HTML, stores the page URL in Laravel's cache, and adds `og:image`, `twitter:image`, and `twitter:card` tags to `<head>`.

The template is natively invisible. Image URLs point to `/og-image/{hash}.{format}`. No browser process starts while the page renders.

## Stage 2: A crawler requests the image

When a crawler requests the image URL, the package checks the configured disk. If the image is missing, it looks up the original page URL in cache and acquires a lock for that page.

The browser visits the page with `?ogimage` appended. The web middleware replaces that response with a minimal document containing your original `<head>` and the OG template content. Chrome captures that document and the package saves the image.

For local disks, the application serves the file. For S3, Laravel Cloud, or custom disks configured as remote, it returns a 301 redirect to the disk's public URL. Both responses carry cache headers.

## Stage 3: Subsequent requests

Subsequent requests read the existing file without taking another screenshot. Content-hashed URLs work with page caches and CDNs.

## Performance

The image route runs without web group middleware, so there are no sessions or CSRF checks. Images are served with cache headers, and content-hashed URLs work with page caching. Cache locks prevent simultaneous generation of the same page. Use a shared database or Redis cache across multiple processes.
