---
title: Customizing the screenshot layout
weight: 5
---

The preview document wraps your template content with the original page's `<head>` and a reset stylesheet. The stylesheet sets the viewport dimensions and removes default margins.

Override the package view by placing `screenshot.html` at `resources/views/vendor/og-image/screenshot.html`. You can start from the embedded copy:

```sh
laravel vendor:publish og-image screenshot
```

The view receives an `ogimage.ScreenshotLayout` with these fields:

- `Head`, the original head HTML with CSS and fonts
- `Content`, the rendered OG template HTML
- `Width`, the CSS viewport width
- `Height`, the CSS viewport height

`Head` and `Content` are `template.HTML` because they are already rendered trusted application markup. They are not recompiled as Go templates.

For deeper changes, replace `Actions.RenderScreenshot`. See [customizing actions](customizing-actions.md).
