---
title: Requirements
weight: 2
---

This package requires Go 1.27+ and Laravel Go `go.laravel.com v0.2.0` or newer.

The default screenshot driver uses [Browsershot Go](https://github.com/spatie/browsershot-go), which requires Node.js, Puppeteer and Chrome/Chromium on the server. See its requirements and installation instructions for supported versions and browser configuration.

You can use Cloudflare Browser Rendering, [Takumi](advanced-usage/using-takumi.md) or a custom driver instead. Those drivers do not require a local browser. Takumi requires its CLI and supports only part of CSS, without JavaScript or network resources.

Your application must be reachable by the screenshot browser. Keep previews accessible to that browser and configure a shared Laravel cache when running multiple application processes.
