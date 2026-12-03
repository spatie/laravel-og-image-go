---
title: Caching and storage
weight: 5
---

## Content-hashed URLs

Image URLs use an MD5 hash of the exact rendered template HTML. Explicit dimensions are included when present. Changing the HTML produces a new image URL. Old images remain until you [clear them](clearing-generated-images.md).

The hash matches the PHP package. It is not a signature or an authorization token. Changes to global dimensions, quality, CSS, fonts or screenshot callbacks do not change the hash. Clear generated files after changing those settings.

## Configuring the disk

Images use the `public` disk and `og-images` directory by default. Set `Config.Disk` and `Config.Path` to change them.

## Serving with Cloudflare

If your site is behind Cloudflare, image responses include `Cache-Control: public, max-age=86400` by default. Cloudflare can cache the image response or remote-disk redirect. Change `Config.MaxAge`, or set it to zero to send `no-store`.

## Serving without a CDN

The application serves local files directly with Laravel's file response. You can configure your reverse proxy to serve existing files from the public disk and forward missing files to the application. Keep that rule restricted to generated image filenames, not arbitrary storage paths.

## Serving with S3 or other remote disks

S3 and Laravel Cloud disks return a 301 redirect to the disk's public URL rather than streaming the image through the application. Make generated objects publicly readable through your bucket policy or CDN. The package does not change object permissions. For a custom remote disk, set `Config.RemoteDisk = true`.

## Metadata and locks

Use a persistent shared Laravel cache in production. Metadata maps hashes to page URLs and explicit dimensions. The first page URL for identical content wins, matching PHP behavior. Default URL resolution strips the query string.

Laravel Go's cache API requires a positive lifetime, unlike PHP's forever cache. `MetadataTTL` defaults to 30 days. Existing image files remain usable after metadata expires, but missing files require a fresh page visit before regeneration. Increase the lifetime for infrequently visited pages.

Locks are held for `LockTimeout`, defaulting to 60 seconds. Configure it longer than your maximum screenshot duration. A timeout or browser failure returns an error and leaves no stored image. Failed attempts release the lock for a later retry.
