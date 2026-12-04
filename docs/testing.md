---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

To include real browser generation, install Puppeteer and Chrome, then run:

```sh
OG_IMAGE_INTEGRATION=1 go test -race -count=1 ./...
```

Set `BROWSERSHOT_CHROME_PATH` or `BROWSERSHOT_NODE_MODULE_PATH` if Chrome or Puppeteer are not in their default locations. The integration test uses a temporary Laravel app and local storage. It checks PNG, JPEG and WebP output, fractional pixel scale, inherited external CSS, custom browser options, and cache reuse. CI runs this test on Linux, macOS and Windows.

To test Takumi without Chrome, install the Takumi 0.3.1 native CLI, then run:

```sh
OG_IMAGE_TAKUMI_INTEGRATION=1 go test -race -count=1 ./...
```

Set `TAKUMI_BINARY` to the absolute native executable path if it is not on `PATH`. The tests decode PNG, JPEG and WebP at 1×, 1.5× and 2× scale. They also check local stylesheets, CSS imports, images and fonts, blocked network resources, file permissions, script isolation, preview failures, cancellation and cache reuse through a real Laravel app. CI runs both drivers on Linux, macOS and Windows. Tests for preview failures and option validation also run without the CLI installed.
