# Changelog

All notable changes will be documented here.

## v0.1.3

- Require Laravel Go v0.2.0 and use its lazy cache locks for image generation.

## v0.1.2

- Add an optional Takumi CLI driver without changing the default Browsershot driver.
- Support dimensions, fractional scale, PNG, JPEG and WebP, trusted local fonts and explicitly allowed asset directories.
- Reject preview redirects, network resources, unreadable assets and unsupported browser wait options. Limit preview size and capture duration.
- Document Takumi setup, asset safety, partial CSS support and the absence of JavaScript.

## v0.1.1

- Preserve escaped path segments in page URLs, including encoded slashes and application base paths.

## v0.1.0

- Port HTML templates, lazy image generation, previews, fallbacks, direct URLs, storage, cache locks and console commands from Spatie's PHP OG Image package.
- Support Browsershot Go, Cloudflare Browser Rendering and custom screenshot drivers.
- Preserve action, screenshot, fallback, URL and layout customization through Go callbacks, interfaces and overridable Laravel views.
- Port the PHP documentation hierarchy and document Go differences, including explicit registration and a configurable metadata cache lifetime.
