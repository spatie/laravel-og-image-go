---
title: Caching and storage
weight: 5
---

## Content-hashed URLs

Image URLs use an MD5 hash of the exact rendered template HTML. Explicit dimensions are included when present. Changing the HTML produces a new image URL. Old images remain until you [clear them](clearing-generated-images.md).

Changes to global dimensions, quality, CSS or fonts do not change the hash. Clear generated files after changing those settings.

## Configuring the disk

Images use the `public` disk and `og-images` directory by default. Set `Config.Disk` and `Config.Path` to change them.

## Serving with Cloudflare (recommended)

If your site is behind Cloudflare, image responses include `Cache-Control: public, max-age=86400` by default. Cloudflare can cache the image response or remote-disk redirect. Change `Config.MaxAge`, or set it to zero to send `no-store`.

## Serving without a CDN

The application serves local files directly with Laravel's file response. You can configure your reverse proxy to serve existing files from the public disk and forward missing files to the application. Keep that rule restricted to generated image filenames, not arbitrary storage paths.

## Serving with S3 or other remote disks

S3 and Laravel Cloud disks return a 301 redirect to the disk's public URL rather than streaming the image through the application. Make generated objects publicly readable through your bucket policy or CDN. The package does not change object permissions. For a custom remote disk, set `Config.RemoteDisk = true`.

## Metadata and locks

Use a persistent shared Laravel cache in production. Unlike PHP's forever cache, Laravel Go requires a positive metadata lifetime. `MetadataTTL` defaults to 30 days. Existing images remain usable after it expires, but a missing image requires a fresh page visit before regeneration.

`LockTimeout` defaults to 60 seconds. Set it longer than your maximum screenshot duration.
