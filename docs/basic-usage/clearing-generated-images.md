---
title: Clearing generated images
weight: 7
---

To delete generated OG images from the configured disk path:

```sh
laravel og-image:clear
```

This removes files directly in that directory, leaving nested directories alone. Images regenerate on the next image request if their metadata is still cached. Otherwise, visit the original page first to cache its URL again.
